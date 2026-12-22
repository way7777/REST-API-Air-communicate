package repository_test

import (
	"aviamess/internal/model"
	"aviamess/internal/repository"
	"aviamess/internal/service"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// The test uses a separate database AND a new schema. It never writes to the working database.
func testDatabase(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_URL")
	if dsn == "" {
		t.Skip("Для интеграционного теста задайте TEST_DB_URL (база aviamess_test)")
	}
	db, err := repository.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	var name string
	if err := db.QueryRow("SELECT current_database()").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "aviamess_test" {
		t.Fatal("Интеграционный тест допускается только в отдельной БД aviamess_test")
	}
	schema := fmt.Sprintf("lab4_test_%d", time.Now().UnixNano())
	if _, err := db.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Errorf("Очистка тестовой схемы: %v", err)
		}
	})
	if _, err := db.Exec("SET search_path TO " + schema); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"001-schema.sql", "002-seed.sql", "003-terminal.sql", "004-qualification.sql"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "db", "changelog", file))
		if err != nil {
			t.Fatal(err)
		}
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(string(data)); err != nil {
			tx.Rollback()
			t.Fatalf("%s: %v", file, err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func requireState(t *testing.T, err error, code string) {
	t.Helper()
	var pg interface{ SQLState() string }
	if !errors.As(err, &pg) || pg.SQLState() != code {
		t.Fatalf("Ожидался SQLSTATE %s, получено: %v", code, err)
	}
	t.Logf("Ограничение PostgreSQL: SQLSTATE %s — %v", code, err)
}

func TestPostgresRepositories(t *testing.T) {
	db := testDatabase(t)
	fr := repository.NewFlightRepository(db)
	pr := repository.NewPilotRepository(db)
	cr := repository.NewCrewRepository(db)
	fs := service.NewFlightService(fr)
	ps := service.NewPilotService(pr)
	cs := service.NewCrewService(fs, ps, service.NewLogCrewNotifier(), cr)

	initial, err := fr.GetAll("")
	if err != nil || len(initial) != 3 {
		t.Fatalf("Начальные рейсы: %v, %v", initial, err)
	}
	planned, err := fr.GetAll("planned")
	if err != nil || len(planned) != 2 {
		t.Fatalf("Фильтр: %v, %v", planned, err)
	}
	pilots, err := pr.GetAll()
	if err != nil || len(pilots) != 4 {
		t.Fatalf("Начальные пилоты: %v, %v", pilots, err)
	}
	p, found, err := pr.GetByID(1)
	if err != nil || !found || len(p.QualificationRatings) != 2 || len(p.AircraftRatings) != 2 {
		t.Fatalf("Допуски пилота: %+v, %v", p, err)
	}
	p, found, err = pr.GetByID(4)
	if err != nil || !found || len(p.UnavailabilityPeriods) != 1 {
		t.Fatalf("Периоды недоступности: %+v, %v", p, err)
	}

	dep := time.Date(2026, 12, 25, 8, 0, 0, 0, time.FixedZone("", 10800))
	candidate := model.Flight{FlightNumber: " su-450 ", DepartureAirport: "svo", ArrivalAirport: "led", DepartureTime: dep, ArrivalTime: dep.Add(90 * time.Minute), AircraftType: "Airbus A320"}
	f, err := fs.Create(candidate)
	if err != nil || f.ID != 4 || f.FlightNumber != "SU-450" {
		t.Fatalf("INSERT RETURNING: %+v, %v", f, err)
	}
	saved, found, err := fr.GetByID(f.ID)
	if err != nil || !found || !reflect.DeepEqual(f, saved) || saved.DepartureTime.Format(time.RFC3339) != "2026-12-25T08:00:00+03:00" {
		t.Fatalf("Чтение сохранённого рейса: %+v, %v", saved, err)
	}
	t.Logf("Создан и прочитан рейс id=%d, номер=%s, вылет=%s", saved.ID, saved.FlightNumber, saved.DepartureTime.Format(time.RFC3339))
	before, err := fr.GetAll("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Create(candidate); !errors.Is(err, service.ErrFlightAlreadyExists) {
		t.Fatalf("Дубликат: %v", err)
	}
	invalid := candidate
	invalid.ArrivalAirport = "SVO"
	if _, err := fs.Create(invalid); err == nil {
		t.Fatal("Одинаковые аэропорты приняты")
	}
	after, err := fr.GetAll("")
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("Рейсы изменились после отказа: %v", err)
	}
	t.Log("Полное состояние рейсов после отказов совпадает")

	a, err := cs.CreateAssignment(f.ID, 1, "captain")
	if err != nil {
		t.Fatal(err)
	}
	b, err := cs.CreateAssignment(f.ID, 2, "first_officer")
	if err != nil {
		t.Fatal(err)
	}
	crewBefore, err := cr.GetByFlight(f.ID)
	if err != nil || len(crewBefore) != 2 {
		t.Fatalf("Экипаж: %+v, %v", crewBefore, err)
	}
	ready, err := cs.IsCrewReady(f.ID)
	if err != nil || !ready {
		t.Fatalf("Готовность экипажа: %t, %v", ready, err)
	}
	flights, err := cs.GetPilotFlights(1)
	if err != nil || len(flights) != 1 || flights[0].Flight.ID != f.ID || flights[0].Role != "captain" {
		t.Fatalf("Расписание пилота: %+v, %v", flights, err)
	}
	if _, err := cs.CreateAssignment(f.ID, 1, "captain"); !errors.Is(err, service.ErrCrewConflict) {
		t.Fatalf("Повторное назначение: %v", err)
	}
	if _, err := cs.UpdateAssignmentRole(b.ID, "captain"); !errors.Is(err, service.ErrPilotNotQualified) {
		t.Fatalf("Отказ по лицензии: %v", err)
	}
	crewAfter, err := cr.GetByFlight(f.ID)
	if err != nil || !reflect.DeepEqual(crewBefore, crewAfter) {
		t.Fatalf("Экипаж изменился после отказов: %v", err)
	}
	if err := fs.Delete(f.ID, cs.HasActiveAssignments); !errors.Is(err, service.ErrFlightHasActiveAssignments) {
		t.Fatalf("Удаление рейса с экипажем: %v", err)
	}
	if err := ps.Delete(1, cs.HasActivePilotAssignments); !errors.Is(err, service.ErrPilotHasActiveAssignments) {
		t.Fatalf("Удаление пилота с назначением: %v", err)
	}
	// Negative SQL checks intentionally bypass the service.
	_, err = db.Exec("INSERT INTO crew_assignments(flight_id,pilot_id,role) VALUES($1,999999,'captain')", 3)
	requireState(t, err, "23503")
	_, err = db.Exec("INSERT INTO crew_assignments(flight_id,pilot_id,role) VALUES($1,1,'captain')", f.ID)
	requireState(t, err, "23505")
	_, err = db.Exec("UPDATE flights SET arrival_airport='svo' WHERE id=$1", f.ID)
	requireState(t, err, "23514")
	crewAfter, err = cr.GetByFlight(f.ID)
	if err != nil || !reflect.DeepEqual(crewBefore, crewAfter) {
		t.Fatalf("Данные изменились после нарушения ограничения: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM crew_assignments WHERE pilot_id=999999").Scan(&count); err != nil || count != 0 {
		t.Fatalf("Строка с неверным FK: %d, %v", count, err)
	}
	saved, found, err = fr.GetByID(f.ID)
	if err != nil || !found || !reflect.DeepEqual(f, saved) {
		t.Fatalf("Данные рейса изменились: %v", err)
	}
	t.Log("Полное состояние экипажа после отказов совпадает; строка с неверным FK отсутствует")

	updated, err := cs.ReplacePilot(a.ID, 4)
	if err != nil || updated.ID != a.ID || updated.PilotID != 4 {
		t.Fatalf("Замена пилота: %+v, %v", updated, err)
	}
	cancelled, err := cs.CancelFlight(f.ID)
	if err != nil || cancelled.Status != "cancelled" {
		t.Fatalf("Отмена: %+v, %v", cancelled, err)
	}
	active, err := cr.GetByFlight(f.ID)
	if err != nil || len(active) != 0 {
		t.Fatalf("Активные назначения после отмены: %+v, %v", active, err)
	}
	for _, id := range []int{a.ID, b.ID} {
		assignment, found, err := cr.GetByID(id)
		if err != nil || !found || assignment.Status != "cancelled" {
			t.Fatalf("Статус назначения: %+v, %v", assignment, err)
		}
	}
	t.Log("Транзакция отмены: рейс и оба назначения cancelled")
	if err := fs.Delete(f.ID, cs.HasActiveAssignments); err != nil {
		t.Fatal(err)
	}
	if _, found, err := cr.GetByID(a.ID); err != nil || found {
		t.Fatalf("Каскадное удаление: %t, %v", found, err)
	}
	next, err := fs.Create(candidate)
	if err != nil || next.ID <= f.ID {
		t.Fatalf("ID не должен использоваться повторно: %+v, %v", next, err)
	}
	t.Logf("После удаления id=%d новый id=%d", f.ID, next.ID)
	// Remaining DAO write operations on the newly created flight.
	assignment, err := cs.CreateAssignment(next.ID, 4, "captain")
	if err != nil {
		t.Fatal(err)
	}
	changed, err := cs.UpdateAssignmentRole(assignment.ID, "first_officer")
	if err != nil || changed.Role != "first_officer" || changed.ID != assignment.ID {
		t.Fatalf("Смена роли: %+v, %v", changed, err)
	}
	if err := cs.DeleteAssignment(assignment.ID); err != nil {
		t.Fatal(err)
	}
	if _, found, err := cr.GetByID(assignment.ID); err != nil || found {
		t.Fatalf("Удаление назначения: %t, %v", found, err)
	}
	if err := ps.Delete(4, cs.HasActivePilotAssignments); err != nil {
		t.Fatal(err)
	}
	if _, found, err := pr.GetByID(4); err != nil || found {
		t.Fatalf("Удаление пилота: %t, %v", found, err)
	}
	for _, table := range []string{"qualification_ratings", "unavailability_periods"} {
		var remaining int
		if err := db.QueryRow("SELECT count(*) FROM " + table + " WHERE pilot_id = 4").Scan(&remaining); err != nil || remaining != 0 {
			t.Fatalf("Каскадное удаление %s: %d, %v", table, remaining, err)
		}
	}
	t.Log("Смена роли, удаление назначения и пилота с каскадом подтверждены")

}
