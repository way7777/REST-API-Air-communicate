package repository_test

import (
	"aviamess/internal/httpapi"
	"aviamess/internal/model"
	"aviamess/internal/repository"
	"aviamess/internal/service"
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
)

type identity struct{ name, password, token string }
type fixture struct {
	db           *sql.DB
	api          http.Handler
	admin, pilot identity
}

func secret() string { var x [16]byte; rand.Read(x[:]); return hex.EncodeToString(x[:]) }

func (f fixture) call(as identity, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if as.name != "" {
		r.SetBasicAuth(as.name, as.password)
	}
	if as.token != "" {
		r.AddCookie(&http.Cookie{Name: "XSRF-TOKEN", Value: as.token})
		r.Header.Set("X-XSRF-TOKEN", as.token)
	}
	w := httptest.NewRecorder()
	f.api.ServeHTTP(w, r)
	return w
}
func (f fixture) check(t *testing.T, as identity, method, path, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	w := f.call(as, method, path, body)
	if w.Code != want {
		t.Fatalf("%s %s (%s): %d вместо %d, %s", method, path, as.name, w.Code, want, w.Body.String())
	}
	if want >= 400 {
		var v map[string]string
		if json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v) != 1 || v["message"] == "" || w.Header().Get("Content-Disposition") != "" {
			t.Fatalf("ApiError: %s", w.Body)
		}
	}
	t.Logf("%s %s %s → %d", as.name, method, path, w.Code)
	return w
}

func setup(t *testing.T, notifier service.CrewNotifier) fixture {
	t.Helper()
	db := testDatabase(t)
	f := fixture{db: db, admin: identity{name: "admin", password: secret()}, pilot: identity{name: "pilot", password: secret()}}
	auth, err := httpapi.NewSecurity(f.admin.password, f.pilot.password, 1)
	if err != nil {
		t.Fatal(err)
	}
	f.api = httpapi.NewRouter(db, auth, notifier, []byte("yaml"), "Swagger")
	for _, user := range []*identity{&f.admin, &f.pilot} {
		w := f.check(t, *user, "GET", "/api/csrf", "", 200)
		cookies := w.Result().Cookies()
		if len(cookies) != 1 || cookies[0].Name != "XSRF-TOKEN" || cookies[0].Value == "" {
			t.Fatal("Нет cookie")
		}
		user.token = cookies[0].Value
	}
	return f
}

const example = `{"flightNumber":"SU-654","departureAirport":"SVO","arrivalAirport":"KZN","departureTime":"2026-12-25T10:00:00+03:00","arrivalTime":"2026-12-25T12:00:00+03:00","aircraftType":"Airbus A320","isInternational":false}`
const asCaptain = `{"pilotId":1,"role":"captain"}`

