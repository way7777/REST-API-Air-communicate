package service

import (
	"aviamess/internal/model"
	"errors"
	"testing"
	"time"
)

func TestPilotQualificationDocuments(t *testing.T) {
	departure := time.Date(
		2026, 12, 15, 10, 0, 0, 0, time.UTC,
	)

	validUntil := time.Date(
		2027, 12, 31, 0, 0, 0, 0, time.UTC,
	)

	expired := time.Date(
		2026, 12, 14, 0, 0, 0, 0, time.UTC,
	)

	flight := model.Flight{
		AircraftType:    "Airbus A320",
		DepartureTime:   departure,
		ArrivalTime:     departure.Add(2 * time.Hour),
		IsInternational: true,
		Status:          "planned",
	}

	tests := []struct {
		name    string
		modify  func(*model.Pilot)
		wantErr error
	}{
		{
			name: "Все документы действительны",
		},
		{
			name: "Просроченное свидетельство",
			modify: func(p *model.Pilot) {
				p.LicenseValidUntil = expired
			},
			wantErr: ErrPilotNotQualified,
		},
		{
			name: "Отсутствует срок действия свидетельства",
			modify: func(p *model.Pilot) {
				p.LicenseValidUntil = time.Time{}
			},
			wantErr: ErrPilotNotQualified,
		},
		{
			name: "Просроченный квалификационный допуск",
			modify: func(p *model.Pilot) {
				p.QualificationRatings[0].ValidUntil = expired
			},
			wantErr: ErrPilotNotQualified,
		},
		{
			name: "Отсутствует квалификационный допуск",
			modify: func(p *model.Pilot) {
				p.QualificationRatings = nil
			},
			wantErr: ErrPilotNotQualified,
		},
		{
			name: "Просроченное языковое подтверждение",
			modify: func(p *model.Pilot) {
				p.EnglishValidUntil = expired
			},
			wantErr: ErrPilotNotQualified,
		},
		{
			name: "Отсутствует языковое подтверждение",
			modify: func(p *model.Pilot) {
				p.EnglishValidUntil = time.Time{}
			},
			wantErr: ErrPilotNotQualified,
		},
		{
			name: "Недостаточный уровень английского",
			modify: func(p *model.Pilot) {
				p.EnglishLevel = 3
			},
			wantErr: ErrPilotNotQualified,
		},
		{
			name: "Свидетельство действует в день вылета",
			modify: func(p *model.Pilot) {
				p.LicenseValidUntil = time.Date(
					2026, 12, 15, 0, 0, 0, 0, time.UTC,
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pilot := model.Pilot{
				ID:                1,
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
			}

			if tt.modify != nil {
				tt.modify(&pilot)
			}

			err := validatePilotQualification(
				pilot,
				flight,
				"captain",
			)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"ожидалась ошибка %v, получено %v",
					tt.wantErr,
					err,
				)
			}
		})
	}
}

func TestPilotUnavailabilityPeriods(t *testing.T) {
	departure := time.Date(
		2026, 12, 15, 10, 0, 0, 0, time.UTC,
	)

	arrival := departure.Add(2 * time.Hour)

	flight := model.Flight{
		DepartureTime: departure,
		ArrivalTime:   arrival,
	}

	tests := []struct {
		name    string
		periods []model.UnavailabilityPeriod
		wantErr error
	}{
		{
			name: "Пилот доступен",
		},
		{
			name: "Рейс полностью попадает в отпуск",
			periods: []model.UnavailabilityPeriod{
				{
					Start: departure.Add(-24 * time.Hour),
					End:   arrival.Add(24 * time.Hour),
				},
			},
			wantErr: ErrCrewConflict,
		},
		{
			name: "Недоступность начинается во время рейса",
			periods: []model.UnavailabilityPeriod{
				{
					Start: departure.Add(time.Hour),
					End:   arrival.Add(time.Hour),
				},
			},
			wantErr: ErrCrewConflict,
		},
		{
			name: "Недоступность заканчивается во время рейса",
			periods: []model.UnavailabilityPeriod{
				{
					Start: departure.Add(-time.Hour),
					End:   departure.Add(time.Hour),
				},
			},
			wantErr: ErrCrewConflict,
		},
		{
			name: "Недоступность заканчивается перед вылетом",
			periods: []model.UnavailabilityPeriod{
				{
					Start: departure.Add(-24 * time.Hour),
					End:   departure,
				},
			},
		},
		{
			name: "Недоступность начинается после прибытия",
			periods: []model.UnavailabilityPeriod{
				{
					Start: arrival,
					End:   arrival.Add(24 * time.Hour),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pilot := model.Pilot{
				UnavailabilityPeriods: tt.periods,
			}

			err := validatePilotAvailability(pilot, flight)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"ожидалась ошибка %v, получено %v",
					tt.wantErr,
					err,
				)
			}
		})
	}
}
