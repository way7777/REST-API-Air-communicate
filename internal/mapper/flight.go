package mapper

import (
	"aviamess/internal/flight"
	"aviamess/internal/model"
	"fmt"
	"time"
)

func ToFlightResponse(f model.Flight) flight.FlightResponse {
	return flight.FlightResponse{
		ID:               f.ID,
		FlightNumber:     f.FlightNumber,
		DepartureAirport: f.DepartureAirport,
		ArrivalAirport:   f.ArrivalAirport,
		DepartureTime:    f.DepartureTime.Format(time.RFC3339),
		ArrivalTime:      f.ArrivalTime.Format(time.RFC3339),
		AircraftType:     f.AircraftType,
		Status:           f.Status,
		IsInternational:  f.IsInternational,
	}
}

func ToFlightModel(request flight.CreateFlightRequest) (model.Flight, error) {

	if request.DepartureTime == "" {
		return model.Flight{}, fmt.Errorf(
			"Не заполнено обязательное поле departureTime (время вылета).",
		)
	}

	departureTime, err := time.Parse(
		time.RFC3339,
		request.DepartureTime,
	)

	if err != nil {
		return model.Flight{}, fmt.Errorf(
			"Некорректное время вылета: значение поля departureTime %q имеет неверный формат. Укажите дату и время в формате RFC 3339, например 2026-12-01T10:00:00+03:00.",
			request.DepartureTime,
		)
	}

	if request.ArrivalTime == "" {
		return model.Flight{}, fmt.Errorf(
			"Не заполнено обязательное поле arrivalTime (время прибытия).",
		)
	}

	arrivalTime, err := time.Parse(
		time.RFC3339,
		request.ArrivalTime,
	)

	if err != nil {
		return model.Flight{}, fmt.Errorf(
			"Некорректное время прибытия: значение поля arrivalTime %q имеет неверный формат. Укажите дату и время в формате RFC 3339, например 2026-12-01T11:30:00+03:00.",
			request.ArrivalTime,
		)
	}

	return model.Flight{
		FlightNumber:     request.FlightNumber,
		DepartureAirport: request.DepartureAirport,
		ArrivalAirport:   request.ArrivalAirport,
		DepartureTime:    departureTime,
		ArrivalTime:      arrivalTime,
		AircraftType:     request.AircraftType,
		IsInternational:  request.IsInternational,
	}, nil
}