func TestAccessAndCSV(t *testing.T) {
	f := setup(t, service.NewLogCrewNotifier())
	a, p := f.admin, f.pilot
	const report = "/api/reports/flights?status=planned"
	empty := identity{}
	f.check(t, empty, "GET", "/swagger/", "", 200)
	w := f.check(t, empty, "GET", report, "", 401)
	if !strings.HasPrefix(w.Header().Get("WWW-Authenticate"), "Basic ") {
		t.Fatal("Нет Basic challenge")
	}
	f.check(t, identity{name: "admin", password: "wrong"}, "GET", report, "", 401)
	f.check(t, a, "GET", "/api/unknown", "", 403)
	f.check(t, a, "GET", "/api/flights/9999999999", "", 400)
	f.check(t, a, "GET", report+"&bad=%QQ", "", 400)
	f.check(t, a, "POST", "/api/flights", example+example, 400)
	f.check(t, a, "POST", "/api/flights", strings.Replace(example, "SU-654", " =SUM(A1)", 1), 201)
	f.check(t, a, "DELETE", "/api/flights/4", "", 204)
	if !strings.Contains(f.check(t, p, "GET", "/api/me", "", 200).Body.String(), `"pilotId":1`) {
		t.Fatal("Неверная привязка")
	}
	f.check(t, p, "GET", report, "", 403)
	f.check(t, p, "GET", "/api/pilots/2", "", 403)
	f.check(t, p, "GET", "/api/pilots/2/flights", "", 403)
	f.check(t, p, "GET", "/api/pilots/1", "", 200)
	f.check(t, p, "GET", "/api/flights/1/crew", "", 403)
	f.check(t, a, "GET", "/api/reports/flights", "", 400)
	f.check(t, a, "GET", report+"&status=cancelled", "", 400)
	f.check(t, a, "GET", "/api/reports/flights?status=random", "", 400)
	missing := a
	missing.token = ""
	f.check(t, missing, "POST", "/api/flights", example, 403)
	missing.token = p.token
	f.check(t, missing, "POST", "/api/flights", example, 403)
	w = f.check(t, p, "POST", "/api/flights", example, 403)
	if strings.Contains(w.Body.String(), "CSRF") {
		t.Fatal("Отказ должен быть по роли")
	}
	var count int
	if err := f.db.QueryRow("SELECT count(*) FROM flights").Scan(&count); err != nil || count != 3 {
		t.Fatal(err, count)
	}
	w = f.check(t, a, "GET", "/api/reports/flights?status=completed", "", 200)
	if bytes.Count(w.Body.Bytes(), []byte("\r\n")) != 1 {
		t.Fatal("Ожидался только заголовок")
	}
	special := strings.Replace(example, "Airbus A320", `Самолёт \"А\", 13`, 1)
	w = f.check(t, a, "POST", "/api/flights", special, 201)
	loc := w.Header().Get("Location")
	if loc != "/api/flights/5" {
		t.Fatal(loc)
	}
	f.check(t, a, "GET", loc, "", 200)
	w = f.check(t, a, "GET", report, "", 200)
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/csv") || w.Header().Get("Content-Disposition") != `attachment; filename="flights.csv"` {
		t.Fatal(w.Header())
	}
	rows, err := csv.NewReader(w.Body).ReadAll()
	if err != nil || len(rows) != 4 || rows[0][0] != "id" || rows[3][6] != `Самолёт "А", 13` {
		t.Fatal(err, rows)
	}
	var ids string
	if err = f.db.QueryRow("SELECT string_agg(id::text,',' ORDER BY id) FROM flights WHERE status='planned'").Scan(&ids); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, row := range rows[1:] {
		if row[7] != "planned" {
			t.Fatal(row)
		}
		got = append(got, row[0])
	}
	if strings.Join(got, ",") != ids {
		t.Fatal(ids, got)
	}
	t.Logf("CSV = PostgreSQL, id = %s", ids)
	f.check(t, a, "POST", "/api/flights", special, 409)
	f.check(t, a, "POST", "/api/flights", strings.Replace(example, `,"isInternational":false`, "", 1), 400)
	f.check(t, a, "POST", "/api/flights", `{"bad":1}`, 400)
	f.check(t, a, "GET", "/api/flights/999", "", 404)
}

type spy struct{ events []string }

func (n *spy) record(verb string, a model.CrewAssignment) error {
	n.events = append(n.events, fmt.Sprintf("%s:%d", verb, a.PilotID))
	return fmt.Errorf("SMTP offline")
}
func (n *spy) AssignmentCreated(a model.CrewAssignment) error { return n.record("add", a) }
func (n *spy) AssignmentUpdated(a model.CrewAssignment) error { return n.record("update", a) }
func (n *spy) AssignmentDeleted(a model.CrewAssignment) error { return n.record("delete", a) }

