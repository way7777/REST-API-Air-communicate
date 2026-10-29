package flight

var Flights = []FlightResponse{
	{
		ID:               1,
		FlightNumber:     "SU-101",
		DepartureAirport: "SVO",
		ArrivalAirport:   "KZN",
		AircraftType:     "Airbus A320",
		Status:           "planned",
	},
	{
		ID:               2,
		FlightNumber:     "SU-205",
		DepartureAirport: "SVO",
		ArrivalAirport:   "AER",
		AircraftType:     "Boeing 737",
		Status:           "planned",
	},
	{
		ID:               3,
		FlightNumber:     "SU-310",
		DepartureAirport: "LED",
		ArrivalAirport:   "DME",
		AircraftType:     "Airbus A320",
		Status:           "cancelled",
	},
}
