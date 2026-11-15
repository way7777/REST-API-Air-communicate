package service

import (
	"aviamess/internal/model"
	"fmt"
	"time"
)

type CrewServiceImpl struct {
	assignments []model.CrewAssignment

	flightService FlightService
	pilotService  PilotService
	notifier      CrewNotifier
}

func NewCrewService(
	flightService FlightService,
	pilotService PilotService,
	notifier CrewNotifier,
) *CrewServiceImpl {
	return &CrewServiceImpl{
		assignments:   []model.CrewAssignment{},
		flightService: flightService,
		pilotService:  pilotService,
		notifier:      notifier,
	}
}

func (s *CrewServiceImpl) CreateAssignment(
	flightID int,
	pilotID int,
	role string,
) (model.CrewAssignment, error) {

	selectedFlight, found := s.flightService.GetByID(flightID)

	if !found {
		return model.CrewAssignment{}, ErrFlightNotFound
	}

	selectedPilot, found := s.pilotService.GetByID(pilotID)

	if !found {
		return model.CrewAssignment{}, ErrPilotNotFound
	}

	if selectedFlight.IsInternational && selectedPilot.EnglishLevel < 4 {
		return model.CrewAssignment{},
			fmt.Errorf(
				"%w: для международного рейса требуется уровень английского ICAO не ниже 4",
				ErrPilotNotQualified,
			)
	}

	if role != "captain" && role != "first_officer" {
		return model.CrewAssignment{}, ErrInvalidCrewRole
	}

	if selectedFlight.Status != "planned" {
		return model.CrewAssignment{},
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
		return model.CrewAssignment{},
			fmt.Errorf("%w: отсутствует допуск к данному типу самолёта", ErrPilotNotQualified)
	}

	medicalValidUntil := selectedPilot.MedicalValidUntil

	if medicalValidUntil.IsZero() {
		return model.CrewAssignment{},
			fmt.Errorf("%w: отсутствует срок действия медицинского заключения",
				ErrPilotNotQualified)
	}

	departureTime := selectedFlight.DepartureTime

	departureDate := departureTime.Format(time.DateOnly)
	medicalExpiryDate := medicalValidUntil.Format(time.DateOnly)

	if departureDate > medicalExpiryDate {
		return model.CrewAssignment{},
			fmt.Errorf("%w: срок медицинского заключения истёк",
				ErrPilotNotQualified)
	}

	switch role {
	case "captain":
		if selectedPilot.LicenseType != "ATPL" {
			return model.CrewAssignment{},
				fmt.Errorf("%w: для назначения КВС требуется свидетельство ATPL", ErrPilotNotQualified)
		}

	case "first_officer":
		if selectedPilot.LicenseType != "CPL" &&
			selectedPilot.LicenseType != "ATPL" {
			return model.CrewAssignment{},
				fmt.Errorf("%w: для назначения второго пилота требуется CPL или ATPL", ErrPilotNotQualified)
		}
	}

	for _, assignment := range s.assignments {
		if assignment.FlightID != flightID || assignment.Status != "active" {
			continue
		}

		if assignment.PilotID == pilotID {
			return model.CrewAssignment{},
				fmt.Errorf("%w: пилот уже назначен на данный рейс", ErrCrewConflict)
		}

		if assignment.Role == role {
			return model.CrewAssignment{},
				fmt.Errorf("%w: указанная роль в экипаже уже занята", ErrCrewConflict)
		}
	}

	arrivalTime := selectedFlight.ArrivalTime

	if arrivalTime.IsZero() || !arrivalTime.After(departureTime) {
		return model.CrewAssignment{},
			ErrInvalidFlightSchedule
	}

	for _, assignment := range s.assignments {
		if assignment.PilotID != pilotID ||
			assignment.Status != "active" {
			continue
		}

		otherFlight, found := s.flightService.GetByID(assignment.FlightID)

		if !found {
			return model.CrewAssignment{},
				ErrAssignmentFlightNotFound
		}

		if otherFlight.Status != "planned" {
			continue
		}

		otherDeparture := otherFlight.DepartureTime
		otherArrival := otherFlight.ArrivalTime

		if otherDeparture.IsZero() ||
			otherArrival.IsZero() ||
			!otherArrival.After(otherDeparture) {
			return model.CrewAssignment{},
				ErrInvalidFlightSchedule
		}

		if departureTime.Before(otherArrival) &&
			otherDeparture.Before(arrivalTime) {
			return model.CrewAssignment{},
				fmt.Errorf("%w: пилот уже назначен на пересекающийся рейс", ErrCrewConflict)
		}
	}

	newID := 1

	for _, assignment := range s.assignments {
		if assignment.ID >= newID {
			newID = assignment.ID + 1
		}
	}

	newAssignment := model.CrewAssignment{
		ID:       newID,
		FlightID: flightID,
		PilotID:  pilotID,
		Role:     role,
		Status:   "active",
	}

	s.assignments = append(s.assignments, newAssignment)

	if err := s.notifier.AssignmentCreated(newAssignment); err != nil {
		return newAssignment, fmt.Errorf(
			"назначение создано, но уведомление не отправлено: %w",
			err,
		)
	}

	return newAssignment, nil

}

