package service

import (
	"aviamess/internal/flight"
	"errors"
	"time"
)

type FlightServiceImpl struct {
	flights []flight.FlightResponse
}

func NewFlightService() *FlightServiceImpl {
	return &FlightServiceImpl{
		flights: []flight.FlightResponse{
			{
				ID:               1,
				FlightNumber:     "SU-101",
				DepartureAirport: "SVO",
				ArrivalAirport:   "KZN",
				DepartureTime:    "2026-11-15T10:00:00+03:00",
				ArrivalTime:      "2026-11-15T11:30:00+03:00",
				AircraftType:     "Airbus A320",
				Status:           "planned",
			},
			{
				ID:               2,
				FlightNumber:     "SU-205",
				DepartureAirport: "SVO",
				ArrivalAirport:   "AER",
				DepartureTime:    "2026-11-16T09:00:00+03:00",
				ArrivalTime:      "2026-11-16T11:30:00+03:00",
				AircraftType:     "Boeing 737",
				Status:           "planned",
			},
			{
				ID:               3,
				FlightNumber:     "SU-310",
				DepartureAirport: "LED",
				ArrivalAirport:   "DME",
				DepartureTime:    "2026-11-17T14:00:00+03:00",
				ArrivalTime:      "2026-11-17T15:30:00+03:00",
				AircraftType:     "Airbus A320",
				Status:           "cancelled",
			},
		},
	}
}

func (s *FlightServiceImpl) GetAll(status string) []flight.FlightResponse {
	result := []flight.FlightResponse{}

	for _, f := range s.flights {
		if status == "" || f.Status == status {
			result = append(result, f)
		}
	}

	return result
}

func (s *FlightServiceImpl) GetByID(id int) (flight.FlightResponse, bool) {
	for _, f := range s.flights {
		if f.ID == id {
			return f, true
		}
	}

	return flight.FlightResponse{}, false
}

func (s *FlightServiceImpl) Create(request flight.CreateFlightRequest) (flight.FlightResponse, error) {
	if request.FlightNumber == "" ||
		request.DepartureAirport == "" ||
		request.ArrivalAirport == "" ||
		request.DepartureTime == "" ||
		request.ArrivalTime == "" ||
		request.AircraftType == "" {
		return flight.FlightResponse{}, errors.New("не все обязательные поля заполнены")
	}

	if request.DepartureAirport == request.ArrivalAirport {
		return flight.FlightResponse{}, errors.New("аэропорты вылета и прибытия должны различаться")
	}

	departureTime, err := time.Parse(time.RFC3339, request.DepartureTime)
	if err != nil {
		return flight.FlightResponse{}, errors.New("некорректное время вылета")
	}

	arrivalTime, err := time.Parse(time.RFC3339, request.ArrivalTime)
	if err != nil {
		return flight.FlightResponse{}, errors.New("некорректное время прибытия")
	}

	if !arrivalTime.After(departureTime) {
		return flight.FlightResponse{}, errors.New("время прибытия должно быть позже времени вылета")
	}

	newID := 1

	for _, f := range s.flights {
		if f.FlightNumber == request.FlightNumber &&
			f.DepartureTime == request.DepartureTime {
			return flight.FlightResponse{}, ErrFlightAlreadyExists
		}

		if f.ID >= newID {
			newID = f.ID + 1
		}
	}

	newFlight := flight.FlightResponse{
		ID:               newID,
		FlightNumber:     request.FlightNumber,
		DepartureAirport: request.DepartureAirport,
		ArrivalAirport:   request.ArrivalAirport,
		DepartureTime:    request.DepartureTime,
		ArrivalTime:      request.ArrivalTime,
		AircraftType:     request.AircraftType,
		Status:           "planned",
	}

	s.flights = append(s.flights, newFlight)

	return newFlight, nil
}
