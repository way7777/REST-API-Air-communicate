package model

import "time"

// QualificationRating — квалификационный допуск к типу самолёта.
type QualificationRating struct {
	AircraftType string
	ValidFrom    time.Time
	ValidUntil   time.Time
}

// UnavailabilityPeriod — период недоступности пилота.
type UnavailabilityPeriod struct {
	Start  time.Time
	End    time.Time
	Reason string
}

type Pilot struct {
	ID                    int
	FullName              string
	Email                 string
	LicenseType           string
	LicenseValidUntil     time.Time
	AircraftRatings       []string
	QualificationRatings  []QualificationRating
	MedicalValidUntil     time.Time
	EnglishLevel          int
	EnglishValidUntil     time.Time
	UnavailabilityPeriods []UnavailabilityPeriod
}
