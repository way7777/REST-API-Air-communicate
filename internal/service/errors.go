package service

import "errors"

var (
	ErrFlightAlreadyExists = errors.New("такой рейс уже существует")
	ErrFlightNotFound      = errors.New("рейс не найден")
	ErrPilotNotFound       = errors.New("пилот не найден")
	ErrInvalidCrewRole     = errors.New("некорректная роль пилота")

	ErrCrewConflict = errors.New("конфликт назначения экипажа")

	ErrPilotNotQualified = errors.New("пилот не соответствует требованиям")

	ErrInvalidFlightSchedule      = errors.New("некорректное расписание рейса")
	ErrAssignmentFlightNotFound   = errors.New("рейс существующего назначения не найден")
	ErrFlightHasActiveAssignments = errors.New("невозможно удалить рейс с активными назначениями экипажа")
	ErrAssignmentNotFound         = errors.New("назначение экипажа не найдено")

	ErrFlightCannotBeCancelled   = errors.New("рейс не может быть отменён")
	ErrPilotHasActiveAssignments = errors.New("невозможно удалить пилота с активными назначениями")
)