func TestEditAndOwnership(t *testing.T) {
	n := &spy{}
	f := setup(t, n)
	a, p := f.admin, f.pilot
	const newPilot = `{"fullName":"Волков Игорь","email":"test@example.com","licenseType":"ATPL","licenseValidUntil":"2028-01-01","medicalValidUntil":"2028-01-01","englishLevel":4,"englishValidUntil":"2028-01-01","qualificationRatings":[{"aircraftType":"Airbus A320","validFrom":"2027-01-01","validUntil":"2028-01-01"}]}`
	f.check(t, a, "GET", "/api/pilots", "", 200)
	path := f.check(t, a, "POST", "/api/pilots", newPilot, 201).Header().Get("Location")
	if path != "/api/pilots/5" {
		t.Fatal(path)
	}
	f.check(t, a, "POST", "/api/flights/1/crew", `{"pilotId":5,"role":"captain"}`, 422)
	f.check(t, a, "PATCH", path, `{"qualificationRatings":[{"aircraftType":"Airbus A320","validFrom":"2026-01-01","validUntil":"2027-12-31"}]}`, 200)
	f.check(t, a, "POST", "/api/flights/1/crew", asCaptain, 201)
	f.check(t, a, "POST", "/api/flights/1/crew", `{"pilotId":2,"role":"first_officer"}`, 201)
	f.check(t, p, "GET", "/api/flights/1", "", 200)
	w := f.check(t, p, "GET", "/api/flights/1/crew", "", 200)
	if !strings.Contains(w.Body.String(), "Петров") || strings.Contains(w.Body.String(), "medical") || strings.Contains(w.Body.String(), "email") {
		t.Fatal(w.Body)
	}
	f.check(t, a, "PATCH", "/api/pilots/1", `{"licenseType":"CPL"}`, 422)
	f.check(t, a, "PATCH", "/api/pilots/1", `{"unavailabilityPeriods":[{"start":"2026-11-15T07:00:00Z","end":"2026-11-15T08:30:00Z","reason":"Отпуск"}]}`, 409)
	f.check(t, a, "PATCH", "/api/flights/1", `{"aircraftType":"Boeing 737"}`, 422)
	if len(n.events) != 2 {
		t.Fatal(n.events)
	}
	f.check(t, a, "POST", "/api/flights/2/crew", asCaptain, 201)
	f.check(t, a, "PATCH", "/api/flights/1", `{"departureTime":"2026-11-16T06:00:00Z","arrivalTime":"2026-11-16T07:00:00Z"}`, 409)
	w = f.check(t, a, "GET", "/api/flights/1", "", 200)
	if !strings.Contains(w.Body.String(), "2026-11-15") || !strings.Contains(w.Body.String(), "Airbus") {
		t.Fatal("При отказе изменился рейс")
	}
	f.check(t, a, "PATCH", "/api/flights/1", `{"arrivalTime":"2026-11-15T12:00:00+03:00"}`, 200)
	if len(n.events) != 5 {
		t.Fatal(n.events)
	}
	f.check(t, a, "PATCH", "/api/crew/1/pilot", `{"pilotId":5}`, 200)
	if strings.Join(n.events[5:], ",") != "delete:1,add:5" {
		t.Fatal(n.events)
	}
	f.check(t, p, "GET", "/api/flights/1", "", 403)
	f.check(t, a, "PATCH", "/api/flights/1", `{"status":"completed"}`, 200)
	f.check(t, a, "POST", "/api/flights/1/crew", asCaptain, 409)
	f.check(t, a, "PATCH", "/api/flights/1/cancel", "", 409)
	f.check(t, a, "DELETE", "/api/crew/1", "", 404)
	f.check(t, a, "PATCH", "/api/flights/2/cancel", "", 200)
	f.check(t, p, "GET", "/api/flights/2/crew", "", 403)
	if strings.TrimSpace(f.check(t, p, "GET", "/api/pilots/1/flights", "", 200).Body.String()) != "[]" {
		t.Fatal("Не пустое расписание")
	}
	var count int
	if err := f.db.QueryRow("SELECT count(*) FROM crew_assignments WHERE status='completed'").Scan(&count); err != nil || count != 2 {
		t.Fatal(err, count)
	}
}

