package mapper

import (
	"aviamess/internal/crew"
	"aviamess/internal/model"
	"time"
)

func ToPilotFlightResponse(
	f model.Flight,
	role string,
) crew.PilotFlightResponse {
	return crew.PilotFlightResponse{
		FlightID:         f.ID,
		FlightNumber:     f.FlightNumber,
		DepartureAirport: f.DepartureAirport,
		ArrivalAirport:   f.ArrivalAirport,
		DepartureTime:    f.DepartureTime.Format(time.RFC3339),
		ArrivalTime:      f.ArrivalTime.Format(time.RFC3339),
		AircraftType:     f.AircraftType,
		FlightStatus:     f.Status,
		CrewRole:         role,
	}
}

func ToCrewAssignmentResponse(a model.CrewAssignment) crew.CrewAssignment {
	return crew.CrewAssignment{
		ID:       a.ID,
		FlightID: a.FlightID,
		PilotID:  a.PilotID,
		Role:     a.Role,
		Status:   a.Status,
	}
}
