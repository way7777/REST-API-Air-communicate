package service

import "aviamess/internal/model"

type PilotService interface {
	GetAll() ([]model.Pilot, error)
	GetByID(id int) (model.Pilot, bool, error)
	Delete(id int, hasActiveAssignments func(int) (bool, error)) error
}
