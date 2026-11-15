package service

import (
	"aviamess/internal/model"
)

type CrewService interface {
	CreateAssignment(flightID int, pilotID int, role string) (model.CrewAssignment, error)
	GetPilotFlights(pilotID int) ([]model.PilotFlight, error)
	HasActiveAssignments(flightID int) bool
	DeleteAssignment(id int) error
	UpdateAssignmentRole(id int, role string) (model.CrewAssignment, error)
}
