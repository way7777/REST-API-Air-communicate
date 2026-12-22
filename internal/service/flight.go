package service

import "aviamess/internal/model"

type FlightService interface {
	GetAll(status string) ([]model.Flight, error)
	GetByID(id int) (model.Flight, bool, error)
	Create(newFlight model.Flight) (model.Flight, error)
	Delete(id int, hasActiveAssignments func(int) (bool, error)) error
	Cancel(id int) (model.Flight, []model.CrewAssignment, error)
}
