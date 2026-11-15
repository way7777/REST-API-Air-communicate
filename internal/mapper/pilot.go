package mapper

import (
	"aviamess/internal/model"
	"aviamess/internal/pilot"
	"time"
)

func ToPilotResponse(p model.Pilot) pilot.Pilot {
	return pilot.Pilot{
		ID:                p.ID,
		FullName:          p.FullName,
		LicenseType:       p.LicenseType,
		AircraftRatings:   append([]string(nil), p.AircraftRatings...),
		MedicalValidUntil: p.MedicalValidUntil.Format(time.DateOnly),
		EnglishLevel:      p.EnglishLevel,
	}
}
