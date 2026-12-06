package service

import (
	"aviamess/internal/model"
	"fmt"
	"log"
)

type CrewServiceImpl struct {
	assignments []model.CrewAssignment
	nextID      int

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
		nextID:        1,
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
) (created model.CrewAssignment, err error) {
	defer func() {
		if err != nil {
			log.Printf("Назначение пилота %d на рейс %d отклонено: %v", pilotID, flightID, err)
		}
	}()

	selectedFlight, found := s.flightService.GetByID(flightID)

	if !found {
		return model.CrewAssignment{}, newContextError(
			ErrFlightNotFound,
			"Авиарейс с идентификатором %d не найден.",
			flightID,
		)
	}

	selectedPilot, found := s.pilotService.GetByID(pilotID)

	if !found {
		return model.CrewAssignment{}, newContextError(
			ErrPilotNotFound,
			"Пилот с идентификатором %d не найден.",
			pilotID,
		)
	}

	if role != "captain" && role != "first_officer" {
		return model.CrewAssignment{}, newContextError(
			ErrInvalidCrewRole,
			"Указана недопустимая роль %q. Допустимые значения: captain (командир воздушного судна) и first_officer (второй пилот).",
			role,
		)
	}

	if selectedFlight.Status != "planned" {
		return model.CrewAssignment{}, newContextError(
			ErrCrewConflict,
			"Невозможно назначить пилота %s на рейс %s. Текущий статус рейса: %s. Назначение возможно только на запланированный рейс.",
			describePilot(selectedPilot),
			describeFlight(selectedFlight),
			flightStatusName(selectedFlight.Status),
		)
	}

	departureTime := selectedFlight.DepartureTime

	if departureTime.IsZero() ||
		selectedFlight.ArrivalTime.IsZero() ||
		!selectedFlight.ArrivalTime.After(departureTime) {

		return model.CrewAssignment{}, newContextError(
			ErrInvalidFlightSchedule,
			"Невозможно сформировать экипаж рейса %s: расписание некорректно. Время вылета и прибытия должно быть указано, а время прибытия должно быть позже времени вылета.",
			describeFlight(selectedFlight),
		)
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

		if assignment.FlightID != flightID ||
			assignment.Status != "active" {
			continue
		}

		if assignment.PilotID == pilotID {
			return model.CrewAssignment{}, newContextError(
				ErrCrewConflict,
				"Пилот %s уже назначен на рейс %s на роль «%s» (ID назначения: %d). Повторное назначение невозможно.",
				describePilot(selectedPilot),
				describeFlight(selectedFlight),
				roleName(assignment.Role),
				assignment.ID,
			)
		}

		if assignment.Role == role {

			occupyingPilot := fmt.Sprintf(
				"пилот с ID %d",
				assignment.PilotID,
			)

			if p, found := s.pilotService.GetByID(
				assignment.PilotID,
			); found {
				occupyingPilot = describePilot(p)
			}

			return model.CrewAssignment{}, newContextError(
				ErrCrewConflict,
				"Невозможно назначить пилота %s на рейс %s: роль «%s» уже занята. Назначенный пилот: %s (ID назначения: %d).",
				describePilot(selectedPilot),
				describeFlight(selectedFlight),
				roleName(role),
				occupyingPilot,
				assignment.ID,
			)
		}
	}

	arrivalTime := selectedFlight.ArrivalTime

	for _, assignment := range s.assignments {

		if assignment.PilotID != pilotID ||
			assignment.Status != "active" {
			continue
		}

		otherFlight, found := s.flightService.GetByID(
			assignment.FlightID,
		)

		if !found {
			return model.CrewAssignment{}, newContextError(
				ErrAssignmentFlightNotFound,
				"Для назначения с ID %d не найден авиарейс с ID %d.",
				assignment.ID,
				assignment.FlightID,
			)
		}

		if otherFlight.Status != "planned" {
			continue
		}

		otherDeparture := otherFlight.DepartureTime
		otherArrival := otherFlight.ArrivalTime

		if otherDeparture.IsZero() ||
			otherArrival.IsZero() ||
			!otherArrival.After(otherDeparture) {

			return model.CrewAssignment{}, newContextError(
				ErrInvalidFlightSchedule,
				"Невозможно проверить доступность пилота %s: расписание ранее назначенного рейса %s некорректно.",
				describePilot(selectedPilot),
				describeFlight(otherFlight),
			)
		}

		if departureTime.Before(otherArrival) &&
			otherDeparture.Before(arrivalTime) {

			return model.CrewAssignment{}, newContextError(
				ErrCrewConflict,
				"Пилот %s уже назначен на рейс %s. Расписание этого рейса пересекается с расписанием нового рейса %s. Назначение невозможно.",
				describePilot(selectedPilot),
				describeFlight(otherFlight),
				describeFlight(selectedFlight),
			)
		}
	}

	newAssignment := model.CrewAssignment{
		ID:       s.nextID,
		FlightID: flightID,
		PilotID:  pilotID,
		Role:     role,
		Status:   "active",
	}

	s.nextID++
	s.assignments = append(s.assignments, newAssignment)
	log.Printf("Назначение создано: id=%d, рейс=%d, пилот=%d, роль=%s",
		newAssignment.ID, flightID, pilotID, role)

	if err := s.notifier.AssignmentCreated(newAssignment); err != nil {
		log.Printf(
			"[NOTIFICATION ERROR] Назначение %d создано, уведомление не отправлено: %v",
			newAssignment.ID,
			err,
		)
	}

	return newAssignment, nil
}

