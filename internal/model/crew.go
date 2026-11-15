package model

type CrewAssignment struct {
	ID       int
	FlightID int
	PilotID  int
	Role     string
	Status   string
}
