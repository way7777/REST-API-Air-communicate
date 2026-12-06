package service

import (
	"aviamess/internal/model"
	"time"
)

type FlightRepository interface {
	GetAll(string) ([]model.Flight, error)
	GetByID(int) (model.Flight, bool, error)
	FindDuplicate(string, time.Time) (model.Flight, bool, error)
	Create(model.Flight) (model.Flight, error)
	Delete(int) error
	Cancel(int) (model.Flight, []model.CrewAssignment, error)
}

type PilotRepository interface {
	GetAll() ([]model.Pilot, error)
	GetByID(int) (model.Pilot, bool, error)
	Delete(int) error
}

type CrewRepository interface {
	GetByID(int) (model.CrewAssignment, bool, error)
	GetByFlight(int) ([]model.CrewAssignment, error)
	GetByPilot(int) ([]model.CrewAssignment, error)
	Create(model.CrewAssignment) (model.CrewAssignment, error)
	Delete(int) (model.CrewAssignment, error)
	UpdateRole(int, string) (model.CrewAssignment, error)
	ReplacePilot(int, int) (model.CrewAssignment, error)
}
