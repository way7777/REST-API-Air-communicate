package service

import (
	"aviamess/internal/model"
	"database/sql"
	"errors"
	"log"
	"strings"
)

type FlightServiceImpl struct {
	repo FlightRepository
}

func NewFlightService(repo FlightRepository) *FlightServiceImpl {
	return &FlightServiceImpl{repo: repo}
}

func (s *FlightServiceImpl) GetAll(status string) ([]model.Flight, error) {
	flights, err := s.repo.GetAll(status)
	return flights, storageError(err)
}

func (s *FlightServiceImpl) GetByID(id int) (model.Flight, bool, error) {
	f, found, err := s.repo.GetByID(id)
	return f, found, storageError(err)
}

func (s *FlightServiceImpl) Create(
	newFlight model.Flight,
) (created model.Flight, err error) {
	defer func() {
		if err != nil {
			log.Printf("Создание рейса %q отклонено: %v", newFlight.FlightNumber, err)
		}
	}()

	newFlight, err = validatedFlight(newFlight)
	if err != nil {
		return model.Flight{}, err
	}
	f, found, err := s.repo.FindDuplicate(newFlight.FlightNumber, newFlight.DepartureTime)
	if err != nil {
		return model.Flight{}, storageError(err)
	}
	if found {
		return model.Flight{}, newContextError(ErrFlightAlreadyExists,
			"Невозможно создать рейс: рейс %s уже существует. Номер рейса и время вылета должны быть уникальными в совокупности.", describeFlight(f))
	}
	newFlight.Status = "planned"
	created, err = s.repo.Create(newFlight)
	if err != nil {
		if uniqueViolation(err) {
			f, found, lookupErr := s.repo.FindDuplicate(newFlight.FlightNumber, newFlight.DepartureTime)
			if lookupErr != nil {
				return model.Flight{}, storageError(lookupErr)
			}
			if found {
				return model.Flight{}, newContextError(ErrFlightAlreadyExists,
					"Невозможно создать рейс: рейс %s уже существует. Номер рейса и время вылета должны быть уникальными в совокупности.", describeFlight(f))
			}
			return model.Flight{}, newContextError(ErrFlightAlreadyExists, "Рейс %s с временем вылета %s уже существует.", newFlight.FlightNumber, formatDateTime(newFlight.DepartureTime))
		}
		return model.Flight{}, storageError(err)
	}
	log.Printf("Рейс создан: id=%d, номер=%s", created.ID, created.FlightNumber)

	return created, nil
}

func (s *FlightServiceImpl) Delete(
	id int,
	hasActiveAssignments func(int) (bool, error),
) (err error) {
	defer func() {
		if err != nil {
			log.Printf("Удаление рейса %d отклонено: %v", id, err)
		}
	}()

	f, found, err := s.GetByID(id)
	if err != nil {
		return err
	}
	if !found {
		return newContextError(ErrFlightNotFound, "Авиарейс с идентификатором %d не найден.", id)
	}
	active, err := hasActiveAssignments(id)
	if err != nil {
		return err
	}
	if active {
		return newContextError(ErrFlightHasActiveAssignments,
			"Невозможно удалить рейс %s: на него имеются активные назначения членов экипажа. Сначала прекратите активные назначения.", describeFlight(f))
	}
	if err := s.repo.Delete(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return newContextError(ErrFlightNotFound, "Авиарейс с идентификатором %d не найден.", id)
		}
		return storageError(err)
	}
	log.Printf("Рейс удалён: id=%d", id)
	return nil
}

