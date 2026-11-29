package flight

import (
	"encoding/json"
	"testing"
)

func TestCreateFlightRequestJSON(t *testing.T) {
	data := []byte(`{
		"flightNumber": "SU-500",
		"departureAirport": "SVO",
		"arrivalAirport": "IST",
		"departureTime": "2026-12-15T10:00:00Z",
		"arrivalTime": "2026-12-15T14:00:00Z",
		"aircraftType": "Airbus A320",
		"isInternational": true
	}`)

	var request CreateFlightRequest

	if err := json.Unmarshal(data, &request); err != nil {
		t.Fatalf("ошибка декодирования DTO: %v", err)
	}

	expected := CreateFlightRequest{
		FlightNumber:     "SU-500",
		DepartureAirport: "SVO",
		ArrivalAirport:   "IST",
		DepartureTime:    "2026-12-15T10:00:00Z",
		ArrivalTime:      "2026-12-15T14:00:00Z",
		AircraftType:     "Airbus A320",
		IsInternational:  true,
	}

	if request != expected {
		t.Fatalf(
			"ожидалось %+v, получено %+v",
			expected,
			request,
		)
	}
}

func TestCreateFlightRequestInvalidJSON(t *testing.T) {
	tests := []string{
		`{"flightNumber": 123}`,
		`{"isInternational": "true"}`,
		`{"departureTime": 123}`,
		`{"flightNumber": "SU-500"`,
	}

	for _, data := range tests {
		t.Run(data, func(t *testing.T) {
			var request CreateFlightRequest

			err := json.Unmarshal([]byte(data), &request)

			if err == nil {
				t.Fatal("ожидалась ошибка декодирования DTO")
			}
		})
	}
}
