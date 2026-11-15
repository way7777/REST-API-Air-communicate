package model

import "time"

type Pilot struct {
	ID                int
	FullName          string
	LicenseType       string
	AircraftRatings   []string
	MedicalValidUntil time.Time
	EnglishLevel      int
}
