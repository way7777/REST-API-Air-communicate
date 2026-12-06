package service

import (
	"aviamess/internal/model"
	"errors"
	"testing"
	"time"
)

func TestCannotDeleteFlightWithActiveCrew(t *testing.T) {
	flightService := newTestFlightService()

	// Имитируем наличие активного назначения экипажа.
	hasActiveAssignments := func(flightID int) (bool, error) { return flightID == 1, nil }

	// Пытаемся удалить рейс, у которого есть активный экипаж.
	err := flightService.Delete(1, hasActiveAssignments)

	// Проверяем, что получена нужная ошибка.
	if !errors.Is(err, ErrFlightHasActiveAssignments) {
		t.Fatalf(
			"ожидалась ErrFlightHasActiveAssignments, получено: %v",
			err,
		)
	}

	// Проверяем, что рейс остался в системе.
	flight, exists := mustFound(flightService.GetByID(1))

	if !exists {
		t.Fatal("рейс был удалён, несмотря на активный экипаж")
	}

	if flight.FlightNumber != "SU-101" {
		t.Fatalf(
			"ожидался рейс SU-101, получен: %s",
			flight.FlightNumber,
		)
	}
}

func TestDeleteFlightWithoutActiveCrew(t *testing.T) {
	flightService := newTestFlightService()

	// Активных назначений экипажа нет.
	hasActiveAssignments := func(flightID int) (bool, error) { return false, nil }

	// Удаляем рейс с ID = 1.
	err := flightService.Delete(1, hasActiveAssignments)

	if err != nil {
		t.Fatalf("не удалось удалить рейс: %v", err)
	}

	// Проверяем, что рейс действительно удалён.
	_, exists := mustFound(flightService.GetByID(1))

	if exists {
		t.Fatal("рейс остался в системе после удаления")
	}

	// Проверяем, что остальные рейсы сохранились.
	flights := mustValue(flightService.GetAll(""))

	if len(flights) != 2 {
		t.Fatalf(
			"ожидалось 2 рейса после удаления, получено: %d",
			len(flights),
		)
	}
}

func TestDeleteNonExistentFlight(t *testing.T) {
	flightService := newTestFlightService()

	hasActiveAssignments := func(flightID int) (bool, error) { return false, nil }

	// Пытаемся удалить несуществующий рейс.
	err := flightService.Delete(999, hasActiveAssignments)

	if !errors.Is(err, ErrFlightNotFound) {
		t.Fatalf(
			"ожидалась ErrFlightNotFound, получено: %v",
			err,
		)
	}

	// Проверяем, что существующие рейсы не затронуты.
	flights := mustValue(flightService.GetAll(""))

	if len(flights) != 3 {
		t.Fatalf(
			"ожидалось 3 рейса, получено: %d",
			len(flights),
		)
	}
}

func TestCreateFlightWithoutRequiredFields(t *testing.T) {
	flightService := newTestFlightService()

	// Пытаемся создать рейс с пустыми полями.
	newFlight := model.Flight{}

	_, err := flightService.Create(newFlight)

	if err == nil {
		t.Fatal("ожидалась ошибка при создании рейса без обязательных полей")
	}

	// Проверяем, что рейс не добавился.
	flights := mustValue(flightService.GetAll(""))

	if len(flights) != 3 {
		t.Fatalf(
			"ожидалось 3 рейса, получено: %d",
			len(flights),
		)
	}
}

func TestCreateFlightWithInvalidArrivalTime(t *testing.T) {
	flightService := newTestFlightService()

	departure := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)

	newFlight := model.Flight{
		FlightNumber:     "SU-999",
		DepartureAirport: "SVO",
		ArrivalAirport:   "KZN",
		DepartureTime:    departure,
		ArrivalTime:      departure.Add(-time.Hour),
		AircraftType:     "Airbus A320",
	}

	_, err := flightService.Create(newFlight)

	if err == nil {
		t.Fatal("ожидалась ошибка: время прибытия раньше времени вылета")
	}

	// Убеждаемся, что некорректный рейс не добавлен.
	if len(mustValue(flightService.GetAll(""))) != 3 {
		t.Fatal("рейс с некорректным временем был сохранён")
	}
}

func TestCreateFlightWithSameAirports(t *testing.T) {
	flightService := newTestFlightService()

	newFlight := model.Flight{
		FlightNumber:     "SU-999",
		DepartureAirport: "SVO",
		ArrivalAirport:   "SVO",
		DepartureTime:    time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC),
		ArrivalTime:      time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
		AircraftType:     "Airbus A320",
	}

	_, err := flightService.Create(newFlight)

	if err == nil {
		t.Fatal("ожидалась ошибка при совпадении аэропортов")
	}

	// Убеждаемся, что некорректный рейс не сохранился.
	if len(mustValue(flightService.GetAll(""))) != 3 {
		t.Fatal("рейс с одинаковыми аэропортами был сохранён")
	}
}

func TestCreateDuplicateFlightWithDifferentTimezones(t *testing.T) {
	flightService := newTestFlightService()

	// SU-101 уже существует в сервисе:
	// 15 ноября 2026 года, 10:00 по Москве (+03:00).

	// Указываем то же время, но в UTC.
	newFlight := model.Flight{
		FlightNumber:     "SU-101",
		DepartureAirport: "SVO",
		ArrivalAirport:   "KZN",
		DepartureTime:    time.Date(2026, 11, 15, 7, 0, 0, 0, time.UTC),
		ArrivalTime:      time.Date(2026, 11, 15, 8, 30, 0, 0, time.UTC),
		AircraftType:     "Airbus A320",
	}

	_, err := flightService.Create(newFlight)

	if !errors.Is(err, ErrFlightAlreadyExists) {
		t.Fatalf(
			"ожидалась ErrFlightAlreadyExists, получено: %v",
			err,
		)
	}

	// Проверяем, что дубликат не добавился.
	flights := mustValue(flightService.GetAll(""))

	if len(flights) != 3 {
		t.Fatalf(
			"ожидалось 3 рейса, получено: %d",
			len(flights),
		)
	}
}

func TestCreateFlightSuccessfully(t *testing.T) {
	flightService := newTestFlightService()

	newFlight := model.Flight{
		FlightNumber:     "SU-500",
		DepartureAirport: "SVO",
		ArrivalAirport:   "LED",
		DepartureTime:    time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
		ArrivalTime:      time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC),
		AircraftType:     "Airbus A320",
	}

	created, err := flightService.Create(newFlight)
	if err != nil {
		t.Fatalf("не удалось создать рейс: %v", err)
	}

	// Проверяем автоматическое присвоение идентификатора.
	if created.ID != 4 {
		t.Errorf("ожидался ID=4, получен ID=%d", created.ID)
	}

	// Проверяем начальный статус рейса.
	if created.Status != "planned" {
		t.Errorf("ожидался статус planned, получен %s", created.Status)
	}

	// Проверяем, что рейс сохранился.
	saved, exists := mustFound(flightService.GetByID(created.ID))
	if !exists {
		t.Fatal("созданный рейс не найден")
	}

	if saved.FlightNumber != "SU-500" {
		t.Errorf("ожидался номер SU-500, получен %s", saved.FlightNumber)
	}

	// Изначально было 3 рейса, после создания должно быть 4.
	if len(mustValue(flightService.GetAll(""))) != 4 {
		t.Fatal("после создания должно быть 4 рейса")
	}
}
