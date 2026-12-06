package service

import (
	"aviamess/internal/model"
	"errors"
	"reflect"
	"testing"
	"time"
)

func newNormalizationTestFlight(
	number, from, to string,
	dep time.Time,
) model.Flight {
	return model.Flight{
		FlightNumber:     number,
		DepartureAirport: from,
		ArrivalAirport:   to,
		DepartureTime:    dep,
		ArrivalTime:      dep.Add(90 * time.Minute),
		AircraftType:     "Airbus A320",
	}
}

func TestRejectedFlightKeepsStateAndID(t *testing.T) {
	s := newTestFlightService()
	before := mustValue(s.GetAll(""))
	dep := time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC)

	if _, err := s.Create(
		newNormalizationTestFlight("SU-500", "SVO", "svo", dep),
	); err == nil {
		t.Fatal("SVO и svo — один аэропорт, ожидался отказ (БП-08)")
	}

	if _, err := s.Create(
		newNormalizationTestFlight(
			" su-101 ",
			"SVO",
			"KZN",
			time.Date(2026, 11, 15, 7, 0, 0, 0, time.UTC),
		),
	); !errors.Is(err, ErrFlightAlreadyExists) {
		t.Fatalf("ожидался дубликат SU-101, получено %v", err)
	}

	if _, err := s.Create(
		newNormalizationTestFlight("   ", "SVO", "LED", dep),
	); err == nil {
		t.Fatal("номер из пробелов должен отклоняться")
	}

	if !reflect.DeepEqual(before, mustValue(s.GetAll(""))) {
		t.Fatal("после отказов данные изменились")
	}

	created, err := s.Create(
		newNormalizationTestFlight(" su-450 ", "svo", "led", dep),
	)

	if err != nil {
		t.Fatal(err)
	}

	if created.ID != 4 ||
		created.FlightNumber != "SU-450" ||
		created.DepartureAirport != "SVO" ||
		created.ArrivalAirport != "LED" {

		t.Fatalf(
			"ожидался id 4 и нормализованные поля, получено %+v",
			created,
		)
	}
}

func TestDeletedFlightIDIsNotReused(t *testing.T) {
	s := newTestFlightService()
	dep := time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC)

	first, err := s.Create(
		newNormalizationTestFlight("SU-450", "SVO", "LED", dep),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.Delete(
		first.ID,
		func(int) (bool, error) { return false, nil },
	); err != nil {
		t.Fatal(err)
	}

	second, err := s.Create(
		newNormalizationTestFlight("SU-451", "SVO", "LED", dep),
	)
	if err != nil {
		t.Fatal(err)
	}

	if second.ID <= first.ID {
		t.Fatalf(
			"ожидался новый id, первый=%d, второй=%d",
			first.ID,
			second.ID,
		)
	}
}
