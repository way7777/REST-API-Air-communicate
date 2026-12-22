package service

import (
	"aviamess/internal/model"
	"aviamess/internal/repository/memory"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestInternationalFlightRequiresEnglishLevel4(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := NewLogCrewNotifier()
	crewService := newTestCrewService(flightService, pilotService, notifier)

	// Создаём международный рейс.
	flight, err := flightService.Create(model.Flight{
		FlightNumber:     "TEST-700",
		DepartureAirport: "SVO",
		ArrivalAirport:   "IST",
		DepartureTime:    time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		ArrivalTime:      time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC),
		AircraftType:     "Boeing 737",
		IsInternational:  true,
	})
	if err != nil {
		t.Fatalf("не удалось создать тестовый рейс: %v", err)
	}

	// Пилот №3 имеет EnglishLevel = 3.
	_, err = crewService.CreateAssignment(flight.ID, 3, "captain")

	if err == nil {
		t.Fatal("ожидалась ошибка при назначении пилота с ICAO Level 3")
	}

	if !errors.Is(err, ErrPilotNotQualified) {
		t.Fatalf("ожидалась ErrPilotNotQualified, получено: %v", err)
	}

	if !strings.Contains(err.Error(), "ICAO 3") ||
		!strings.Contains(err.Error(), "ICAO не ниже 4") ||
		!strings.Contains(err.Error(), "TEST-700") ||
		!strings.Contains(err.Error(), "Сидоров Алексей Сергеевич") {

		t.Fatalf("некорректное сообщение об уровне английского: %v", err)
	}

	// Проверяем положительный сценарий: пилот №1 имеет Level 4.
	assignment, err := crewService.CreateAssignment(flight.ID, 1, "captain")
	if err != nil {
		t.Fatalf("пилот с ICAO Level 4 должен пройти проверку: %v", err)
	}

	if assignment.PilotID != 1 || assignment.FlightID != flight.ID {
		t.Fatalf("создано неверное назначение: %+v", assignment)
	}
}

type TestCrewNotifier struct {
	CreatedCount int
	UpdatedCount int
	DeletedCount int
}

func (n *TestCrewNotifier) AssignmentCreated(a model.CrewAssignment) error {
	n.CreatedCount++
	return nil
}

func (n *TestCrewNotifier) AssignmentUpdated(a model.CrewAssignment) error {
	n.UpdatedCount++
	return nil
}

func (n *TestCrewNotifier) AssignmentDeleted(a model.CrewAssignment) error {
	n.DeletedCount++
	return nil
}

func TestAssignmentCreatedNotification(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()

	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	_, err := crewService.CreateAssignment(1, 1, "captain")

	if err != nil {
		t.Fatalf("ошибка создания назначения: %v", err)
	}

	if notifier.CreatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление, получено %d",
			notifier.CreatedCount,
		)
	}
}

func TestCreateAssignmentWithNonExistentFlight(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пытаемся назначить пилота на несуществующий рейс.
	_, err := crewService.CreateAssignment(999, 1, "captain")

	// Проверяем, что возвращается правильная ошибка.
	if !errors.Is(err, ErrFlightNotFound) {
		t.Fatalf(
			"ожидалась ErrFlightNotFound, получено: %v",
			err,
		)
	}

	// Уведомление не должно отправляться.
	if notifier.CreatedCount != 0 {
		t.Fatalf(
			"при ошибке назначения уведомление отправляться не должно, получено: %d",
			notifier.CreatedCount,
		)
	}

	// Никаких активных назначений для несуществующего рейса.
	if mustValue(crewService.HasActiveAssignments(999)) {
		t.Fatal("обнаружено назначение на несуществующий рейс")
	}
}

func TestCreateAssignmentWithNonExistentPilot(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Рейс № 1 существует, а пилота № 999 нет.
	_, err := crewService.CreateAssignment(1, 999, "captain")

	// Проверяем конкретную ошибку.
	if !errors.Is(err, ErrPilotNotFound) {
		t.Fatalf(
			"ожидалась ErrPilotNotFound, получено: %v",
			err,
		)
	}

	// Уведомление при ошибке отправляться не должно.
	if notifier.CreatedCount != 0 {
		t.Fatalf(
			"ожидалось 0 уведомлений, получено: %d",
			notifier.CreatedCount,
		)
	}

	// У рейса не должно появиться активных назначений.
	if mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("создано назначение для несуществующего пилота")
	}
}

func TestDuplicatePilotAssignment(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Первое назначение должно пройти успешно.
	_, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать первое назначение: %v", err)
	}

	// Пытаемся повторно назначить того же пилота.
	_, err = crewService.CreateAssignment(1, 1, "captain")

	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf(
			"ожидалась ErrCrewConflict, получено: %v",
			err,
		)
	}

	// Уведомление должно быть только одно.
	if notifier.CreatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление, получено: %d",
			notifier.CreatedCount,
		)
	}

	// Убеждаемся, что повторное назначение не сохранилось.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 {
		t.Fatalf(
			"ожидалось 1 назначение, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}
}

