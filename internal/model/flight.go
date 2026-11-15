package model

import "time"

type Flight struct {
	ID               int
	FlightNumber     string
	DepartureAirport string
	ArrivalAirport   string
	DepartureTime    time.Time
	ArrivalTime      time.Time
	AircraftType     string
	Status           string
	IsInternational  bool
}
