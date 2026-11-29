package service

import (
	"aviamess/internal/model"
	"fmt"
	"log"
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

	if role != "captain" && role != "first_officer" {
		return model.CrewAssignment{}, ErrInvalidCrewRole
	}

	if selectedFlight.Status != "planned" {
		return model.CrewAssignment{},
			fmt.Errorf(
				"%w: назначение возможно только на запланированный рейс",
				ErrCrewConflict,
			)
	}

	departureTime := selectedFlight.DepartureTime

	if departureTime.IsZero() ||
		selectedFlight.ArrivalTime.IsZero() ||
		!selectedFlight.ArrivalTime.After(departureTime) {

		return model.CrewAssignment{}, ErrInvalidFlightSchedule
	}

	if err := validatePilotQualification(
		selectedPilot,
		selectedFlight,
		role,
	); err != nil {
		return model.CrewAssignment{}, err
	}

	if err := validatePilotAvailability(
		selectedPilot,
		selectedFlight,
	); err != nil {
		return model.CrewAssignment{}, err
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
		log.Printf(
			"[NOTIFICATION ERROR] Назначение %d создано, уведомление не отправлено: %v",
			newAssignment.ID,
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
			log.Printf(
				"[NOTIFICATION ERROR] Назначение %d удалено, уведомление не отправлено: %v",
				assignment.ID,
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

		if err := validatePilotQualification(
			pilot,
			flight,
			role,
		); err != nil {
			return model.CrewAssignment{}, err
		}

		if err := validatePilotAvailability(
			pilot,
			flight,
		); err != nil {
			return model.CrewAssignment{}, err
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
			log.Printf(
				"[NOTIFICATION ERROR] Назначение %d изменено, уведомление не отправлено: %v",
				updated.ID,
				err,
			)
		}

		return updated, nil
	}

	return model.CrewAssignment{}, ErrAssignmentNotFound
}

func (s *CrewServiceImpl) IsCrewReady(flightID int) bool {
	flight, found := s.flightService.GetByID(flightID)

	if !found || flight.Status != "planned" {
		return false
	}

	captains := 0
	firstOfficers := 0

	for _, assignment := range s.assignments {
		if assignment.FlightID != flightID ||
			assignment.Status != "active" {
			continue
		}

		switch assignment.Role {
		case "captain":
			captains++

		case "first_officer":
			firstOfficers++
		}
	}

	return captains == 1 && firstOfficers == 1
}

func (s *CrewServiceImpl) CancelFlight(
	flightID int,
) (model.Flight, error) {

	cancelledFlight, err := s.flightService.Cancel(flightID)

	if err != nil {
		return model.Flight{}, err
	}

	cancelledAssignments := []model.CrewAssignment{}

	for i, assignment := range s.assignments {
		if assignment.FlightID != flightID ||
			assignment.Status != "active" {
			continue
		}

		s.assignments[i].Status = "cancelled"

		cancelledAssignments = append(
			cancelledAssignments,
			s.assignments[i],
		)
	}

	for _, assignment := range cancelledAssignments {
		if err := s.notifier.AssignmentUpdated(assignment); err != nil {
			log.Printf(
				"[NOTIFICATION ERROR] Назначение %d отменено, уведомление не отправлено: %v",
				assignment.ID,
				err,
			)
		}
	}

	return cancelledFlight, nil
}

func (s *CrewServiceImpl) HasActivePilotAssignments(
	pilotID int,
) bool {

	for _, assignment := range s.assignments {
		if assignment.PilotID == pilotID &&
			assignment.Status == "active" {
			return true
		}
	}

	return false
}

func (s *CrewServiceImpl) ReplacePilot(
	assignmentID int,
	newPilotID int,
) (model.CrewAssignment, error) {

	for i, assignment := range s.assignments {
		if assignment.ID != assignmentID ||
			assignment.Status != "active" {
			continue
		}

		flight, found := s.flightService.GetByID(
			assignment.FlightID,
		)

		if !found {
			return model.CrewAssignment{}, ErrFlightNotFound
		}

		if flight.Status != "planned" {
			return model.CrewAssignment{}, ErrCrewConflict
		}

		newPilot, found := s.pilotService.GetByID(newPilotID)

		if !found {
			return model.CrewAssignment{}, ErrPilotNotFound
		}

		// Если выбран тот же пилот, изменение не требуется.
		if assignment.PilotID == newPilotID {
			return assignment, nil
		}

		// Проверяем корректность расписания.
		if flight.DepartureTime.IsZero() ||
			flight.ArrivalTime.IsZero() ||
			!flight.ArrivalTime.After(flight.DepartureTime) {

			return model.CrewAssignment{},
				ErrInvalidFlightSchedule
		}

		// Проверяем квалификацию нового пилота.
		if err := validatePilotQualification(
			newPilot,
			flight,
			assignment.Role,
		); err != nil {
			return model.CrewAssignment{}, err
		}

		// Проверяем периоды недоступности.
		if err := validatePilotAvailability(
			newPilot,
			flight,
		); err != nil {
			return model.CrewAssignment{}, err
		}

		// Проверяем существующие назначения нового пилота.
		for _, other := range s.assignments {
			if other.Status != "active" ||
				other.PilotID != newPilotID {
				continue
			}

			if other.FlightID == assignment.FlightID {
				return model.CrewAssignment{},
					fmt.Errorf(
						"%w: пилот уже назначен на данный рейс",
						ErrCrewConflict,
					)
			}

			otherFlight, found := s.flightService.GetByID(
				other.FlightID,
			)

			if !found {
				return model.CrewAssignment{},
					ErrAssignmentFlightNotFound
			}

			if otherFlight.Status != "planned" {
				continue
			}

			if otherFlight.DepartureTime.IsZero() ||
				otherFlight.ArrivalTime.IsZero() ||
				!otherFlight.ArrivalTime.After(
					otherFlight.DepartureTime,
				) {

				return model.CrewAssignment{},
					ErrInvalidFlightSchedule
			}

			if flight.DepartureTime.Before(
				otherFlight.ArrivalTime,
			) && otherFlight.DepartureTime.Before(
				flight.ArrivalTime,
			) {

				return model.CrewAssignment{},
					fmt.Errorf(
						"%w: новый пилот назначен на пересекающийся рейс",
						ErrCrewConflict,
					)
			}
		}

		// Все проверки пройдены.
		// Сохраняем сведения о прежнем назначении.
		oldAssignment := assignment

		// Заменяем пилота, сохраняя ID, рейс и роль.
		s.assignments[i].PilotID = newPilotID

		updatedAssignment := s.assignments[i]

		// Уведомляем исключённого пилота.
		if err := s.notifier.AssignmentDeleted(
			oldAssignment,
		); err != nil {
			log.Printf(
				"[NOTIFICATION ERROR] Ошибка уведомления исключённого пилота: %v",
				err,
			)
		}

		// Уведомляем нового пилота.
		if err := s.notifier.AssignmentCreated(
			updatedAssignment,
		); err != nil {
			log.Printf(
				"[NOTIFICATION ERROR] Ошибка уведомления нового пилота: %v",
				err,
			)
		}

		return updatedAssignment, nil
	}

	return model.CrewAssignment{}, ErrAssignmentNotFound
}

func (s *CrewServiceImpl) GetFlightCrew(
	flightID int,
) ([]model.CrewAssignment, error) {

	if _, found := s.flightService.GetByID(flightID); !found {
		return nil, ErrFlightNotFound
	}

	result := []model.CrewAssignment{}

	for _, assignment := range s.assignments {
		if assignment.FlightID == flightID &&
			assignment.Status == "active" {

			result = append(result, assignment)
		}
	}

	return result, nil
}