func (s *CrewServiceImpl) GetPilotFlights(pilotID int) ([]model.PilotFlight, error) {
	_, found := s.pilotService.GetByID(pilotID)

	if !found {
		return nil, ErrPilotNotFound
	}

	result := []model.PilotFlight{}

	for _, assignment := range s.assignments {
		if assignment.PilotID != pilotID ||
			assignment.Status != "active" {
			continue
		}

		f, found := s.flightService.GetByID(assignment.FlightID)

		if !found {
			return nil, ErrAssignmentFlightNotFound
		}

		pilotFlight := model.PilotFlight{
			Flight: f,
			Role:   assignment.Role,
		}

		result = append(result, pilotFlight)
	}

	return result, nil
}

func (s *CrewServiceImpl) HasActiveAssignments(flightID int) bool {
	for _, assignment := range s.assignments {
		if assignment.FlightID == flightID &&
			assignment.Status == "active" {
			return true
		}
	}

	return false
}

func (s *CrewServiceImpl) DeleteAssignment(id int) error {
	for i, assignment := range s.assignments {
		if assignment.ID != id {
			continue
		}

		s.assignments = append(
			s.assignments[:i],
			s.assignments[i+1:]...,
		)

		if err := s.notifier.AssignmentDeleted(assignment); err != nil {
			return fmt.Errorf(
				"назначение удалено, но уведомление не отправлено: %w",
				err,
			)
		}

		return nil
	}

	return ErrAssignmentNotFound
}

func (s *CrewServiceImpl) UpdateAssignmentRole(
	id int,
	role string,
) (model.CrewAssignment, error) {

	if role != "captain" && role != "first_officer" {
		return model.CrewAssignment{}, ErrInvalidCrewRole
	}

	for i, assignment := range s.assignments {
		if assignment.ID != id || assignment.Status != "active" {
			continue
		}

		if assignment.Role == role {
			return assignment, nil
		}

		flight, found := s.flightService.GetByID(assignment.FlightID)
		if !found {
			return model.CrewAssignment{}, ErrFlightNotFound
		}

		if flight.Status != "planned" {
			return model.CrewAssignment{}, ErrCrewConflict
		}

		pilot, found := s.pilotService.GetByID(assignment.PilotID)
		if !found {
			return model.CrewAssignment{}, ErrPilotNotFound
		}

		if role == "captain" && pilot.LicenseType != "ATPL" {
			return model.CrewAssignment{}, ErrPilotNotQualified
		}

		if role == "first_officer" &&
			pilot.LicenseType != "CPL" &&
			pilot.LicenseType != "ATPL" {
			return model.CrewAssignment{}, ErrPilotNotQualified
		}

		for _, other := range s.assignments {
			if other.ID != id &&
				other.FlightID == assignment.FlightID &&
				other.Status == "active" &&
				other.Role == role {
				return model.CrewAssignment{}, ErrCrewConflict
			}
		}

		s.assignments[i].Role = role
		updated := s.assignments[i]

		if err := s.notifier.AssignmentUpdated(updated); err != nil {
			return updated, fmt.Errorf(
				"назначение изменено, но уведомление не отправлено: %w",
				err,
			)
		}

		return updated, nil
	}

	return model.CrewAssignment{}, ErrAssignmentNotFound
}
