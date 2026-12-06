package service

import (
	"aviamess/internal/model"
	"log"
	"time"
)

type PilotServiceImpl struct {
	pilots []model.Pilot
}

func NewPilotService() *PilotServiceImpl {
	validUntil := time.Date(
		2027, 12, 31, 0, 0, 0, 0, time.UTC,
	)

	return &PilotServiceImpl{
		pilots: []model.Pilot{
			{
				ID:                1,
				FullName:          "Иванов Иван Иванович",
				Email:             "ivanov@example.com",
				LicenseType:       "ATPL",
				LicenseValidUntil: validUntil,
				AircraftRatings:   []string{"Airbus A320", "Boeing 737"},
				QualificationRatings: []model.QualificationRating{
					{
						AircraftType: "Airbus A320",
						ValidUntil:   validUntil,
					},
					{
						AircraftType: "Boeing 737",
						ValidUntil:   validUntil,
					},
				},
				MedicalValidUntil: validUntil,
				EnglishLevel:      4,
				EnglishValidUntil: validUntil,
			},
			{
				ID:                2,
				FullName:          "Петров Пётр Петрович",
				Email:             "petrov@example.com",
				LicenseType:       "CPL",
				LicenseValidUntil: validUntil,
				AircraftRatings:   []string{"Airbus A320"},
				QualificationRatings: []model.QualificationRating{
					{
						AircraftType: "Airbus A320",
						ValidUntil:   validUntil,
					},
				},
				MedicalValidUntil: time.Date(
					2027, 6, 30, 0, 0, 0, 0, time.UTC,
				),
				EnglishLevel:      4,
				EnglishValidUntil: validUntil,
			},
			{
				ID:                3,
				FullName:          "Сидоров Алексей Сергеевич",
				Email:             "sidorov@example.com",
				LicenseType:       "ATPL",
				LicenseValidUntil: validUntil,
				AircraftRatings:   []string{"Boeing 737"},
				QualificationRatings: []model.QualificationRating{
					{
						AircraftType: "Boeing 737",
						ValidUntil:   validUntil,
					},
				},
				MedicalValidUntil: time.Date(
					2026, 10, 1, 0, 0, 0, 0, time.UTC,
				),
				EnglishLevel:      3,
				EnglishValidUntil: validUntil,
			},
			{
				ID:                4,
				FullName:          "Смирнов Андрей Викторович",
				Email:             "smirnov@example.com",
				LicenseType:       "ATPL",
				LicenseValidUntil: validUntil,
				AircraftRatings:   []string{"Airbus A320"},
				QualificationRatings: []model.QualificationRating{
					{
						AircraftType: "Airbus A320",
						ValidUntil:   validUntil,
					},
				},
				MedicalValidUntil: validUntil,
				EnglishLevel:      4,
				EnglishValidUntil: validUntil,
				UnavailabilityPeriods: []model.UnavailabilityPeriod{
					{
						Start: time.Date(
							2026, 12, 10, 0, 0, 0, 0, time.UTC,
						),
						End: time.Date(
							2026, 12, 20, 0, 0, 0, 0, time.UTC,
						),
						Reason: "Отпуск",
					},
				},
			},
		},
	}
}

// copyPilot создаёт копию пилота вместе с его срезами.
func copyPilot(p model.Pilot) model.Pilot {
	p.AircraftRatings = append(
		[]string(nil),
		p.AircraftRatings...,
	)

	p.QualificationRatings = append(
		[]model.QualificationRating(nil),
		p.QualificationRatings...,
	)

	p.UnavailabilityPeriods = append(
		[]model.UnavailabilityPeriod(nil),
		p.UnavailabilityPeriods...,
	)

	return p
}

func (s *PilotServiceImpl) GetAll() []model.Pilot {
	result := make([]model.Pilot, 0, len(s.pilots))

	for _, p := range s.pilots {
		result = append(result, copyPilot(p))
	}

	return result
}

func (s *PilotServiceImpl) GetByID(id int) (model.Pilot, bool) {
	for _, p := range s.pilots {
		if p.ID == id {
			return copyPilot(p), true
		}
	}

	return model.Pilot{}, false
}

func (s *PilotServiceImpl) GetModelByID(id int) (model.Pilot, bool) {
	return s.GetByID(id)
}

func (s *PilotServiceImpl) Delete(
	id int,
	hasActiveAssignments func(int) bool,
) (err error) {
	defer func() {
		if err != nil {
			log.Printf("Удаление пилота %d отклонено: %v", id, err)
		}
	}()

	for i, pilot := range s.pilots {
		if pilot.ID != id {
			continue
		}

		if hasActiveAssignments(id) {
			return newContextError(
				ErrPilotHasActiveAssignments,
				"Невозможно удалить пилота %s: у него имеются активные назначения на авиарейсы. Сначала прекратите эти назначения.",
				describePilot(pilot),
			)
		}

		s.pilots = append(
			s.pilots[:i],
			s.pilots[i+1:]...,
		)

		log.Printf("Пилот удалён: id=%d", id)
		return nil
	}

	return newContextError(
		ErrPilotNotFound,
		"Пилот с идентификатором %d не найден.",
		id,
	)
}
