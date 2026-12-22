package service

import (
	"aviamess/internal/model"
	"database/sql"
	"errors"
	"fmt"
	"log"
)

type CrewServiceImpl struct {
	repo CrewRepository

	flightService FlightService
	pilotService  PilotService
	notifier      CrewNotifier
}

func NewCrewService(
	flightService FlightService,
	pilotService PilotService,
	notifier CrewNotifier,
	repo CrewRepository,
) *CrewServiceImpl {
	return &CrewServiceImpl{
		repo:          repo,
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

	selectedFlight, found, err := s.flightService.GetByID(flightID)
	if err != nil {
		return model.CrewAssignment{}, err
	}

	if !found {
		return model.CrewAssignment{}, newContextError(
			ErrFlightNotFound,
			"Авиарейс с идентификатором %d не найден.",
			flightID,
		)
	}

	selectedPilot, found, err := s.pilotService.GetByID(pilotID)
	if err != nil {
		return model.CrewAssignment{}, err
	}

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

	flightAssignments, err := s.repo.GetByFlight(flightID)
	if err != nil {
		return model.CrewAssignment{}, storageError(err)
	}
	for _, assignment := range flightAssignments {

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

			p, found, err := s.pilotService.GetByID(
				assignment.PilotID,
			)
			if err != nil {
				return model.CrewAssignment{}, err
			}
			if found {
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

	pilotAssignments, err := s.repo.GetByPilot(pilotID)
	if err != nil {
		return model.CrewAssignment{}, storageError(err)
	}
	for _, assignment := range pilotAssignments {

		if assignment.PilotID != pilotID ||
			assignment.Status != "active" {
			continue
		}

		otherFlight, found, err := s.flightService.GetByID(
			assignment.FlightID,
		)
		if err != nil {
			return model.CrewAssignment{}, err
		}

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
		FlightID: flightID,
		PilotID:  pilotID,
		Role:     role,
		Status:   "active",
	}

	newAssignment, err = s.repo.Create(newAssignment)
	if err != nil {
		if uniqueViolation(err) {
			return model.CrewAssignment{}, newContextError(ErrCrewConflict, "Конфликт назначения пилота %s на рейс %s: пилот или роль уже заняты.", describePilot(selectedPilot), describeFlight(selectedFlight))
		}
		return model.CrewAssignment{}, storageError(err)
	}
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

	_, found, err := s.pilotService.GetByID(pilotID)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, newContextError(
			ErrPilotNotFound,
			"Пилот с идентификатором %d не найден.",
			pilotID,
		)
	}

	result := []model.PilotFlight{}

	assignments, err := s.repo.GetByPilot(pilotID)
	if err != nil {
		return nil, storageError(err)
	}
	for _, assignment := range assignments {

		if assignment.PilotID != pilotID ||
			assignment.Status != "active" {
			continue
		}

		f, found, err := s.flightService.GetByID(
			assignment.FlightID,
		)
		if err != nil {
			return nil, err
		}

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

func (s *CrewServiceImpl) HasActiveAssignments(flightID int) (bool, error) {
	assignments, err := s.repo.GetByFlight(flightID)
	return len(assignments) > 0, storageError(err)
}

func (s *CrewServiceImpl) DeleteAssignment(id int) (err error) {
	defer func() {
		if err != nil {
			log.Printf("Удаление назначения %d отклонено: %v", id, err)
		}
	}()

	assignment, err := s.repo.Delete(id)
	if errors.Is(err, sql.ErrNoRows) {
		return newContextError(ErrAssignmentNotFound, "Назначение члена экипажа с идентификатором %d не найдено.", id)
	}
	if err != nil {
		return storageError(err)
	}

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

	assignment, found, err := s.repo.GetByID(id)
	if err != nil {
		return model.CrewAssignment{}, storageError(err)
	}
	if !found {
		return model.CrewAssignment{}, newContextError(ErrAssignmentNotFound, "Назначение члена экипажа с идентификатором %d не найдено.", id)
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

	flight, found, err := s.flightService.GetByID(
		assignment.FlightID,
	)
	if err != nil {
		return model.CrewAssignment{}, err
	}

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

	pilot, found, err := s.pilotService.GetByID(
		assignment.PilotID,
	)
	if err != nil {
		return model.CrewAssignment{}, err
	}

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

	assignments, err := s.repo.GetByFlight(assignment.FlightID)
	if err != nil {
		return model.CrewAssignment{}, storageError(err)
	}
	for _, other := range assignments {

		if other.ID != id &&
			other.FlightID == assignment.FlightID &&
			other.Status == "active" &&
			other.Role == role {

			occupyingPilot := fmt.Sprintf(
				"пилот с ID %d",
				other.PilotID,
			)

			p, found, err := s.pilotService.GetByID(
				other.PilotID,
			)
			if err != nil {
				return model.CrewAssignment{}, err
			}
			if found {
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

	updated, err := s.repo.UpdateRole(id, role)
	if err != nil {
		if uniqueViolation(err) {
			return model.CrewAssignment{}, newContextError(ErrCrewConflict, "Роль %s в экипаже рейса %s уже занята.", roleName(role), describeFlight(flight))
		}
		return model.CrewAssignment{}, storageError(err)
	}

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

func (s *CrewServiceImpl) IsCrewReady(flightID int) (bool, error) {
	flight, found, err := s.flightService.GetByID(flightID)
	if err != nil {
		return false, err
	}

	if !found || flight.Status != "planned" {
		return false, nil
	}

	captains := 0
	firstOfficers := 0

	assignments, err := s.repo.GetByFlight(flightID)
	if err != nil {
		return false, storageError(err)
	}
	for _, assignment := range assignments {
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

	return captains == 1 && firstOfficers == 1, nil
}

func (s *CrewServiceImpl) CancelFlight(
	flightID int,
) (model.Flight, error) {

	cancelledFlight, cancelledAssignments, err := s.flightService.Cancel(flightID)

	if err != nil {
		return model.Flight{}, err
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

func (s *CrewServiceImpl) HasActivePilotAssignments(pilotID int) (bool, error) {
	assignments, err := s.repo.GetByPilot(pilotID)
	return len(assignments) > 0, storageError(err)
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

	assignment, found, err := s.repo.GetByID(assignmentID)
	if err != nil {
		return model.CrewAssignment{}, storageError(err)
	}
	if !found {
		return model.CrewAssignment{}, newContextError(ErrAssignmentNotFound, "Назначение члена экипажа с идентификатором %d не найдено.", assignmentID)
	}

	if assignment.Status != "active" {
		return model.CrewAssignment{}, newContextError(
			ErrAssignmentNotFound,
			"Невозможно заменить пилота в назначении с ID %d: назначение неактивно.",
			assignmentID,
		)
	}

	flight, found, err := s.flightService.GetByID(
		assignment.FlightID,
	)
	if err != nil {
		return model.CrewAssignment{}, err
	}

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

	newPilot, found, err := s.pilotService.GetByID(newPilotID)
	if err != nil {
		return model.CrewAssignment{}, err
	}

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
	assignments, err := s.repo.GetByPilot(newPilotID)
	if err != nil {
		return model.CrewAssignment{}, storageError(err)
	}
	for _, other := range assignments {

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

		otherFlight, found, err := s.flightService.GetByID(
			other.FlightID,
		)
		if err != nil {
			return model.CrewAssignment{}, err
		}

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
	updatedAssignment, err := s.repo.ReplacePilot(assignmentID, newPilotID)
	if err != nil {
		if uniqueViolation(err) {
			return model.CrewAssignment{}, newContextError(ErrCrewConflict, "Пилот %s уже назначен на рейс %s. Прежнее назначение сохранено.", describePilot(newPilot), describeFlight(flight))
		}
		return model.CrewAssignment{}, storageError(err)
	}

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

func (s *CrewServiceImpl) GetFlightCrew(flightID int) ([]model.CrewAssignment, error) {
	_, found, err := s.flightService.GetByID(flightID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, newContextError(ErrFlightNotFound, "Авиарейс с идентификатором %d не найден.", flightID)
	}
	assignments, err := s.repo.GetByFlight(flightID)
	return assignments, storageError(err)
}
