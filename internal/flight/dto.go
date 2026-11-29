package flight

type FlightResponse struct {
	ID               int    `json:"id"`
	FlightNumber     string `json:"flightNumber"`
	DepartureAirport string `json:"departureAirport"`
	ArrivalAirport   string `json:"arrivalAirport"`
	DepartureTime    string `json:"departureTime"`
	ArrivalTime      string `json:"arrivalTime"`
	AircraftType     string `json:"aircraftType"`
	Status           string `json:"status"`
	IsInternational  bool   `json:"isInternational"`
}

type CreateFlightRequest struct {
	FlightNumber     string `json:"flightNumber"`
	DepartureAirport string `json:"departureAirport"`
	ArrivalAirport   string `json:"arrivalAirport"`
	DepartureTime    string `json:"departureTime"`
	ArrivalTime      string `json:"arrivalTime"`
	AircraftType     string `json:"aircraftType"`
	IsInternational  bool   `json:"isInternational"`
}