func (s *FlightServiceImpl) Cancel(
	id int,
) (cancelled model.Flight, assignments []model.CrewAssignment, err error) {
	defer func() {
		if err != nil {
			log.Printf("Отмена рейса %d отклонена: %v", id, err)
		}
	}()

	f, found, err := s.GetByID(id)
	if err != nil {
		return model.Flight{}, nil, err
	}
	if !found {
		return model.Flight{}, nil, newContextError(ErrFlightNotFound, "Авиарейс с идентификатором %d не найден.", id)
	}

	if f.Status != "planned" {

		switch f.Status {

		case "cancelled":
			return model.Flight{}, nil, newContextError(
				ErrFlightCannotBeCancelled,
				"Рейс %s уже отменён. Повторная отмена невозможна.",
				describeFlight(f),
			)

		case "completed":
			return model.Flight{}, nil, newContextError(
				ErrFlightCannotBeCancelled,
				"Рейс %s уже завершён. Отмена завершённого рейса невозможна.",
				describeFlight(f),
			)

		default:
			return model.Flight{}, nil, newContextError(
				ErrFlightCannotBeCancelled,
				"Невозможно отменить рейс %s: текущий статус — %s. Отменить можно только запланированный рейс.",
				describeFlight(f),
				flightStatusName(f.Status),
			)
		}
	}

	cancelled, assignments, err = s.repo.Cancel(id)
	if err != nil {
		return model.Flight{}, nil, storageError(err)
	}
	log.Printf("Рейс отменён: id=%d", id)
	return cancelled, assignments, nil
}

func validatedFlight(newFlight model.Flight) (model.Flight, error) {
	newFlight.FlightNumber = strings.ToUpper(strings.TrimSpace(newFlight.FlightNumber))
	newFlight.DepartureAirport = strings.ToUpper(strings.TrimSpace(newFlight.DepartureAirport))
	newFlight.ArrivalAirport = strings.ToUpper(strings.TrimSpace(newFlight.ArrivalAirport))
	newFlight.AircraftType = strings.TrimSpace(newFlight.AircraftType)

	for _, field := range []string{newFlight.FlightNumber, newFlight.DepartureAirport, newFlight.ArrivalAirport, newFlight.AircraftType} {
		if strings.ContainsAny(field, "\x00\r\n") {
			return model.Flight{}, newContextError(ErrInvalidFlight, "Недопустимый символ в данных рейса.")
		}
	}
	var missingFields []string

	if newFlight.FlightNumber == "" {
		missingFields = append(
			missingFields, "номер рейса (flightNumber)",
		)
	}

	if newFlight.DepartureAirport == "" {
		missingFields = append(
			missingFields, "аэропорт вылета (departureAirport)",
		)
	}

	if newFlight.ArrivalAirport == "" {
		missingFields = append(
			missingFields, "аэропорт прибытия (arrivalAirport)",
		)
	}

	if newFlight.AircraftType == "" {
		missingFields = append(
			missingFields, "тип самолёта (aircraftType)",
		)
	}

	if newFlight.DepartureTime.IsZero() {
		missingFields = append(
			missingFields, "время вылета (departureTime)",
		)
	}

	if newFlight.ArrivalTime.IsZero() {
		missingFields = append(
			missingFields, "время прибытия (arrivalTime)",
		)
	}

	if len(missingFields) > 0 {
		return model.Flight{}, newContextError(ErrInvalidFlight,
			"Невозможно сохранить рейс: не все обязательные поля заполнены. Укажите: %s.",
			strings.Join(missingFields, ", "),
		)
	}

	if newFlight.DepartureAirport == newFlight.ArrivalAirport {
		return model.Flight{}, newContextError(ErrInvalidFlight,
			"Невозможно сохранить рейс %s: аэропорт вылета %s совпадает с аэропортом прибытия %s. Аэропорты вылета и прибытия должны различаться.",
			newFlight.FlightNumber,
			newFlight.DepartureAirport,
			newFlight.ArrivalAirport,
		)
	}

	if !newFlight.ArrivalTime.After(newFlight.DepartureTime) {
		return model.Flight{}, newContextError(ErrInvalidFlight,
			"Невозможно сохранить рейс %s из %s в %s: время прибытия должно быть позже времени вылета. Вылет: %s. Прибытие: %s.",
			newFlight.FlightNumber,
			newFlight.DepartureAirport,
			newFlight.ArrivalAirport,
			formatDateTime(newFlight.DepartureTime),
			formatDateTime(newFlight.ArrivalTime),
		)
	}

	return newFlight, nil
}
