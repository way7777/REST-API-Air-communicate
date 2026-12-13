package crew

type CrewAssignment struct {
	ID       int    `json:"id"`
	FlightID int    `json:"flightId"`
	PilotID  int    `json:"pilotId"`
	Role     string `json:"role"`
	Status   string `json:"status"`
	FullName string `json:"fullName,omitempty"`
}

type CreateCrewAssignmentRequest struct {
	PilotID int    `json:"pilotId"`
	Role    string `json:"role"`
}

type PilotFlightResponse struct {
	FlightID         int    `json:"flightId"`
	FlightNumber     string `json:"flightNumber"`
	DepartureAirport string `json:"departureAirport"`
	ArrivalAirport   string `json:"arrivalAirport"`
	DepartureTime    string `json:"departureTime"`
	ArrivalTime      string `json:"arrivalTime"`
	AircraftType     string `json:"aircraftType"`
	FlightStatus     string `json:"flightStatus"`
	CrewRole         string `json:"crewRole"`
}

type ReplacePilotRequest struct {
	PilotID int `json:"pilotId"`
}

type FlightCrewResponse struct {
	FlightID    int              `json:"flightId"`
	Ready       bool             `json:"ready"`
	Assignments []CrewAssignment `json:"assignments"`
}
