package service

import (
	"aviamess/internal/model"
	"errors"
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

func (s *FlightServiceImpl) Create(newFlight model.Flight) (model.Flight, error) {
	if newFlight.FlightNumber == "" ||
		newFlight.DepartureAirport == "" ||
		newFlight.ArrivalAirport == "" ||
		newFlight.AircraftType == "" ||
		newFlight.DepartureTime.IsZero() ||
		newFlight.ArrivalTime.IsZero() {
		return model.Flight{},
			errors.New("не все обязательные поля заполнены")
	}

	if newFlight.DepartureAirport == newFlight.ArrivalAirport {
		return model.Flight{},
			errors.New("аэропорты вылета и прибытия должны различаться")
	}

	if !newFlight.ArrivalTime.After(newFlight.DepartureTime) {
		return model.Flight{},
			errors.New("время прибытия должно быть позже времени вылета")
	}

	newID := 1

	for _, f := range s.flights {
		if f.FlightNumber == newFlight.FlightNumber &&
			f.DepartureTime.Equal(newFlight.DepartureTime) {
			return model.Flight{}, ErrFlightAlreadyExists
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
			return ErrFlightHasActiveAssignments
		}

		s.flights = append(
			s.flights[:i],
			s.flights[i+1:]...,
		)

		return nil
	}

	return ErrFlightNotFound
}

func (s *FlightServiceImpl) Cancel(id int) (model.Flight, error) {
	for i, f := range s.flights {
		if f.ID != id {
			continue
		}

		if f.Status != "planned" {
			return model.Flight{}, ErrFlightCannotBeCancelled
		}

		s.flights[i].Status = "cancelled"

		return s.flights[i], nil
	}

	return model.Flight{}, ErrFlightNotFound
}
