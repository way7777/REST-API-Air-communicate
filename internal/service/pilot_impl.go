package service

import (
	"aviamess/internal/model"
	"time"
)

type PilotServiceImpl struct {
	pilots []model.Pilot
}

func NewPilotService() *PilotServiceImpl {
	return &PilotServiceImpl{
		pilots: []model.Pilot{
			{
				ID:                1,
				FullName:          "Иванов Иван Иванович",
				LicenseType:       "ATPL",
				AircraftRatings:   []string{"Airbus A320", "Boeing 737"},
				MedicalValidUntil: time.Date(2027, 12, 31, 0, 0, 0, 0, time.UTC),
				EnglishLevel:      4,
			},
			{
				ID:                2,
				FullName:          "Петров Пётр Петрович",
				LicenseType:       "CPL",
				AircraftRatings:   []string{"Airbus A320"},
				MedicalValidUntil: time.Date(2027, 06, 30, 0, 0, 0, 0, time.UTC),
				EnglishLevel:      4,
			},
			{
				ID:                3,
				FullName:          "Сидоров Алексей Сергеевич",
				LicenseType:       "ATPL",
				AircraftRatings:   []string{"Boeing 737"},
				MedicalValidUntil: time.Date(2026, 10, 01, 0, 0, 0, 0, time.UTC),
				EnglishLevel:      3,
			},
			{
				ID:                4,
				FullName:          "Смирнов Андрей Викторович",
				LicenseType:       "ATPL",
				AircraftRatings:   []string{"Airbus A320"},
				MedicalValidUntil: time.Date(2027, 12, 31, 0, 0, 0, 0, time.UTC),
				EnglishLevel:      4,
			},
		},
	}
}

func (s *PilotServiceImpl) GetAll() []model.Pilot {
	result := make([]model.Pilot, 0, len(s.pilots))

	for _, p := range s.pilots {
		p.AircraftRatings = append([]string(nil), p.AircraftRatings...)
		result = append(result, p)
	}

	return result
}

func (s *PilotServiceImpl) GetByID(id int) (model.Pilot, bool) {
	for _, p := range s.pilots {
		if p.ID == id {
			p.AircraftRatings = append([]string(nil), p.AircraftRatings...)
			return p, true
		}
	}

	return model.Pilot{}, false
}

func (s *PilotServiceImpl) GetModelByID(id int) (model.Pilot, bool) {
	for _, p := range s.pilots {
		if p.ID == id {
			p.AircraftRatings = append([]string(nil), p.AircraftRatings...)
			return p, true
		}
	}

	return model.Pilot{}, false
}