func TestDuplicateCaptainRole(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Назначаем первого капитана.
	_, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось назначить первого капитана: %v", err)
	}

	// Пытаемся назначить второго капитана на тот же рейс.
	_, err = crewService.CreateAssignment(1, 4, "captain")

	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf(
			"ожидалась ErrCrewConflict, получено: %v",
			err,
		)
	}

	// Должно остаться только одно назначение.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 {
		t.Fatalf(
			"ожидалось 1 назначение, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	// Уведомление должно отправиться только один раз.
	if notifier.CreatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestPilotCannotBeAssignedToOverlappingFlights(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Первый рейс: SU-101, 15 ноября, 10:00–11:30 (+03:00).
	_, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать первое назначение: %v", err)
	}

	// Второй рейс пересекается с первым по времени.
	msk := time.FixedZone("MSK", 3*60*60)

	overlappingFlight, err := flightService.Create(model.Flight{
		FlightNumber:     "SU-777",
		DepartureAirport: "SVO",
		ArrivalAirport:   "LED",
		DepartureTime:    time.Date(2026, 11, 15, 11, 0, 0, 0, msk),
		ArrivalTime:      time.Date(2026, 11, 15, 13, 0, 0, 0, msk),
		AircraftType:     "Airbus A320",
	})

	if err != nil {
		t.Fatalf("не удалось создать второй рейс: %v", err)
	}

	// Пытаемся назначить того же пилота на пересекающийся рейс.
	_, err = crewService.CreateAssignment(
		overlappingFlight.ID,
		1,
		"captain",
	)

	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf(
			"ожидалась ErrCrewConflict, получено: %v",
			err,
		)
	}

	// Должно остаться только первое назначение.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 {
		t.Fatalf(
			"ожидалось 1 назначение, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	// Повторное уведомление отправляться не должно.
	if notifier.CreatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestPilotCanBeAssignedToNonOverlappingFlights(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Первый рейс: 15 ноября, 10:00–11:30 по Москве.
	_, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать первое назначение: %v", err)
	}

	msk := time.FixedZone("MSK", 3*60*60)

	// Второй рейс начинается после окончания первого.
	secondFlight, err := flightService.Create(model.Flight{
		FlightNumber:     "SU-888",
		DepartureAirport: "SVO",
		ArrivalAirport:   "LED",
		DepartureTime:    time.Date(2026, 11, 15, 12, 0, 0, 0, msk),
		ArrivalTime:      time.Date(2026, 11, 15, 14, 0, 0, 0, msk),
		AircraftType:     "Airbus A320",
	})

	if err != nil {
		t.Fatalf("не удалось создать второй рейс: %v", err)
	}

	// Назначаем того же пилота на второй рейс.
	_, err = crewService.CreateAssignment(
		secondFlight.ID,
		1,
		"captain",
	)

	if err != nil {
		t.Fatalf(
			"назначение на непересекающийся рейс должно быть разрешено: %v",
			err,
		)
	}

	// Оба назначения должны сохраниться.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 2 {
		t.Fatalf(
			"ожидалось 2 назначения, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	// Для каждого успешного назначения должно быть уведомление.
	if notifier.CreatedCount != 2 {
		t.Fatalf(
			"ожидалось 2 уведомления, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestPilotWithoutATPLCannotBeCaptain(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пилот № 2 имеет лицензию CPL, но не ATPL.
	_, err := crewService.CreateAssignment(1, 2, "captain")

	if !errors.Is(err, ErrPilotNotQualified) {
		t.Fatalf(
			"ожидалась ErrPilotNotQualified, получено: %v",
			err,
		)
	}

	// Назначение не должно создаваться.
	if mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("пилот без ATPL был назначен капитаном")
	}

	// Уведомление при отказе отправляться не должно.
	if notifier.CreatedCount != 0 {
		t.Fatalf(
			"ожидалось 0 уведомлений, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestPilotWithCPLCanBeFirstOfficer(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пилот № 2 имеет CPL и допуск к Airbus A320.
	assignment, err := crewService.CreateAssignment(
		1,
		2,
		"first_officer",
	)

	if err != nil {
		t.Fatalf(
			"пилот с CPL должен быть назначен вторым пилотом: %v",
			err,
		)
	}

	// Проверяем данные созданного назначения.
	if assignment.FlightID != 1 ||
		assignment.PilotID != 2 ||
		assignment.Role != "first_officer" ||
		assignment.Status != "active" {
		t.Fatalf("создано некорректное назначение: %+v", assignment)
	}

	// Проверяем сохранение назначения.
	if !mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("активное назначение не найдено")
	}

	// Проверяем отправку одного уведомления.
	if notifier.CreatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestPilotWithoutAircraftRatingCannotBeAssigned(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пилот № 4 допущен к Airbus A320,
	// но рейс № 2 выполняется на Boeing 737.
	_, err := crewService.CreateAssignment(2, 4, "captain")

	// Проверяем, что сервис отклонил назначение.
	if !errors.Is(err, ErrPilotNotQualified) {
		t.Fatalf(
			"ожидалась ErrPilotNotQualified, получено: %v",
			err,
		)
	}

	// Уточняем, что ошибка связана именно с допуском.
	if !strings.Contains(err.Error(), "не имеет квалификационного допуска") ||
		!strings.Contains(err.Error(), "Boeing 737") ||
		!strings.Contains(err.Error(), "SU-205") ||
		!strings.Contains(err.Error(), "Смирнов Андрей Викторович") {

		t.Fatalf(
			"некорректное сообщение об отсутствии квалификационного допуска: %v",
			err,
		)
	}

	// Назначение не должно создаваться.
	if mustValue(crewService.HasActiveAssignments(2)) {
		t.Fatal("пилот без допуска был назначен на рейс")
	}

	// Уведомление не должно отправляться.
	if notifier.CreatedCount != 0 {
		t.Fatalf(
			"ожидалось 0 уведомлений, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestPilotWithExpiredMedicalCannotBeAssigned(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пилот № 3 имеет допуск к Boeing 737,
	// но медицинское заключение истекло 01.10.2026.
	_, err := crewService.CreateAssignment(2, 3, "captain")

	// Проверяем тип ошибки.
	if !errors.Is(err, ErrPilotNotQualified) {
		t.Fatalf(
			"ожидалась ErrPilotNotQualified, получено: %v",
			err,
		)
	}

	// Проверяем, что отказ связан с медицинским заключением.
	if !strings.Contains(err.Error(), "медицинского заключения") ||
		!strings.Contains(err.Error(), "истёк") ||
		!strings.Contains(err.Error(), "01.10.2026") ||
		!strings.Contains(err.Error(), "16.11.2026") ||
		!strings.Contains(err.Error(), "SU-205") ||
		!strings.Contains(err.Error(), "Сидоров Алексей Сергеевич") {

		t.Fatalf(
			"некорректное сообщение об истечении медицинского заключения: %v",
			err,
		)
	}

	// Назначение не должно сохраняться.
	if mustValue(crewService.HasActiveAssignments(2)) {
		t.Fatal("пилот с истёкшим медицинским заключением был назначен")
	}

	// Уведомление при отказе не должно отправляться.
	if notifier.CreatedCount != 0 {
		t.Fatalf(
			"ожидалось 0 уведомлений, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestCannotAssignPilotToCancelledFlight(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Рейс № 3 имеет статус cancelled.
	// Пилот № 1 имеет необходимую квалификацию.
	_, err := crewService.CreateAssignment(3, 1, "captain")

	// Проверяем, что назначение запрещено.
	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf(
			"ожидалась ErrCrewConflict, получено: %v",
			err,
		)
	}

	// Проверяем конкретную причину отказа.
	if !strings.Contains(err.Error(), "только на запланированный рейс") {
		t.Fatalf(
			"ожидалась ошибка статуса рейса, получено: %v",
			err,
		)
	}

	// Назначение не должно сохраняться.
	if mustValue(crewService.HasActiveAssignments(3)) {
		t.Fatal("пилот был назначен на отменённый рейс")
	}

	// Уведомление не должно отправляться.
	if notifier.CreatedCount != 0 {
		t.Fatalf(
			"ожидалось 0 уведомлений, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestCreateAssignmentWithInvalidRole(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пытаемся назначить пилота на неподдерживаемую роль.
	_, err := crewService.CreateAssignment(1, 1, "navigator")

	// Проверяем, что возвращается правильная ошибка.
	if !errors.Is(err, ErrInvalidCrewRole) {
		t.Fatalf(
			"ожидалась ErrInvalidCrewRole, получено: %v",
			err,
		)
	}

	// Проверяем, что назначение не было создано.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 0 {
		t.Fatalf(
			"ожидалось 0 назначений, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	// Уведомление не должно отправляться.
	if notifier.CreatedCount != 0 {
		t.Fatalf(
			"ожидалось 0 уведомлений, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestUpdateAssignmentRoleSuccessfully(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Создаём назначение пилота № 1 капитаном рейса № 1.
	assignment, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("ошибка создания назначения: %v", err)
	}

	// Меняем роль капитана на второго пилота.
	updated, err := crewService.UpdateAssignmentRole(
		assignment.ID,
		"first_officer",
	)
	if err != nil {
		t.Fatalf("ошибка изменения роли: %v", err)
	}

	// Проверяем новую роль.
	if updated.Role != "first_officer" {
		t.Fatalf(
			"ожидалась роль first_officer, получено: %s",
			updated.Role,
		)
	}

	// Проверяем, что изменение сохранилось.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 {
		t.Fatalf(
			"ожидалось 1 назначение, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	if crewService.repo.(*memory.CrewRepository).Assignments[0].Role != "first_officer" {
		t.Fatal("изменённая роль не сохранилась")
	}

	// Назначение должно оставаться активным.
	if !mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("назначение перестало быть активным")
	}
}

func TestAssignmentUpdatedNotification(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Создаём назначение.
	assignment, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("ошибка создания назначения: %v", err)
	}

	// Меняем роль пилота.
	_, err = crewService.UpdateAssignmentRole(
		assignment.ID,
		"first_officer",
	)
	if err != nil {
		t.Fatalf("ошибка изменения роли: %v", err)
	}

	// Проверяем вызов уведомления об изменении.
	if notifier.UpdatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление об изменении, получено %d",
			notifier.UpdatedCount,
		)
	}

	// Повторно устанавливаем ту же роль.
	_, err = crewService.UpdateAssignmentRole(
		assignment.ID,
		"first_officer",
	)
	if err != nil {
		t.Fatalf("ошибка повторного изменения роли: %v", err)
	}

	// Повторного уведомления быть не должно.
	if notifier.UpdatedCount != 1 {
		t.Fatalf(
			"повторное назначение той же роли вызвало уведомление: %d",
			notifier.UpdatedCount,
		)
	}

	// Уведомление о создании должно быть только одно.
	if notifier.CreatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление о создании, получено %d",
			notifier.CreatedCount,
		)
	}
}

func TestDeleteAssignmentSuccessfully(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Создаём назначение пилота на рейс.
	assignment, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать назначение: %v", err)
	}

	// Проверяем, что назначение существует.
	if !mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("активное назначение не найдено")
	}

	// Удаляем назначение.
	err = crewService.DeleteAssignment(assignment.ID)
	if err != nil {
		t.Fatalf("не удалось удалить назначение: %v", err)
	}

	// Проверяем, что назначение удалено.
	if mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("после удаления осталось активное назначение")
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 0 {
		t.Fatalf(
			"ожидалось 0 назначений, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	// Проверяем уведомления.
	if notifier.CreatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление о создании, получено: %d",
			notifier.CreatedCount,
		)
	}

	if notifier.DeletedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление об удалении, получено: %d",
			notifier.DeletedCount,
		)
	}

	// Уведомлений об изменении роли быть не должно.
	if notifier.UpdatedCount != 0 {
		t.Fatalf(
			"ожидалось 0 уведомлений об изменении, получено: %d",
			notifier.UpdatedCount,
		)
	}
}

func TestDeleteNonExistentAssignment(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пытаемся удалить несуществующее назначение.
	err := crewService.DeleteAssignment(999)

	// Проверяем конкретную ошибку.
	if !errors.Is(err, ErrAssignmentNotFound) {
		t.Fatalf(
			"ожидалась ErrAssignmentNotFound, получено: %v",
			err,
		)
	}

	// Список назначений должен оставаться пустым.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 0 {
		t.Fatalf(
			"ожидалось 0 назначений, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	// Уведомления не должны отправляться.
	if notifier.CreatedCount != 0 ||
		notifier.UpdatedCount != 0 ||
		notifier.DeletedCount != 0 {
		t.Fatalf(
			"при ошибке удаления уведомления не должны отправляться: created=%d, updated=%d, deleted=%d",
			notifier.CreatedCount,
			notifier.UpdatedCount,
			notifier.DeletedCount,
		)
	}
}

func TestUpdateAssignmentWithInvalidRole(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Создаём корректное назначение капитана.
	assignment, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать назначение: %v", err)
	}

	// Пытаемся установить недопустимую роль.
	_, err = crewService.UpdateAssignmentRole(
		assignment.ID,
		"navigator",
	)

	if !errors.Is(err, ErrInvalidCrewRole) {
		t.Fatalf(
			"ожидалась ErrInvalidCrewRole, получено: %v",
			err,
		)
	}

	// Проверяем, что исходная роль сохранилась.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 {
		t.Fatalf(
			"ожидалось 1 назначение, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	if crewService.repo.(*memory.CrewRepository).Assignments[0].Role != "captain" {
		t.Fatalf(
			"роль изменилась после ошибки: %s",
			crewService.repo.(*memory.CrewRepository).Assignments[0].Role,
		)
	}

	// Уведомление об изменении отправляться не должно.
	if notifier.UpdatedCount != 0 {
		t.Fatalf(
			"ожидалось 0 уведомлений об изменении, получено: %d",
			notifier.UpdatedCount,
		)
	}

	// Уведомление о создании остаётся единственным.
	if notifier.CreatedCount != 1 {
		t.Fatalf(
			"ожидалось 1 уведомление о создании, получено: %d",
			notifier.CreatedCount,
		)
	}
}

func TestUpdateNonExistentAssignment(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пытаемся изменить несуществующее назначение.
	_, err := crewService.UpdateAssignmentRole(
		999,
		"captain",
	)

	// Проверяем конкретную ошибку.
	if !errors.Is(err, ErrAssignmentNotFound) {
		t.Fatalf(
			"ожидалась ErrAssignmentNotFound, получено: %v",
			err,
		)
	}

	// Никаких назначений не должно появиться.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 0 {
		t.Fatalf(
			"ожидалось 0 назначений, получено: %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	// Уведомления не должны отправляться.
	if notifier.CreatedCount != 0 ||
		notifier.UpdatedCount != 0 ||
		notifier.DeletedCount != 0 {
		t.Fatalf(
			"при ошибке уведомления не должны отправляться: created=%d, updated=%d, deleted=%d",
			notifier.CreatedCount,
			notifier.UpdatedCount,
			notifier.DeletedCount,
		)
	}
}

func TestGetPilotFlightsSuccessfully(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Назначаем пилота № 1 на рейс № 2.
	_, err := crewService.CreateAssignment(2, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать назначение: %v", err)
	}

	// Получаем список рейсов пилота.
	flights, err := crewService.GetPilotFlights(1)
	if err != nil {
		t.Fatalf("не удалось получить рейсы пилота: %v", err)
	}

	// Проверяем количество рейсов.
	if len(flights) != 1 {
		t.Fatalf(
			"ожидался 1 рейс, получено: %d",
			len(flights),
		)
	}

	// Проверяем данные рейса и роль пилота.
	if flights[0].Flight.ID != 2 {
		t.Fatalf(
			"ожидался FlightID=2, получен %d",
			flights[0].Flight.ID,
		)
	}

	if flights[0].Flight.FlightNumber != "SU-205" {
		t.Fatalf(
			"ожидался рейс SU-205, получен %s",
			flights[0].Flight.FlightNumber,
		)
	}

	if flights[0].Role != "captain" {
		t.Fatalf(
			"ожидалась роль captain, получена %s",
			flights[0].Role,
		)
	}
}

func TestGetPilotFlightsWithoutAssignments(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пилот существует, но назначений у него пока нет.
	flights, err := crewService.GetPilotFlights(1)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(flights) != 0 {
		t.Fatalf("ожидалось 0 рейсов, получено %d", len(flights))
	}

	if flights == nil {
		t.Fatal("ожидался пустой срез, получен nil")
	}
}

func TestGetPilotFlightsWithNonExistentPilot(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	flights, err := crewService.GetPilotFlights(999)

	if !errors.Is(err, ErrPilotNotFound) {
		t.Fatalf(
			"ожидалась ErrPilotNotFound, получено: %v",
			err,
		)
	}

	if len(flights) != 0 {
		t.Fatalf(
			"ожидалось 0 рейсов, получено %d",
			len(flights),
		)
	}

	if notifier.CreatedCount != 0 {
		t.Fatal("при чтении рейсов не должно быть уведомлений")
	}
}

func TestUpdateAssignmentRoleConflict(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пилот №1 занимает роль капитана.
	captain, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось назначить капитана: %v", err)
	}

	// Пилот №2 занимает роль второго пилота.
	firstOfficer, err := crewService.CreateAssignment(
		1, 2, "first_officer",
	)
	if err != nil {
		t.Fatalf("не удалось назначить второго пилота: %v", err)
	}

	// Пытаемся назначить пилота №1 вторым пилотом,
	// хотя эта роль уже занята пилотом №2.
	_, err = crewService.UpdateAssignmentRole(
		captain.ID,
		"first_officer",
	)

	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf(
			"ожидалась ErrCrewConflict, получено: %v",
			err,
		)
	}

	// Оба назначения должны сохранить первоначальные роли.
	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 2 {
		t.Fatalf(
			"ожидалось 2 назначения, получено %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	for _, assignment := range crewService.repo.(*memory.CrewRepository).Assignments {
		switch assignment.ID {
		case captain.ID:
			if assignment.Role != "captain" {
				t.Fatal("роль капитана изменилась после конфликта")
			}

		case firstOfficer.ID:
			if assignment.Role != "first_officer" {
				t.Fatal("роль второго пилота изменилась")
			}

		default:
			t.Fatalf(
				"обнаружено неожиданное назначение: %+v",
				assignment,
			)
		}
	}

	if notifier.UpdatedCount != 0 {
		t.Fatal("при конфликте не должно быть уведомления об изменении")
	}

	if notifier.CreatedCount != 2 {
		t.Fatalf(
			"ожидалось 2 уведомления о создании, получено %d",
			notifier.CreatedCount,
		)
	}
}

func TestUpdateAssignmentRoleWithoutATPL(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &TestCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Пилот №2 имеет CPL и может быть вторым пилотом.
	assignment, err := crewService.CreateAssignment(
		1, 2, "first_officer",
	)
	if err != nil {
		t.Fatalf("не удалось создать назначение: %v", err)
	}

	// Пробуем повысить его до капитана без ATPL.
	_, err = crewService.UpdateAssignmentRole(
		assignment.ID,
		"captain",
	)

	if !errors.Is(err, ErrPilotNotQualified) {
		t.Fatalf(
			"ожидалась ErrPilotNotQualified, получено: %v",
			err,
		)
	}

	// Исходная роль должна сохраниться.
	flights, err := crewService.GetPilotFlights(2)
	if err != nil {
		t.Fatalf("ошибка получения рейсов пилота: %v", err)
	}

	if len(flights) != 1 {
		t.Fatalf("ожидался 1 рейс, получено %d", len(flights))
	}

	if flights[0].Role != "first_officer" {
		t.Fatalf(
			"роль изменилась после ошибки: %s",
			flights[0].Role,
		)
	}

	if notifier.UpdatedCount != 0 {
		t.Fatal("при отказе не должно быть уведомления об изменении")
	}
}

// Уведомитель, который имитирует ошибку отправки.
type FailingCrewNotifier struct{}

func (n *FailingCrewNotifier) AssignmentCreated(
	a model.CrewAssignment,
) error {
	return errors.New("SMTP недоступен")
}

func (n *FailingCrewNotifier) AssignmentUpdated(
	a model.CrewAssignment,
) error {
	return errors.New("SMTP недоступен")
}

func (n *FailingCrewNotifier) AssignmentDeleted(
	a model.CrewAssignment,
) error {
	return errors.New("SMTP недоступен")
}

func TestNotificationFailureAfterAssignmentCreation(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := &FailingCrewNotifier{}

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	assignment, err := crewService.CreateAssignment(
		1, 1, "captain",
	)

	// Сбой SMTP не должен препятствовать созданию назначения.
	if err != nil {
		t.Fatalf(
			"сбой уведомления не должен препятствовать созданию назначения: %v",
			err,
		)
	}

	// Проверяем идентификатор созданного назначения.
	if assignment.ID != 1 {
		t.Fatalf(
			"ожидался ID назначения 1, получен %d",
			assignment.ID,
		)
	}

	// Проверяем статус назначения.
	if assignment.Status != "active" {
		t.Fatalf(
			"ожидался статус active, получен %s",
			assignment.Status,
		)
	}

	// Проверяем сохранение назначения в хранилище.
	if !mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("назначение не сохранилось после ошибки уведомления")
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 {
		t.Fatalf(
			"ожидалось 1 назначение, получено %d",
			len(crewService.repo.(*memory.CrewRepository).Assignments),
		)
	}

	// Проверяем содержимое сохранённого назначения.
	if crewService.repo.(*memory.CrewRepository).Assignments[0] != assignment {
		t.Fatal("сохранённое назначение отличается от возвращённого")
	}
}

func TestCrewReadiness(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := NewLogCrewNotifier()

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	if mustValue(crewService.IsCrewReady(1)) {
		t.Fatal("пустой экипаж не должен считаться готовым")
	}

	captain, err := crewService.CreateAssignment(
		1, 1, "captain",
	)

	if err != nil {
		t.Fatalf("ошибка назначения КВС: %v", err)
	}

	if mustValue(crewService.IsCrewReady(1)) {
		t.Fatal("экипаж без второго пилота не готов")
	}

	_, err = crewService.CreateAssignment(
		1, 2, "first_officer",
	)

	if err != nil {
		t.Fatalf("ошибка назначения второго пилота: %v", err)
	}

	if !mustValue(crewService.IsCrewReady(1)) {
		t.Fatal("полностью сформированный экипаж должен быть готов")
	}

	if err := crewService.DeleteAssignment(captain.ID); err != nil {
		t.Fatalf("ошибка удаления назначения: %v", err)
	}

	if mustValue(crewService.IsCrewReady(1)) {
		t.Fatal("после удаления КВС экипаж не должен быть готов")
	}

	if mustValue(crewService.IsCrewReady(999)) {
		t.Fatal("экипаж несуществующего рейса не может быть готов")
	}
}

func TestCancelFlightWithActiveCrew(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()

	crewService := newTestCrewService(
		flightService,
		pilotService,
		NewLogCrewNotifier(),
	)

	_, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatal(err)
	}

	_, err = crewService.CreateAssignment(1, 2, "first_officer")
	if err != nil {
		t.Fatal(err)
	}

	if !mustValue(crewService.IsCrewReady(1)) {
		t.Fatal("экипаж должен быть готов до отмены")
	}

	cancelledFlight, err := crewService.CancelFlight(1)
	if err != nil {
		t.Fatalf("ошибка отмены рейса: %v", err)
	}

	if cancelledFlight.Status != "cancelled" {
		t.Fatal("рейс должен иметь статус cancelled")
	}

	storedFlight, found := mustFound(flightService.GetByID(1))
	if !found || storedFlight.Status != "cancelled" {
		t.Fatal("статус рейса не сохранён")
	}

	if mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("у отменённого рейса остались активные назначения")
	}

	if mustValue(crewService.IsCrewReady(1)) {
		t.Fatal("экипаж отменённого рейса не может быть готов")
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 2 {
		t.Fatal("история назначений должна сохраняться")
	}

	for _, assignment := range crewService.repo.(*memory.CrewRepository).Assignments {
		if assignment.Status != "cancelled" {
			t.Fatal("назначение должно иметь статус cancelled")
		}
	}

	flights, err := crewService.GetPilotFlights(1)
	if err != nil {
		t.Fatal(err)
	}

	if len(flights) != 0 {
		t.Fatal("отменённый рейс не должен входить в активные назначения")
	}
}

