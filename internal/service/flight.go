package service

import "aviamess/internal/model"

type FlightService interface {
	GetAll(status string) []model.Flight
	GetByID(id int) (model.Flight, bool)
	Create(newFlight model.Flight) (model.Flight, error)
	Delete(id int, hasActiveAssignments func(int) bool) error
	Cancel(id int) (model.Flight, error)
}
