package pilot

type Pilot struct {
	ID                int      `json:"id"`
	FullName          string   `json:"fullName"`
	LicenseType       string   `json:"licenseType"`
	AircraftRatings   []string `json:"aircraftRatings"`
	MedicalValidUntil string   `json:"medicalValidUntil"`
	EnglishLevel      int      `json:"englishLevel"`
}
