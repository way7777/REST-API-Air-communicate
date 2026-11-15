package service

import "aviamess/internal/model"

type PilotService interface {
	GetAll() []model.Pilot
	GetByID(id int) (model.Pilot, bool)
}
