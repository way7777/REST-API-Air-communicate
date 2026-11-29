package service

import (
	"aviamess/internal/model"
	"fmt"
	"time"
)

// isDocumentValid проверяет действительность документа
// на дату вылета включительно.
func isDocumentValid(validUntil, departureTime time.Time) bool {
	if validUntil.IsZero() || departureTime.IsZero() {
		return false
	}

	return departureTime.Format(time.DateOnly) <=
		validUntil.Format(time.DateOnly)
}

// validatePilotQualification проверяет соответствие
// пилота требованиям авиарейса и роли в экипаже.
func validatePilotQualification(
	pilot model.Pilot,
	flight model.Flight,
	role string,
) error {
	// БП-07. Требования международных рейсов.
	if flight.IsInternational {
		if pilot.EnglishLevel < 4 {
			return fmt.Errorf(
				"%w: требуется уровень английского ICAO не ниже 4",
				ErrPilotNotQualified,
			)
		}

		if !isDocumentValid(
			pilot.EnglishValidUntil,
			flight.DepartureTime,
		) {
			return fmt.Errorf(
				"%w: языковое подтверждение отсутствует или просрочено",
				ErrPilotNotQualified,
			)
		}
	}

	// БП-03. Действительность свидетельства.
	if !isDocumentValid(
		pilot.LicenseValidUntil,
		flight.DepartureTime,
	) {
		return fmt.Errorf(
			"%w: свидетельство пилота отсутствует или просрочено",
			ErrPilotNotQualified,
		)
	}

	switch role {
	case "captain":
		if pilot.LicenseType != "ATPL" {
			return fmt.Errorf(
				"%w: для КВС требуется свидетельство ATPL",
				ErrPilotNotQualified,
			)
		}

	case "first_officer":
		if pilot.LicenseType != "CPL" &&
			pilot.LicenseType != "ATPL" {
			return fmt.Errorf(
				"%w: для второго пилота требуется CPL или ATPL",
				ErrPilotNotQualified,
			)
		}

	default:
		return ErrInvalidCrewRole
	}

	// БП-04. Действующий квалификационный допуск.
	hasValidRating := false

	for _, rating := range pilot.QualificationRatings {
		if rating.AircraftType == flight.AircraftType &&
			isDocumentValid(
				rating.ValidUntil,
				flight.DepartureTime,
			) {
			hasValidRating = true
			break
		}
	}

	if !hasValidRating {
		return fmt.Errorf(
			"%w: отсутствует допуск к данному типу самолёта или срок его действия истёк",
			ErrPilotNotQualified,
		)
	}

	// БП-05. Медицинская годность.
	if pilot.MedicalValidUntil.IsZero() {
		return fmt.Errorf(
			"%w: отсутствует срок действия медицинского заключения",
			ErrPilotNotQualified,
		)
	}

	if !isDocumentValid(
		pilot.MedicalValidUntil,
		flight.DepartureTime,
	) {
		return fmt.Errorf(
			"%w: срок медицинского заключения истёк",
			ErrPilotNotQualified,
		)
	}

	return nil
}

// validatePilotAvailability проверяет периоды
// недоступности пилота согласно БП-06.
func validatePilotAvailability(
	pilot model.Pilot,
	flight model.Flight,
) error {

	for _, period := range pilot.UnavailabilityPeriods {
		if flight.DepartureTime.Before(period.End) &&
			period.Start.Before(flight.ArrivalTime) {

			return fmt.Errorf(
				"%w: пилот недоступен в период выполнения рейса",
				ErrCrewConflict,
			)
		}
	}

	return nil
}
