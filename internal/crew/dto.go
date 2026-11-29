package crew

type CrewAssignment struct {
	ID       int    `json:"id"`
	FlightID int    `json:"flightId"`
	PilotID  int    `json:"pilotId"`
	Role     string `json:"role"`
	Status   string `json:"status"`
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
