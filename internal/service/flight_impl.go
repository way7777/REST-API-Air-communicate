package service

import (
	"aviamess/internal/model"
	"fmt"
	"strings"
	"time"
)

type FlightServiceImpl struct {
	flights []model.Flight
}

func NewFlightService() *FlightServiceImpl {
	msk := time.FixedZone("MSK", 3*60*60)

	return &FlightServiceImpl{
		flights: []model.Flight{
			{
				ID:               1,
				FlightNumber:     "SU-101",
				DepartureAirport: "SVO",
				ArrivalAirport:   "KZN",
				DepartureTime:    time.Date(2026, 11, 15, 10, 0, 0, 0, msk),
				ArrivalTime:      time.Date(2026, 11, 15, 11, 30, 0, 0, msk),
				AircraftType:     "Airbus A320",
				Status:           "planned",
			},
			{
				ID:               2,
				FlightNumber:     "SU-205",
				DepartureAirport: "SVO",
				ArrivalAirport:   "AER",
				DepartureTime:    time.Date(2026, 11, 16, 9, 0, 0, 0, msk),
				ArrivalTime:      time.Date(2026, 11, 16, 11, 30, 0, 0, msk),
				AircraftType:     "Boeing 737",
				Status:           "planned",
			},
			{
				ID:               3,
				FlightNumber:     "SU-310",
				DepartureAirport: "LED",
				ArrivalAirport:   "DME",
				DepartureTime:    time.Date(2026, 11, 17, 14, 0, 0, 0, msk),
				ArrivalTime:      time.Date(2026, 11, 17, 15, 30, 0, 0, msk),
				AircraftType:     "Airbus A320",
				Status:           "cancelled",
			},
		},
	}
}

func (s *FlightServiceImpl) GetAll(status string) []model.Flight {
	result := []model.Flight{}

	for _, f := range s.flights {
		if status == "" || f.Status == status {
			result = append(result, f)
		}
	}

	return result
}

func (s *FlightServiceImpl) GetByID(id int) (model.Flight, bool) {
	for _, f := range s.flights {
		if f.ID == id {
			return f, true
		}
	}

	return model.Flight{}, false
}

func (s *FlightServiceImpl) Create(
	newFlight model.Flight,
) (model.Flight, error) {

	var missingFields []string

	if newFlight.FlightNumber == "" {
		missingFields = append(
			missingFields, "номер рейса (flightNumber)",
		)
	}

	if newFlight.DepartureAirport == "" {
		missingFields = append(
			missingFields, "аэропорт вылета (departureAirport)",
		)
	}

	if newFlight.ArrivalAirport == "" {
		missingFields = append(
			missingFields, "аэропорт прибытия (arrivalAirport)",
		)
	}

	if newFlight.AircraftType == "" {
		missingFields = append(
			missingFields, "тип самолёта (aircraftType)",
		)
	}

	if newFlight.DepartureTime.IsZero() {
		missingFields = append(
			missingFields, "время вылета (departureTime)",
		)
	}

	if newFlight.ArrivalTime.IsZero() {
		missingFields = append(
			missingFields, "время прибытия (arrivalTime)",
		)
	}

	if len(missingFields) > 0 {
		return model.Flight{}, fmt.Errorf(
			"Невозможно создать рейс: не все обязательные поля заполнены. Укажите: %s.",
			strings.Join(missingFields, ", "),
		)
	}

	if newFlight.DepartureAirport == newFlight.ArrivalAirport {
		return model.Flight{}, fmt.Errorf(
			"Невозможно создать рейс %s: аэропорт вылета %s совпадает с аэропортом прибытия %s. Аэропорты вылета и прибытия должны различаться.",
			newFlight.FlightNumber,
			newFlight.DepartureAirport,
			newFlight.ArrivalAirport,
		)
	}

	if !newFlight.ArrivalTime.After(newFlight.DepartureTime) {
		return model.Flight{}, fmt.Errorf(
			"Невозможно создать рейс %s из %s в %s: время прибытия должно быть позже времени вылета. Вылет: %s. Прибытие: %s.",
			newFlight.FlightNumber,
			newFlight.DepartureAirport,
			newFlight.ArrivalAirport,
			formatDateTime(newFlight.DepartureTime),
			formatDateTime(newFlight.ArrivalTime),
		)
	}

	newID := 1

	for _, f := range s.flights {
		if f.FlightNumber == newFlight.FlightNumber &&
			f.DepartureTime.Equal(newFlight.DepartureTime) {

			return model.Flight{}, newContextError(
				ErrFlightAlreadyExists,
				"Невозможно создать рейс: рейс %s уже существует. Номер рейса и время вылета должны быть уникальными в совокупности.",
				describeFlight(f),
			)
		}

		if f.ID >= newID {
			newID = f.ID + 1
		}
	}

	newFlight.ID = newID
	newFlight.Status = "planned"

	s.flights = append(s.flights, newFlight)

	return newFlight, nil
}

func (s *FlightServiceImpl) Delete(
	id int,
	hasActiveAssignments func(int) bool,
) error {

	for i, f := range s.flights {
		if f.ID != id {
			continue
		}

		if hasActiveAssignments(id) {
			return newContextError(
				ErrFlightHasActiveAssignments,
				"Невозможно удалить рейс %s: на него имеются активные назначения членов экипажа. Сначала прекратите активные назначения.",
				describeFlight(f),
			)
		}

		s.flights = append(
			s.flights[:i],
			s.flights[i+1:]...,
		)

		return nil
	}

	return newContextError(
		ErrFlightNotFound,
		"Авиарейс с идентификатором %d не найден.",
		id,
	)
}

func (s *FlightServiceImpl) Cancel(
	id int,
) (model.Flight, error) {

	for i, f := range s.flights {
		if f.ID != id {
			continue
		}

		if f.Status != "planned" {

			switch f.Status {

			case "cancelled":
				return model.Flight{}, newContextError(
					ErrFlightCannotBeCancelled,
					"Рейс %s уже отменён. Повторная отмена невозможна.",
					describeFlight(f),
				)

			case "completed":
				return model.Flight{}, newContextError(
					ErrFlightCannotBeCancelled,
					"Рейс %s уже завершён. Отмена завершённого рейса невозможна.",
					describeFlight(f),
				)

			default:
				return model.Flight{}, newContextError(
					ErrFlightCannotBeCancelled,
					"Невозможно отменить рейс %s: текущий статус — %s. Отменить можно только запланированный рейс.",
					describeFlight(f),
					flightStatusName(f.Status),
				)
			}
		}

		s.flights[i].Status = "cancelled"

		return s.flights[i], nil
	}

	return model.Flight{}, newContextError(
		ErrFlightNotFound,
		"Авиарейс с идентификатором %d не найден.",
		id,
	)
}
