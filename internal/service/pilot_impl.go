package service

import "aviamess/internal/pilot"

type PilotServiceImpl struct {
	pilots []pilot.Pilot
}

func NewPilotService() *PilotServiceImpl {
	return &PilotServiceImpl{
		pilots: []pilot.Pilot{
			{
				ID:                1,
				FullName:          "Иванов Иван Иванович",
				LicenseType:       "ATPL",
				AircraftRatings:   []string{"Airbus A320", "Boeing 737"},
				MedicalValidUntil: "2027-12-31",
				EnglishLevel:      4,
			},
			{
				ID:                2,
				FullName:          "Петров Пётр Петрович",
				LicenseType:       "CPL",
				AircraftRatings:   []string{"Airbus A320"},
				MedicalValidUntil: "2027-06-30",
				EnglishLevel:      4,
			},
			{
				ID:                3,
				FullName:          "Сидоров Алексей Сергеевич",
				LicenseType:       "ATPL",
				AircraftRatings:   []string{"Boeing 737"},
				MedicalValidUntil: "2026-10-01",
				EnglishLevel:      3,
			},
			{
				ID:                4,
				FullName:          "Смирнов Андрей Викторович",
				LicenseType:       "ATPL",
				AircraftRatings:   []string{"Airbus A320"},
				MedicalValidUntil: "2027-12-31",
				EnglishLevel:      4,
			},
		},
	}
}

func (s *PilotServiceImpl) GetAll() []pilot.Pilot {
	result := make([]pilot.Pilot, 0, len(s.pilots))

	for _, p := range s.pilots {
		p.AircraftRatings = append([]string(nil), p.AircraftRatings...)
		result = append(result, p)
	}

	return result
}

func (s *PilotServiceImpl) GetByID(id int) (pilot.Pilot, bool) {
	for _, p := range s.pilots {
		if p.ID == id {
			p.AircraftRatings = append([]string(nil), p.AircraftRatings...)
			return p, true
		}
	}

	return pilot.Pilot{}, false
}
