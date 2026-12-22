package mapper

import (
	"aviamess/internal/model"
	"aviamess/internal/pilot"
	"time"
)

func formatDocumentDate(value time.Time) string {
	if value.IsZero() {
		return ""
	}

	return value.Format(time.DateOnly)
}

func ToPilotResponse(p model.Pilot) pilot.Pilot {
	ratings := make(
		[]pilot.QualificationRatingResponse,
		0,
		len(p.QualificationRatings),
	)

	for _, rating := range p.QualificationRatings {
		ratings = append(
			ratings,
			pilot.QualificationRatingResponse{
				AircraftType: rating.AircraftType,
				ValidFrom:    formatDocumentDate(rating.ValidFrom), ValidUntil: formatDocumentDate(rating.ValidUntil),
			},
		)
	}

	periods := make(
		[]pilot.UnavailabilityPeriodResponse,
		0,
		len(p.UnavailabilityPeriods),
	)

	for _, period := range p.UnavailabilityPeriods {
		periods = append(
			periods,
			pilot.UnavailabilityPeriodResponse{
				Start:  period.Start.Format(time.RFC3339),
				End:    period.End.Format(time.RFC3339),
				Reason: period.Reason,
			},
		)
	}

	return pilot.Pilot{
		ID:                    p.ID,
		FullName:              p.FullName,
		LicenseType:           p.LicenseType,
		LicenseValidUntil:     formatDocumentDate(p.LicenseValidUntil),
		AircraftRatings:       append([]string{}, p.AircraftRatings...),
		QualificationRatings:  ratings,
		MedicalValidUntil:     formatDocumentDate(p.MedicalValidUntil),
		EnglishLevel:          p.EnglishLevel,
		EnglishValidUntil:     formatDocumentDate(p.EnglishValidUntil),
		UnavailabilityPeriods: periods,
	}
}
