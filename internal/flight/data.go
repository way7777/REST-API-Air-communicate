package flight

var Flights = []FlightResponse{
	{
		ID:               1,
		FlightNumber:     "SU-101",
		DepartureAirport: "SVO",
		ArrivalAirport:   "KZN",
		DepartureTime:    "2026-11-15T10:00:00+03:00",
		ArrivalTime:      "2026-11-15T11:30:00+03:00",
		AircraftType:     "Airbus A320",
		Status:           "planned",
	},
	{
		ID:               2,
		FlightNumber:     "SU-205",
		DepartureAirport: "SVO",
		ArrivalAirport:   "AER",
		DepartureTime:    "2026-11-16T09:00:00+03:00",
		ArrivalTime:      "2026-11-16T11:30:00+03:00",
		AircraftType:     "Boeing 737",
		Status:           "planned",
	},
	{
		ID:               3,
		FlightNumber:     "SU-310",
		DepartureAirport: "LED",
		ArrivalAirport:   "DME",
		DepartureTime:    "2026-11-17T14:00:00+03:00",
		ArrivalTime:      "2026-11-17T15:30:00+03:00",
		AircraftType:     "Airbus A320",
		Status:           "cancelled",
	},
}
