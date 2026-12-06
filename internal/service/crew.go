package service

import "aviamess/internal/model"

type CrewService interface {
	CreateAssignment(flightID int, pilotID int, role string) (model.CrewAssignment, error)
	GetPilotFlights(pilotID int) ([]model.PilotFlight, error)
	HasActiveAssignments(flightID int) (bool, error)
	DeleteAssignment(id int) error
	UpdateAssignmentRole(id int, role string) (model.CrewAssignment, error)
	IsCrewReady(flightID int) (bool, error)

	CancelFlight(flightID int) (model.Flight, error)
	HasActivePilotAssignments(pilotID int) (bool, error)

	ReplacePilot(assignmentID int, newPilotID int) (model.CrewAssignment, error)

	GetFlightCrew(flightID int) ([]model.CrewAssignment, error)
}
