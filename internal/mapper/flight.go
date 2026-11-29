package mapper

import (
	"aviamess/internal/flight"
	"aviamess/internal/model"
	"fmt"
	"time"
)

func ToFlightResponse(f model.Flight) flight.FlightResponse {
	return flight.FlightResponse{
		ID:               f.ID,
		FlightNumber:     f.FlightNumber,
		DepartureAirport: f.DepartureAirport,
		ArrivalAirport:   f.ArrivalAirport,
		DepartureTime:    f.DepartureTime.Format(time.RFC3339),
		ArrivalTime:      f.ArrivalTime.Format(time.RFC3339),
		AircraftType:     f.AircraftType,
		Status:           f.Status,
		IsInternational:  f.IsInternational,
	}
}

func ToFlightModel(request flight.CreateFlightRequest) (model.Flight, error) {
	departureTime, err := time.Parse(time.RFC3339, request.DepartureTime)
	if err != nil {
		return model.Flight{}, fmt.Errorf("некорректное время вылета: %w", err)
	}

	arrivalTime, err := time.Parse(time.RFC3339, request.ArrivalTime)
	if err != nil {
		return model.Flight{}, fmt.Errorf("некорректное время прибытия: %w", err)
	}

	return model.Flight{
		FlightNumber:     request.FlightNumber,
		DepartureAirport: request.DepartureAirport,
		ArrivalAirport:   request.ArrivalAirport,
		DepartureTime:    departureTime,
		ArrivalTime:      arrivalTime,
		AircraftType:     request.AircraftType,
		IsInternational:  request.IsInternational,
	}, nil
}
