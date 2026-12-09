package service

import (
	"aviamess/internal/model"
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidFlight       = errors.New("некорректные данные рейса")
	ErrStorage             = errors.New("ошибка хранилища")
	ErrFlightAlreadyExists = errors.New("такой рейс уже существует")
	ErrFlightNotFound      = errors.New("рейс не найден")
	ErrPilotNotFound       = errors.New("пилот не найден")
	ErrInvalidCrewRole     = errors.New("некорректная роль пилота")

	ErrCrewConflict      = errors.New("конфликт назначения экипажа")
	ErrPilotNotQualified = errors.New("пилот не соответствует требованиям")

	ErrInvalidFlightSchedule      = errors.New("некорректное расписание рейса")
	ErrAssignmentFlightNotFound   = errors.New("рейс существующего назначения не найден")
	ErrFlightHasActiveAssignments = errors.New("невозможно удалить рейс с активными назначениями экипажа")
	ErrAssignmentNotFound         = errors.New("назначение экипажа не найдено")

	ErrFlightCannotBeCancelled   = errors.New("рейс не может быть отменён")
	ErrPilotHasActiveAssignments = errors.New("невозможно удалить пилота с активными назначениями")
)

// contextualError сохраняет тип исходной ошибки
// и предоставляет понятное сообщение для пользователя.
type contextualError struct {
	cause   error
	message string
}

func (e *contextualError) Error() string {
	return e.message
}

func (e *contextualError) Unwrap() error {
	return e.cause
}

// newContextError создаёт ошибку с динамическими данными.
func newContextError(
	cause error,
	format string,
	args ...any,
) error {
	return &contextualError{
		cause:   cause,
		message: fmt.Sprintf(format, args...),
	}
}

// formatDateTime преобразует время в читаемый формат.
func formatDateTime(value time.Time) string {
	if value.IsZero() {
		return "не указано"
	}

	return value.Format("02.01.2006 15:04 (UTC-07:00)")
}

// formatDate преобразует дату документа.
func formatDate(value time.Time) string {
	if value.IsZero() {
		return "не указана"
	}

	return value.Format("02.01.2006")
}

// describeFlight формирует полное описание рейса.
func describeFlight(f model.Flight) string {
	return fmt.Sprintf(
		"%s (ID: %d), %s — %s, вылет: %s, прибытие: %s",
		f.FlightNumber,
		f.ID,
		f.DepartureAirport,
		f.ArrivalAirport,
		formatDateTime(f.DepartureTime),
		formatDateTime(f.ArrivalTime),
	)
}

// describePilot формирует описание пилота.
func describePilot(p model.Pilot) string {
	return fmt.Sprintf(
		"%s (ID: %d)",
		p.FullName,
		p.ID,
	)
}

// roleName возвращает русское название роли.
func roleName(role string) string {
	switch role {
	case "captain":
		return "командир воздушного судна"
	case "first_officer":
		return "второй пилот"
	default:
		return role
	}
}

// flightStatusName возвращает русское название статуса.
func flightStatusName(status string) string {
	switch status {
	case "planned":
		return "запланирован"
	case "cancelled":
		return "отменён"
	case "completed":
		return "завершён"
	default:
		return status
	}
}

// storageError сохраняет техническую причину для журнала, не для HTTP-ответа.
func storageError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %v", ErrStorage, err)
}

func uniqueViolation(err error) bool {
	var pg interface{ SQLState() string }
	return errors.As(err, &pg) && pg.SQLState() == "23505"
}