func (s *CrewServiceImpl) GetPilotFlights(
	pilotID int,
) ([]model.PilotFlight, error) {

	_, found := s.pilotService.GetByID(pilotID)

	if !found {
		return nil, newContextError(
			ErrPilotNotFound,
			"Пилот с идентификатором %d не найден.",
			pilotID,
		)
	}

	result := []model.PilotFlight{}

	for _, assignment := range s.assignments {

		if assignment.PilotID != pilotID ||
			assignment.Status != "active" {
			continue
		}

		f, found := s.flightService.GetByID(
			assignment.FlightID,
		)

		if !found {
			return nil, newContextError(
				ErrAssignmentFlightNotFound,
				"Для назначения с ID %d не найден авиарейс с ID %d.",
				assignment.ID,
				assignment.FlightID,
			)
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

func (s *CrewServiceImpl) DeleteAssignment(id int) (err error) {
	defer func() {
		if err != nil {
			log.Printf("Удаление назначения %d отклонено: %v", id, err)
		}
	}()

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

		log.Printf("Назначение удалено: id=%d", id)
		return nil
	}

	return newContextError(
		ErrAssignmentNotFound,
		"Назначение члена экипажа с идентификатором %d не найдено.",
		id,
	)
}

func (s *CrewServiceImpl) UpdateAssignmentRole(
	id int,
	role string,
) (result model.CrewAssignment, err error) {
	defer func() {
		if err != nil {
			log.Printf("Изменение роли назначения %d отклонено: %v", id, err)
		}
	}()

	if role != "captain" && role != "first_officer" {
		return model.CrewAssignment{}, newContextError(
			ErrInvalidCrewRole,
			"Указана недопустимая роль %q. Допустимые значения: captain (командир воздушного судна) и first_officer (второй пилот).",
			role,
		)
	}

	for i, assignment := range s.assignments {

		if assignment.ID != id {
			continue
		}

		if assignment.Status != "active" {
			return model.CrewAssignment{}, newContextError(
				ErrAssignmentNotFound,
				"Невозможно изменить назначение с ID %d: назначение неактивно. Изменению подлежат только активные назначения.",
				id,
			)
		}

		if assignment.Role == role {
			return assignment, nil
		}

		flight, found := s.flightService.GetByID(
			assignment.FlightID,
		)

		if !found {
			return model.CrewAssignment{}, newContextError(
				ErrFlightNotFound,
				"Авиарейс с идентификатором %d не найден.",
				assignment.FlightID,
			)
		}

		if flight.Status != "planned" {
			return model.CrewAssignment{}, newContextError(
				ErrCrewConflict,
				"Невозможно изменить роль в экипаже рейса %s. Текущий статус рейса: %s. Изменение возможно только для запланированных рейсов.",
				describeFlight(flight),
				flightStatusName(flight.Status),
			)
		}

		pilot, found := s.pilotService.GetByID(
			assignment.PilotID,
		)

		if !found {
			return model.CrewAssignment{}, newContextError(
				ErrPilotNotFound,
				"Пилот с идентификатором %d не найден.",
				assignment.PilotID,
			)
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

				occupyingPilot := fmt.Sprintf(
					"пилот с ID %d",
					other.PilotID,
				)

				if p, found := s.pilotService.GetByID(
					other.PilotID,
				); found {
					occupyingPilot = describePilot(p)
				}

				return model.CrewAssignment{}, newContextError(
					ErrCrewConflict,
					"Невозможно изменить роль пилота %s с «%s» на «%s» в экипаже рейса %s. Новая роль уже занята. Назначенный пилот: %s.",
					describePilot(pilot),
					roleName(assignment.Role),
					roleName(role),
					describeFlight(flight),
					occupyingPilot,
				)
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

		log.Printf("Роль назначения изменена: id=%d, роль=%s", id, role)
		return updated, nil
	}

	return model.CrewAssignment{}, newContextError(
		ErrAssignmentNotFound,
		"Назначение члена экипажа с идентификатором %d не найдено.",
		id,
	)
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
) (result model.CrewAssignment, err error) {
	defer func() {
		if err != nil {
			log.Printf("Замена пилота в назначении %d отклонена: %v", assignmentID, err)
		}
	}()

	for i, assignment := range s.assignments {

		if assignment.ID != assignmentID {
			continue
		}

		if assignment.Status != "active" {
			return model.CrewAssignment{}, newContextError(
				ErrAssignmentNotFound,
				"Невозможно заменить пилота в назначении с ID %d: назначение неактивно.",
				assignmentID,
			)
		}

		flight, found := s.flightService.GetByID(
			assignment.FlightID,
		)

		if !found {
			return model.CrewAssignment{}, newContextError(
				ErrFlightNotFound,
				"Авиарейс с идентификатором %d не найден.",
				assignment.FlightID,
			)
		}

		if flight.Status != "planned" {
			return model.CrewAssignment{}, newContextError(
				ErrCrewConflict,
				"Невозможно заменить пилота в экипаже рейса %s. Текущий статус рейса: %s. Замена возможна только для запланированного рейса.",
				describeFlight(flight),
				flightStatusName(flight.Status),
			)
		}

		newPilot, found := s.pilotService.GetByID(newPilotID)

		if !found {
			return model.CrewAssignment{}, newContextError(
				ErrPilotNotFound,
				"Невозможно заменить пилота в назначении с ID %d: новый пилот с идентификатором %d не найден.",
				assignmentID,
				newPilotID,
			)
		}

		// Если выбран тот же пилот, изменение не требуется.
		if assignment.PilotID == newPilotID {
			return assignment, nil
		}

		// Проверяем корректность расписания.
		if flight.DepartureTime.IsZero() ||
			flight.ArrivalTime.IsZero() ||
			!flight.ArrivalTime.After(flight.DepartureTime) {

			return model.CrewAssignment{}, newContextError(
				ErrInvalidFlightSchedule,
				"Невозможно заменить пилота: расписание рейса %s некорректно.",
				describeFlight(flight),
			)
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
				return model.CrewAssignment{}, newContextError(
					ErrCrewConflict,
					"Невозможно заменить пилота в назначении с ID %d: пилот %s уже входит в экипаж рейса %s на роль «%s». Прежнее назначение сохранено.",
					assignmentID,
					describePilot(newPilot),
					describeFlight(flight),
					roleName(other.Role),
				)
			}

			otherFlight, found := s.flightService.GetByID(
				other.FlightID,
			)

			if !found {
				return model.CrewAssignment{}, newContextError(
					ErrAssignmentFlightNotFound,
					"Для назначения с ID %d не найден авиарейс с ID %d.",
					other.ID,
					other.FlightID,
				)
			}

			if otherFlight.Status != "planned" {
				continue
			}

			if otherFlight.DepartureTime.IsZero() ||
				otherFlight.ArrivalTime.IsZero() ||
				!otherFlight.ArrivalTime.After(
					otherFlight.DepartureTime,
				) {

				return model.CrewAssignment{}, newContextError(
					ErrInvalidFlightSchedule,
					"Невозможно проверить доступность нового пилота %s: расписание ранее назначенного рейса %s некорректно.",
					describePilot(newPilot),
					describeFlight(otherFlight),
				)
			}

			if flight.DepartureTime.Before(
				otherFlight.ArrivalTime,
			) && otherFlight.DepartureTime.Before(
				flight.ArrivalTime,
			) {

				return model.CrewAssignment{}, newContextError(
					ErrCrewConflict,
					"Невозможно заменить пилота: пилот %s уже назначен на рейс %s, расписание которого пересекается с расписанием рейса %s. Прежнее назначение сохранено.",
					describePilot(newPilot),
					describeFlight(otherFlight),
					describeFlight(flight),
				)
			}
		}

		// Все проверки пройдены.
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

		log.Printf("Пилот заменён: назначение=%d, новый пилот=%d", assignmentID, newPilotID)
		return updatedAssignment, nil
	}

	return model.CrewAssignment{}, newContextError(
		ErrAssignmentNotFound,
		"Назначение члена экипажа с идентификатором %d не найдено.",
		assignmentID,
	)
}

func (s *CrewServiceImpl) GetFlightCrew(
	flightID int,
) ([]model.CrewAssignment, error) {

	if _, found := s.flightService.GetByID(flightID); !found {

		return nil, newContextError(
			ErrFlightNotFound,
			"Авиарейс с идентификатором %d не найден.",
			flightID,
		)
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