func TestCancelAlreadyCancelledFlight(t *testing.T) {
	flightService := newTestFlightService()

	crewService := newTestCrewService(
		flightService,
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	before, _ := mustFound(flightService.GetByID(3))

	_, err := crewService.CancelFlight(3)

	if !errors.Is(err, ErrFlightCannotBeCancelled) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	after, _ := mustFound(flightService.GetByID(3))

	if before != after {
		t.Fatal("данные рейса изменились после отказа")
	}
}

func TestCancelNonexistentFlight(t *testing.T) {
	crewService := newTestCrewService(
		newTestFlightService(),
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	_, err := crewService.CancelFlight(999)

	if !errors.Is(err, ErrFlightNotFound) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
}

func TestAssignmentAfterFlightCancellation(t *testing.T) {
	crewService := newTestCrewService(
		newTestFlightService(),
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	_, err := crewService.CancelFlight(1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = crewService.CreateAssignment(1, 1, "captain")

	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf("ожидался запрет назначения: %v", err)
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 0 {
		t.Fatal("назначение не должно было создаваться")
	}
}

func TestDeletePilotWithoutAssignments(t *testing.T) {
	pilotService := newTestPilotService()

	crewService := newTestCrewService(
		newTestFlightService(),
		pilotService,
		NewLogCrewNotifier(),
	)

	err := pilotService.Delete(
		1,
		crewService.HasActivePilotAssignments,
	)

	if err != nil {
		t.Fatalf("ошибка удаления пилота: %v", err)
	}

	if _, found := mustFound(pilotService.GetByID(1)); found {
		t.Fatal("пилот не был удалён")
	}

	if len(mustValue(pilotService.GetAll())) != 3 {
		t.Fatal("после удаления должно остаться три пилота")
	}
}

func TestDeletePilotWithActiveAssignment(t *testing.T) {
	pilotService := newTestPilotService()

	crewService := newTestCrewService(
		newTestFlightService(),
		pilotService,
		NewLogCrewNotifier(),
	)

	_, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatal(err)
	}

	err = pilotService.Delete(
		1,
		crewService.HasActivePilotAssignments,
	)

	if !errors.Is(err, ErrPilotHasActiveAssignments) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if _, found := mustFound(pilotService.GetByID(1)); !found {
		t.Fatal("пилот не должен был удаляться")
	}

	if len(mustValue(pilotService.GetAll())) != 4 {
		t.Fatal("количество пилотов не должно изменяться")
	}

	if !mustValue(crewService.HasActivePilotAssignments(1)) {
		t.Fatal("действующее назначение должно сохраниться")
	}
}

func TestDeleteNonexistentPilot(t *testing.T) {
	pilotService := newTestPilotService()

	crewService := newTestCrewService(
		newTestFlightService(),
		pilotService,
		NewLogCrewNotifier(),
	)

	err := pilotService.Delete(
		999,
		crewService.HasActivePilotAssignments,
	)

	if !errors.Is(err, ErrPilotNotFound) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(mustValue(pilotService.GetAll())) != 4 {
		t.Fatal("количество пилотов не должно изменяться")
	}
}

func TestDeletePilotAfterFlightCancellation(t *testing.T) {
	pilotService := newTestPilotService()

	crewService := newTestCrewService(
		newTestFlightService(),
		pilotService,
		NewLogCrewNotifier(),
	)

	_, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatal(err)
	}

	_, err = crewService.CancelFlight(1)
	if err != nil {
		t.Fatal(err)
	}

	err = pilotService.Delete(
		1,
		crewService.HasActivePilotAssignments,
	)

	if err != nil {
		t.Fatalf("пилота без активных назначений можно удалить: %v", err)
	}

	if _, found := mustFound(pilotService.GetByID(1)); found {
		t.Fatal("пилот не был удалён")
	}
}

func TestReplacePilotSuccessfully(t *testing.T) {
	crewService := newTestCrewService(
		newTestFlightService(),
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	original, err := crewService.CreateAssignment(
		1, 1, "captain",
	)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := crewService.ReplacePilot(original.ID, 4)
	if err != nil {
		t.Fatalf("ошибка замены пилота: %v", err)
	}

	if updated.PilotID != 4 {
		t.Fatal("пилот не был заменён")
	}

	if updated.ID != original.ID ||
		updated.Role != original.Role ||
		updated.FlightID != original.FlightID ||
		updated.Status != original.Status {

		t.Fatal("остальные сведения назначения изменились")
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 {
		t.Fatal("количество назначений не должно изменяться")
	}

	if mustValue(crewService.HasActivePilotAssignments(1)) {
		t.Fatal("у прежнего пилота осталось назначение")
	}

	if !mustValue(crewService.HasActivePilotAssignments(4)) {
		t.Fatal("новый пилот не получил назначение")
	}
}

func TestReplacePilotWithUnqualifiedCandidate(t *testing.T) {
	crewService := newTestCrewService(
		newTestFlightService(),
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	original, err := crewService.CreateAssignment(
		1, 1, "captain",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Пилот 2 имеет CPL и не может быть командиром.
	_, err = crewService.ReplacePilot(original.ID, 2)

	if !errors.Is(err, ErrPilotNotQualified) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 ||
		crewService.repo.(*memory.CrewRepository).Assignments[0] != original {

		t.Fatal("первоначальное назначение должно сохраниться")
	}
}

func TestReplacePilotWithAlreadyAssignedCandidate(t *testing.T) {
	crewService := newTestCrewService(
		newTestFlightService(),
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	original, err := crewService.CreateAssignment(
		1, 1, "captain",
	)
	if err != nil {
		t.Fatal(err)
	}

	second, err := crewService.CreateAssignment(
		1, 4, "first_officer",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = crewService.ReplacePilot(original.ID, 4)

	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 2 ||
		crewService.repo.(*memory.CrewRepository).Assignments[0] != original ||
		crewService.repo.(*memory.CrewRepository).Assignments[1] != second {

		t.Fatal("состав экипажа изменился после отказа")
	}
}

func TestReplacePilotWithNonexistentCandidate(t *testing.T) {
	crewService := newTestCrewService(
		newTestFlightService(),
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	original, err := crewService.CreateAssignment(
		1, 1, "captain",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = crewService.ReplacePilot(original.ID, 999)

	if !errors.Is(err, ErrPilotNotFound) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 1 ||
		crewService.repo.(*memory.CrewRepository).Assignments[0] != original {

		t.Fatal("назначение изменилось после отказа")
	}
}

func TestReplacePilotInNonexistentAssignment(t *testing.T) {
	crewService := newTestCrewService(
		newTestFlightService(),
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	_, err := crewService.ReplacePilot(999, 4)

	if !errors.Is(err, ErrAssignmentNotFound) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(crewService.repo.(*memory.CrewRepository).Assignments) != 0 {
		t.Fatal("назначение не должно было создаваться")
	}
}

func TestEmailNotifierPersonalRecipient(t *testing.T) {
	notifier := &EmailCrewNotifier{
		pilotService: newTestPilotService(),
	}

	recipient, err := notifier.recipient(1)

	if err != nil {
		t.Fatal(err)
	}

	if recipient != "ivanov@example.com" {
		t.Fatalf("неверный получатель: %s", recipient)
	}

	recipient, err = notifier.recipient(2)

	if err != nil {
		t.Fatal(err)
	}

	if recipient != "petrov@example.com" {
		t.Fatalf("неверный получатель: %s", recipient)
	}
}

func TestEmailNotifierDemoRecipient(t *testing.T) {
	notifier := &EmailCrewNotifier{
		config: EmailConfig{
			To: "demo@example.com",
		},
		pilotService: newTestPilotService(),
	}

	for _, pilotID := range []int{1, 2, 3, 4} {
		recipient, err := notifier.recipient(pilotID)

		if err != nil {
			t.Fatal(err)
		}

		if recipient != "demo@example.com" {
			t.Fatalf("неверный получатель: %s", recipient)
		}
	}
}

func TestEmailNotifierNonexistentPilot(t *testing.T) {
	notifier := &EmailCrewNotifier{
		pilotService: newTestPilotService(),
	}

	_, err := notifier.recipient(999)

	if !errors.Is(err, ErrPilotNotFound) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
}

func TestEmailNotifierInvalidRecipient(t *testing.T) {
	pilotService := newTestPilotService()
	pilotService.store.Pilots[0].Email = "invalid-email"

	notifier := &EmailCrewNotifier{
		pilotService: pilotService,
	}

	_, err := notifier.recipient(1)

	if err == nil {
		t.Fatal("некорректный email должен быть отклонён")
	}
}

func TestRejectedAssignmentKeepsStateAndID(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()

	s := newTestCrewService(
		flightService,
		pilotService,
		NewLogCrewNotifier(),
	)

	first, err := s.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatal(err)
	}

	before, err := s.GetFlightCrew(1)
	if err != nil {
		t.Fatal(err)
	}

	// БП-01: повторное назначение пилота.
	_, err = s.CreateAssignment(1, 1, "captain")

	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf("ожидался конфликт назначения, получено %v", err)
	}

	after, err := s.GetFlightCrew(1)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(before, after) {
		t.Fatal("состав экипажа изменился после конфликта")
	}

	// БП-02: роль командира уже занята.
	_, err = s.CreateAssignment(1, 4, "captain")

	if !errors.Is(err, ErrCrewConflict) {
		t.Fatalf("ожидался конфликт роли, получено %v", err)
	}

	after, err = s.GetFlightCrew(1)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(before, after) {
		t.Fatal("состав экипажа изменился после конфликта роли")
	}

	// БП-03: пилот с CPL не может быть командиром.
	_, err = s.CreateAssignment(1, 2, "captain")

	if !errors.Is(err, ErrPilotNotQualified) {
		t.Fatalf("ожидался отказ по квалификации, получено %v", err)
	}

	after, err = s.GetFlightCrew(1)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(before, after) {
		t.Fatal("состав экипажа изменился после отказа по квалификации")
	}

	// Отказы не должны расходовать идентификаторы.
	second, err := s.CreateAssignment(1, 2, "first_officer")
	if err != nil {
		t.Fatal(err)
	}

	if second.ID != first.ID+1 {
		t.Fatalf(
			"отказы израсходовали ID: первый=%d, второй=%d",
			first.ID,
			second.ID,
		)
	}
}

func TestDeletedAssignmentIDIsNotReused(t *testing.T) {
	s := newTestCrewService(
		newTestFlightService(),
		newTestPilotService(),
		NewLogCrewNotifier(),
	)

	first, err := s.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteAssignment(first.ID); err != nil {
		t.Fatal(err)
	}

	second, err := s.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatal(err)
	}

	if second.ID <= first.ID {
		t.Fatalf(
			"ID удалённого назначения использован повторно: %d",
			second.ID,
		)
	}
}
