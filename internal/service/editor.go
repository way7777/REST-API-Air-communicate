package service

import (
	"aviamess/internal/model"
	"errors"
	"log"
	"net/mail"
	"strings"
	"time"
)

var ErrInvalidInput = errors.New("некорректные данные")
var ErrForbidden = errors.New("доступ запрещён")

type FlightWriter interface {
	FlightRepository
	Update(model.Flight) (model.Flight, error)
	Complete(int) (model.Flight, []model.CrewAssignment, error)
}
type PilotWriter interface {
	PilotRepository
	Save(model.Pilot, bool, bool) (model.Pilot, error)
}

// Editor проверяет действующие назначения внутри той же транзакции, что и запись.
type Editor struct {
	Flights  FlightWriter
	Pilots   PilotWriter
	Crew     CrewRepository
	Notifier CrewNotifier
}

func (e Editor) SavePilot(p model.Pilot, ratings, periods bool) (model.Pilot, error) {
	p.FullName = strings.TrimSpace(p.FullName)
	p.Email = strings.TrimSpace(p.Email)
	p.LicenseType = strings.ToUpper(strings.TrimSpace(p.LicenseType))
	addr, err := mail.ParseAddress(p.Email)
	if p.FullName == "" || strings.ContainsAny(p.FullName, "\x00\r\n") || err != nil || addr.Address != p.Email || strings.ContainsAny(p.Email, "\r\n") {
		return model.Pilot{}, newContextError(ErrInvalidInput, "Укажите ФИО и корректный адрес электронной почты.")
	}
	if (p.LicenseType != "ATPL" && p.LicenseType != "CPL") || p.LicenseValidUntil.IsZero() || p.MedicalValidUntil.IsZero() {
		return model.Pilot{}, newContextError(ErrInvalidInput, "Укажите свидетельство ATPL или CPL, срок его действия и срок медицинского заключения.")
	}
	if p.EnglishLevel < 0 || p.EnglishLevel > 6 || (p.EnglishLevel > 0 && p.EnglishValidUntil.IsZero()) {
		return model.Pilot{}, newContextError(ErrInvalidInput, "Уровень английского от 0 до 6. Для положительного уровня укажите срок подтверждения.")
	}
	if ratings {
		for i, q := range p.QualificationRatings {
			p.QualificationRatings[i].AircraftType = strings.TrimSpace(q.AircraftType)
			if p.QualificationRatings[i].AircraftType == "" || strings.ContainsAny(q.AircraftType, "\x00\r\n") || q.ValidFrom.IsZero() || q.ValidUntil.Before(q.ValidFrom) {
				return model.Pilot{}, newContextError(ErrInvalidInput, "Для допуска №%d необходимы тип ВС и корректные даты начала и окончания.", i+1)
			}
		}
	}
	for _, v := range p.UnavailabilityPeriods {
		if v.Start.IsZero() || !v.End.After(v.Start) || strings.TrimSpace(v.Reason) == "" || strings.ContainsRune(v.Reason, 0) {
			return model.Pilot{}, newContextError(ErrInvalidInput, "Проверьте границы периода недоступности и укажите причину.")
		}
	}
	if p.ID > 0 {
		list, err := e.Crew.GetByPilot(p.ID)
		if err != nil {
			return model.Pilot{}, storageError(err)
		}
		for _, a := range list {
			f, found, err := e.Flights.GetByID(a.FlightID)
			if err != nil {
				return model.Pilot{}, storageError(err)
			}
			if !found {
				return model.Pilot{}, ErrAssignmentFlightNotFound
			}
			if err = checkCandidate(p, f, a.Role); err != nil {
				return model.Pilot{}, err
			}
		}
	}
	saved, err := e.Pilots.Save(p, ratings, periods)
	return saved, storageError(err)
}

func checkCandidate(p model.Pilot, f model.Flight, role string) error {
	if err := validatePilotQualification(p, f, role); err != nil {
		return err
	}
	return validatePilotAvailability(p, f)
}

func (e Editor) recheck(f model.Flight, a model.CrewAssignment) error {
	p, found, err := e.Pilots.GetByID(a.PilotID)
	if err != nil {
		return storageError(err)
	}
	if !found {
		return ErrPilotNotFound
	}
	if err := checkCandidate(p, f, a.Role); err != nil {
		return err
	}
	list, err := e.Crew.GetByPilot(a.PilotID)
	if err != nil {
		return storageError(err)
	}
	for _, other := range list {
		if other.FlightID == f.ID {
			continue
		}
		flight, found, err := e.Flights.GetByID(other.FlightID)
		if err != nil {
			return storageError(err)
		}
		if !found {
			return ErrAssignmentFlightNotFound
		}
		if f.DepartureTime.Before(flight.ArrivalTime) && flight.DepartureTime.Before(f.ArrivalTime) {
			return newContextError(ErrCrewConflict, "Для пилота %s новое расписание пересекается с рейсом %s.", p.FullName, flight.FlightNumber)
		}
	}
	return nil
}

func (e Editor) UpdateFlight(old, f model.Flight) (model.Flight, error) {
	if old.Status != "planned" {
		return model.Flight{}, newContextError(ErrCrewConflict, "Изменять можно только запланированный рейс.")
	}
	f, err := validatedFlight(f)
	if err != nil {
		return model.Flight{}, err
	}
	f.ID = old.ID
	dup, found, err := e.Flights.FindDuplicate(f.FlightNumber, f.DepartureTime)
	if err != nil {
		return model.Flight{}, storageError(err)
	}
	if found && dup.ID != f.ID {
		return model.Flight{}, ErrFlightAlreadyExists
	}
	list, err := e.Crew.GetByFlight(f.ID)
	if err != nil {
		return model.Flight{}, storageError(err)
	}
	for _, a := range list {
		if err := e.recheck(f, a); err != nil {
			return model.Flight{}, err
		}
	}
	saved, err := e.Flights.Update(f)
	if uniqueViolation(err) {
		return model.Flight{}, ErrFlightAlreadyExists
	}
	if err != nil {
		return model.Flight{}, storageError(err)
	}
	if !sameSchedule(old, saved) {
		e.notify(list)
	}
	return saved, nil
}

func sameSchedule(a, b model.Flight) bool {
	return a.FlightNumber == b.FlightNumber && a.DepartureAirport == b.DepartureAirport && a.ArrivalAirport == b.ArrivalAirport &&
		a.AircraftType == b.AircraftType && a.IsInternational == b.IsInternational &&
		a.DepartureTime.Format(time.RFC3339Nano) == b.DepartureTime.Format(time.RFC3339Nano) &&
		a.ArrivalTime.Format(time.RFC3339Nano) == b.ArrivalTime.Format(time.RFC3339Nano)
}

func (e Editor) Complete(f model.Flight) (model.Flight, error) {
	if f.Status != "planned" {
		return model.Flight{}, newContextError(ErrCrewConflict, "Завершить можно только запланированный рейс.")
	}
	saved, list, err := e.Flights.Complete(f.ID)
	if err != nil {
		return model.Flight{}, storageError(err)
	}
	e.notify(list)
	return saved, nil
}
func (e Editor) notify(crew []model.CrewAssignment) {
	for _, a := range crew {
		if err := e.Notifier.AssignmentUpdated(a); err != nil {
			log.Printf("Уведомление %d: %v", a.ID, err)
		}
	}
}
