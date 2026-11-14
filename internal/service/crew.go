package service

import "aviamess/internal/crew"

type CrewService interface {
	CreateAssignment(
		flightID int,
		request crew.CreateCrewAssignmentRequest,
	) (crew.CrewAssignment, error)

	GetPilotFlights(pilotID int) ([]crew.PilotFlightResponse, error)
}
