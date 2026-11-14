package service

import "aviamess/internal/flight"

type FlightService interface {
	GetAll(status string) []flight.FlightResponse
	GetByID(id int) (flight.FlightResponse, bool)
	Create(request flight.CreateFlightRequest) (flight.FlightResponse, error)
}
