package service

import (
	"aviamess/internal/model"
	"strings"
	"testing"
	"time"
)

func TestInternationalFlightRequiresEnglishLevel4(t *testing.T) {
	flightService := NewFlightService()
	pilotService := NewPilotService()
	notifier := NewLogCrewNotifier()
	crewService := NewCrewService(flightService, pilotService, notifier)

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

	if !strings.Contains(err.Error(), "уровень английского ICAO") {
		t.Fatalf("ожидалась ошибка проверки английского, получено: %v", err)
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
}

func (n *TestCrewNotifier) AssignmentCreated(a model.CrewAssignment) error {
	n.CreatedCount++
	return nil
}

func (n *TestCrewNotifier) AssignmentUpdated(a model.CrewAssignment) error {
	return nil
}

func (n *TestCrewNotifier) AssignmentDeleted(a model.CrewAssignment) error {
	return nil
}

func TestAssignmentCreatedNotification(t *testing.T) {
	flightService := NewFlightService()
	pilotService := NewPilotService()

	notifier := &TestCrewNotifier{}

	crewService := NewCrewService(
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
