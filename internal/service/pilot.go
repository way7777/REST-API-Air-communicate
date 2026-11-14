package service

import "aviamess/internal/pilot"

type PilotService interface {
	GetAll() []pilot.Pilot
	GetByID(id int) (pilot.Pilot, bool)
}
