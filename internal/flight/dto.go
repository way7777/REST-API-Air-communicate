package flight

type FlightResponse struct {
	ID               int    `json:"id"`
	FlightNumber     string `json:"flightNumber"`
	DepartureAirport string `json:"departureAirport"`
	ArrivalAirport   string `json:"arrivalAirport"`
	AircraftType     string `json:"aircraftType"`
	Status           string `json:"status"`
}