func TestConcurrentAssignments(t *testing.T) {
	f := setup(t, service.NewLogCrewNotifier())
	// Два независимых подключения к одной изолированной схеме.
	var schema string
	if err := f.db.QueryRow("SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	dsn, err := url.Parse(os.Getenv("TEST_DB_URL"))
	if err != nil {
		t.Fatal(err)
	}
	q := dsn.Query()
	q.Set("search_path", schema)
	dsn.RawQuery = q.Encode()
	db, err := repository.Open(dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	auth, err := httpapi.NewSecurity(f.admin.password, f.pilot.password, 1)
	if err != nil {
		t.Fatal(err)
	}
	other := fixture{api: httpapi.NewRouter(db, auth, service.NewLogCrewNotifier(), nil, ""), admin: f.admin}
	other.admin.token = other.check(t, other.admin, "GET", "/api/csrf", "", 200).Result().Cookies()[0].Value
	f.check(t, f.admin, "POST", "/api/flights", example, 201)
	f.check(t, f.admin, "POST", "/api/flights", strings.Replace(example, "654", "655", 1), 201)
	var wg sync.WaitGroup
	start := make(chan struct{})
	result := make([]int, 2)
	for i, x := range []fixture{f, other} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			result[i] = x.call(x.admin, "POST", fmt.Sprintf("/api/flights/%d/crew", 4+i), asCaptain).Code
		}()
	}
	close(start)
	wg.Wait()
	var count int
	if err := db.QueryRow("SELECT count(*) FROM crew_assignments WHERE pilot_id=1 AND status='active'").Scan(&count); err != nil || count != 1 {
		t.Fatal(err, count)
	}
	if !(result[0] == 201 && result[1] == 409 || result[0] == 409 && result[1] == 201) {
		t.Fatal(result)
	}
	t.Logf("Два запроса: %v. Активных назначений: %d", result, count)
}

func TestPilotValidationAndRollback(t *testing.T) {
	f := setup(t, service.NewLogCrewNotifier())
	a := f.admin
	const path = "/api/pilots/1"
	before := f.check(t, a, "GET", path, "", 200).Body.String()
	for _, payload := range []string{
		`{"email":"broken"}`, `{"medicalValidUntil":"no"}`, `{"fullName":null}`, `{"englishLevel":7}`,
		`{"qualificationRatings":[{"aircraftType":"A320","validFrom":"2027-01-02","validUntil":"2027-01-01"}]}`,
		`{"unavailabilityPeriods":[{"start":"2026-01-01T10:00:00Z","end":"2026-01-01T08:00:00Z","reason":"Отпуск"}]}`,
	} {
		f.check(t, a, "PATCH", path, payload, 400)
	}
	// Проверяем откат карточки и двух дочерних наборов при ошибке в последней таблице.
	if _, e := f.db.Exec("ALTER TABLE unavailability_periods ADD CHECK (reason <> 'FAIL_TEST')"); e != nil {
		t.Fatal(e)
	}
	f.check(t, a, "PATCH", path, `{"fullName":"Новое имя","qualificationRatings":[],"unavailabilityPeriods":[{"start":"2026-01-01T07:00:00Z","end":"2026-01-01T08:00:00Z","reason":"FAIL_TEST"}]}`, 500)
	if f.check(t, a, "GET", path, "", 200).Body.String() != before {
		t.Fatal("Ошибка не откатила изменения карточки и допусков")
	}
	f.check(t, a, "PATCH", path, `{"fullName":"Иванов И. И.","unavailabilityPeriods":[{"start":"2026-11-15T07:00:00Z","end":"2026-11-15T09:00:00Z","reason":"Отпуск"}]}`, 200)
	f.check(t, a, "POST", "/api/flights/1/crew", asCaptain, 409)
	f.check(t, a, "PATCH", path, `{"unavailabilityPeriods":[]}`, 200)
	f.check(t, a, "POST", "/api/flights/1/crew", asCaptain, 201)
}
