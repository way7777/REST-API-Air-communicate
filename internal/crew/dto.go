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
