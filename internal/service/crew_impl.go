package service

import (
	"aviamess/internal/crew"
	"fmt"
	"time"
)

type CrewServiceImpl struct {
	assignments []crew.CrewAssignment

	flightService FlightService
	pilotService  PilotService
}

func NewCrewService(
	flightService FlightService,
	pilotService PilotService,
) *CrewServiceImpl {
	return &CrewServiceImpl{
		assignments:   []crew.CrewAssignment{},
		flightService: flightService,
		pilotService:  pilotService,
	}
}

func (s *CrewServiceImpl) CreateAssignment(
	flightID int,
	request crew.CreateCrewAssignmentRequest,
) (crew.CrewAssignment, error) {

	selectedFlight, found := s.flightService.GetByID(flightID)

	if !found {
		return crew.CrewAssignment{}, ErrFlightNotFound
	}

	selectedPilot, found := s.pilotService.GetByID(request.PilotID)

	if !found {
		return crew.CrewAssignment{}, ErrPilotNotFound
	}

	if request.Role != "captain" && request.Role != "first_officer" {
		return crew.CrewAssignment{}, ErrInvalidCrewRole
	}

	if selectedFlight.Status != "planned" {
		return crew.CrewAssignment{},
			fmt.Errorf("%w: назначение возможно только на запланированный рейс", ErrCrewConflict)
	}

	hasRating := false

	for _, aircraftType := range selectedPilot.AircraftRatings {
		if aircraftType == selectedFlight.AircraftType {
			hasRating = true
			break
		}
	}

	if !hasRating {
		return crew.CrewAssignment{},
			fmt.Errorf("%w: отсутствует допуск к данному типу самолёта", ErrPilotNotQualified)
	}

	medicalValidUntil, err := time.Parse(
		"2006-01-02",
		selectedPilot.MedicalValidUntil,
	)
	if err != nil {
		return crew.CrewAssignment{},
			fmt.Errorf("%w: некорректная дата медицинского заключения", ErrPilotNotQualified)
	}

	departureTime, err := time.Parse(
		time.RFC3339,
		selectedFlight.DepartureTime,
	)
	if err != nil {
		return crew.CrewAssignment{},
			fmt.Errorf("%w: некорректное время вылета рейса", ErrInvalidFlightSchedule)
	}

	departureDate := departureTime.Format("2006-01-02")
	medicalExpiryDate := medicalValidUntil.Format("2006-01-02")

	if medicalExpiryDate < departureDate {
		return crew.CrewAssignment{},
			fmt.Errorf("%w: срок действия медицинского заключения истёк", ErrPilotNotQualified)
	}

	switch request.Role {
	case "captain":
		if selectedPilot.LicenseType != "ATPL" {
			return crew.CrewAssignment{},
				fmt.Errorf("%w: для назначения КВС требуется свидетельство ATPL", ErrPilotNotQualified)
		}

	case "first_officer":
		if selectedPilot.LicenseType != "CPL" &&
			selectedPilot.LicenseType != "ATPL" {
			return crew.CrewAssignment{},
				fmt.Errorf("%w: для назначения второго пилота требуется CPL или ATPL", ErrPilotNotQualified)
		}
	}

	for _, assignment := range s.assignments {
		if assignment.FlightID != flightID || assignment.Status != "active" {
			continue
		}

		if assignment.PilotID == request.PilotID {
			return crew.CrewAssignment{},
				fmt.Errorf("%w: пилот уже назначен на данный рейс", ErrCrewConflict)
		}

		if assignment.Role == request.Role {
			return crew.CrewAssignment{},
				fmt.Errorf("%w: указанная роль в экипаже уже занята", ErrCrewConflict)
		}
	}

	arrivalTime, err := time.Parse(
		time.RFC3339,
		selectedFlight.ArrivalTime,
	)

	if err != nil || !arrivalTime.After(departureTime) {
		return crew.CrewAssignment{},
			ErrInvalidFlightSchedule
	}

	for _, assignment := range s.assignments {
		if assignment.PilotID != request.PilotID ||
			assignment.Status != "active" {
			continue
		}

		otherFlight, found := s.flightService.GetByID(assignment.FlightID)

		if !found {
			return crew.CrewAssignment{},
				ErrAssignmentFlightNotFound
		}

		if otherFlight.Status != "planned" {
			continue
		}

		otherDeparture, err := time.Parse(
			time.RFC3339,
			otherFlight.DepartureTime,
		)
		if err != nil {
			return crew.CrewAssignment{},
				fmt.Errorf("%w: некорректное время вылета другого рейса", ErrInvalidFlightSchedule)
		}

		otherArrival, err := time.Parse(
			time.RFC3339,
			otherFlight.ArrivalTime,
		)
		if err != nil || !otherArrival.After(otherDeparture) {
			return crew.CrewAssignment{},
				ErrInvalidFlightSchedule
		}

		if departureTime.Before(otherArrival) &&
			otherDeparture.Before(arrivalTime) {
			return crew.CrewAssignment{},
				fmt.Errorf("%w: пилот уже назначен на пересекающийся рейс", ErrCrewConflict)
		}
	}

	newID := 1

	for _, assignment := range s.assignments {
		if assignment.ID >= newID {
			newID = assignment.ID + 1
		}
	}

	newAssignment := crew.CrewAssignment{
		ID:       newID,
		FlightID: flightID,
		PilotID:  request.PilotID,
		Role:     request.Role,
		Status:   "active",
	}

	s.assignments = append(s.assignments, newAssignment)

	return newAssignment, nil

}

func (s *CrewServiceImpl) GetPilotFlights(
	pilotID int,
) ([]crew.PilotFlightResponse, error) {

	_, found := s.pilotService.GetByID(pilotID)

	if !found {
		return nil, ErrPilotNotFound
	}

	result := []crew.PilotFlightResponse{}

	for _, assignment := range s.assignments {
		if assignment.PilotID != pilotID ||
			assignment.Status != "active" {
			continue
		}

		f, found := s.flightService.GetByID(assignment.FlightID)

		if !found {
			return nil, ErrAssignmentFlightNotFound
		}

		pilotFlight := crew.PilotFlightResponse{
			FlightID:         f.ID,
			FlightNumber:     f.FlightNumber,
			DepartureAirport: f.DepartureAirport,
			ArrivalAirport:   f.ArrivalAirport,
			DepartureTime:    f.DepartureTime,
			ArrivalTime:      f.ArrivalTime,
			AircraftType:     f.AircraftType,
			FlightStatus:     f.Status,
			CrewRole:         assignment.Role,
		}

		result = append(result, pilotFlight)
	}

	return result, nil
}
