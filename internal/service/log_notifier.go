package service

import (
	"aviamess/internal/model"
	"log"
)

type LogCrewNotifier struct{}

func NewLogCrewNotifier() *LogCrewNotifier {
	return &LogCrewNotifier{}
}

func (n *LogCrewNotifier) AssignmentCreated(a model.CrewAssignment) error {
	log.Printf(
		"[NOTIFICATION] Создано назначение: рейс=%d, пилот=%d, роль=%s",
		a.FlightID,
		a.PilotID,
		a.Role,
	)
	return nil
}

func (n *LogCrewNotifier) AssignmentUpdated(
	a model.CrewAssignment,
) error {

	if a.Status == "cancelled" {
		log.Printf(
			"[NOTIFICATION] Отменено назначение: ID=%d, рейс=%d, пилот=%d",
			a.ID,
			a.FlightID,
			a.PilotID,
		)

		return nil
	}

	log.Printf(
		"[NOTIFICATION] Изменено назначение: ID=%d, рейс=%d, пилот=%d",
		a.ID,
		a.FlightID,
		a.PilotID,
	)

	return nil
}

func (n *LogCrewNotifier) AssignmentDeleted(a model.CrewAssignment) error {
	log.Printf(
		"[NOTIFICATION] Удалено назначение: ID=%d, рейс=%d, пилот=%d",
		a.ID,
		a.FlightID,
		a.PilotID,
	)
	return nil
}
