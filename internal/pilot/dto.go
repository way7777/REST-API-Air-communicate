package pilot

type QualificationRatingResponse struct {
	AircraftType string `json:"aircraftType"`
	ValidFrom    string `json:"validFrom"`
	ValidUntil   string `json:"validUntil"`
}

type UnavailabilityPeriodResponse struct {
	Start  string `json:"start"`
	End    string `json:"end"`
	Reason string `json:"reason"`
}

type Pilot struct {
	ID                    int                            `json:"id"`
	FullName              string                         `json:"fullName"`
	LicenseType           string                         `json:"licenseType"`
	LicenseValidUntil     string                         `json:"licenseValidUntil"`
	AircraftRatings       []string                       `json:"aircraftRatings"`
	QualificationRatings  []QualificationRatingResponse  `json:"qualificationRatings"`
	MedicalValidUntil     string                         `json:"medicalValidUntil"`
	EnglishLevel          int                            `json:"englishLevel"`
	EnglishValidUntil     string                         `json:"englishValidUntil"`
	UnavailabilityPeriods []UnavailabilityPeriodResponse `json:"unavailabilityPeriods"`
}
