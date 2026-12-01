package mapper

import (
	"aviamess/internal/flight"
	"aviamess/internal/model"
	"strings"
	"testing"
	"time"
)

func TestToFlightModel(t *testing.T) {
	request := flight.CreateFlightRequest{
		FlightNumber:     "SU-500",
		DepartureAirport: "SVO",
		ArrivalAirport:   "IST",
		DepartureTime:    "2026-12-15T10:00:00+03:00",
		ArrivalTime:      "2026-12-15T14:00:00+03:00",
		AircraftType:     "Airbus A320",
		IsInternational:  true,
	}

	result, err := ToFlightModel(request)

	if err != nil {
		t.Fatalf("ошибка преобразования DTO: %v", err)
	}

	if result.FlightNumber != request.FlightNumber ||
		result.DepartureAirport != request.DepartureAirport ||
		result.ArrivalAirport != request.ArrivalAirport ||
		result.AircraftType != request.AircraftType ||
		result.IsInternational != request.IsInternational {
		t.Fatal("поля модели не соответствуют DTO")
	}

	if result.DepartureTime.Format(time.RFC3339) != request.DepartureTime {
		t.Fatal("некорректное преобразование времени вылета")
	}

	if result.ArrivalTime.Format(time.RFC3339) != request.ArrivalTime {
		t.Fatal("некорректное преобразование времени прибытия")
	}

	if result.ID != 0 || result.Status != "" {
		t.Fatal("маппер не должен назначать ID и статус")
	}
}

func TestToFlightModelInvalidTime(t *testing.T) {
	tests := []struct {
		name      string
		departure string
		arrival   string
		expected  string
	}{
		{
			name:      "Некорректное время вылета",
			departure: "invalid",
			arrival:   "2026-12-15T12:00:00Z",
			expected:  "Некорректное время вылета",
		},
		{
			name:      "Некорректное время прибытия",
			departure: "2026-12-15T10:00:00Z",
			arrival:   "invalid",
			expected:  "Некорректное время прибытия",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := flight.CreateFlightRequest{
				DepartureTime: tt.departure,
				ArrivalTime:   tt.arrival,
			}

			_, err := ToFlightModel(request)

			if err == nil {
				t.Fatal("ожидалась ошибка преобразования")
			}

			if !strings.Contains(err.Error(), tt.expected) {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
		})
	}
}

func TestToFlightResponse(t *testing.T) {
	departure := time.Date(
		2026, 12, 15, 10, 0, 0, 0, time.UTC,
	)

	arrival := departure.Add(2 * time.Hour)

	f := model.Flight{
		ID:               4,
		FlightNumber:     "SU-500",
		DepartureAirport: "SVO",
		ArrivalAirport:   "LED",
		DepartureTime:    departure,
		ArrivalTime:      arrival,
		AircraftType:     "Airbus A320",
		Status:           "planned",
		IsInternational:  false,
	}

	expected := flight.FlightResponse{
		ID:               4,
		FlightNumber:     "SU-500",
		DepartureAirport: "SVO",
		ArrivalAirport:   "LED",
		DepartureTime:    "2026-12-15T10:00:00Z",
		ArrivalTime:      "2026-12-15T12:00:00Z",
		AircraftType:     "Airbus A320",
		Status:           "planned",
		IsInternational:  false,
	}

	result := ToFlightResponse(f)

	if result != expected {
		t.Fatalf(
			"ожидалось %+v, получено %+v",
			expected,
			result,
		)
	}
}
