package service

import (
	"aviamess/internal/model"
	"strings"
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
			return newContextError(
				ErrPilotNotQualified,
				"Пилот %s имеет уровень английского языка ICAO %d. Для выполнения международного рейса %s требуется уровень ICAO не ниже 4.",
				describePilot(pilot),
				pilot.EnglishLevel,
				describeFlight(flight),
			)
		}

		if !isDocumentValid(
			pilot.EnglishValidUntil,
			flight.DepartureTime,
		) {
			return newContextError(
				ErrPilotNotQualified,
				"Невозможно назначить пилота %s на международный рейс %s: языковое подтверждение отсутствует или просрочено. Срок действия: %s. Дата вылета: %s.",
				describePilot(pilot),
				describeFlight(flight),
				formatDate(pilot.EnglishValidUntil),
				formatDate(flight.DepartureTime),
			)
		}
	}

	// БП-03. Действительность свидетельства пилота.
	if !isDocumentValid(
		pilot.LicenseValidUntil,
		flight.DepartureTime,
	) {
		return newContextError(
			ErrPilotNotQualified,
			"Невозможно назначить пилота %s на рейс %s: свидетельство пилота отсутствует или просрочено. Срок действия свидетельства %s: %s. Дата вылета: %s.",
			describePilot(pilot),
			describeFlight(flight),
			pilot.LicenseType,
			formatDate(pilot.LicenseValidUntil),
			formatDate(flight.DepartureTime),
		)
	}

	switch role {

	case "captain":
		if pilot.LicenseType != "ATPL" {
			return newContextError(
				ErrPilotNotQualified,
				"Пилот %s имеет свидетельство %s. Для назначения командиром воздушного судна на рейс %s требуется действующее свидетельство ATPL.",
				describePilot(pilot),
				pilot.LicenseType,
				describeFlight(flight),
			)
		}

	case "first_officer":
		if pilot.LicenseType != "CPL" &&
			pilot.LicenseType != "ATPL" {

			return newContextError(
				ErrPilotNotQualified,
				"Пилот %s имеет свидетельство %s. Для назначения вторым пилотом на рейс %s требуется действующее свидетельство CPL или ATPL.",
				describePilot(pilot),
				pilot.LicenseType,
				describeFlight(flight),
			)
		}

	default:
		return newContextError(
			ErrInvalidCrewRole,
			"Указана недопустимая роль %q. Допустимые значения: captain (командир воздушного судна) и first_officer (второй пилот).",
			role,
		)
	}

	// БП-04. Действующий квалификационный допуск.
	hasValidRating := false
	hasRating := false
	var latestRatingDate time.Time

	for _, rating := range pilot.QualificationRatings {

		if !strings.EqualFold(rating.AircraftType, flight.AircraftType) {
			continue
		}

		hasRating = true

		if rating.ValidUntil.After(latestRatingDate) {
			latestRatingDate = rating.ValidUntil
		}

		if (rating.ValidFrom.IsZero() || rating.ValidFrom.Format(time.DateOnly) <= flight.DepartureTime.Format(time.DateOnly)) && isDocumentValid(
			rating.ValidUntil,
			flight.DepartureTime,
		) {
			hasValidRating = true
			break
		}
	}

	if !hasValidRating {

		if !hasRating {
			return newContextError(
				ErrPilotNotQualified,
				"Пилот %s не имеет квалификационного допуска к самолёту %s, используемому на рейсе %s.",
				describePilot(pilot),
				flight.AircraftType,
				describeFlight(flight),
			)
		}

		return newContextError(
			ErrPilotNotQualified,
			"Квалификационный допуск пилота %s к самолёту %s недействителен на дату вылета рейса %s. Проверьте дату начала и срок действия допуска: %s.",
			describePilot(pilot),
			flight.AircraftType,
			describeFlight(flight),
			formatDate(latestRatingDate),
		)
	}

	// БП-05. Медицинская годность.
	if pilot.MedicalValidUntil.IsZero() {
		return newContextError(
			ErrPilotNotQualified,
			"У пилота %s отсутствует срок действия медицинского заключения. Назначение на рейс %s невозможно.",
			describePilot(pilot),
			describeFlight(flight),
		)
	}

	if !isDocumentValid(
		pilot.MedicalValidUntil,
		flight.DepartureTime,
	) {
		return newContextError(
			ErrPilotNotQualified,
			"Срок медицинского заключения пилота %s истёк. Заключение действительно до %s, дата вылета рейса %s — %s. Назначение невозможно.",
			describePilot(pilot),
			formatDate(pilot.MedicalValidUntil),
			flight.FlightNumber,
			formatDate(flight.DepartureTime),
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

			return newContextError(
				ErrCrewConflict,
				"Пилот %s недоступен в период с %s по %s. Причина: %s. Расписание рейса %s пересекается с периодом недоступности пилота. Назначение невозможно.",
				describePilot(pilot),
				formatDateTime(period.Start),
				formatDateTime(period.End),
				period.Reason,
				describeFlight(flight),
			)
		}
	}

	return nil
}
