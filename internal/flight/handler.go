package flight

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func GetFlights(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := r.URL.Query().Get("status")

	result := make([]FlightResponse, 0)

	for _, flight := range Flights {
		if status == "" || flight.Status == status {
			result = append(result, flight)
		}
	}

	err := json.NewEncoder(w).Encode(result)
	if err != nil {
		http.Error(w, "Ошибка формирования JSON", http.StatusInternalServerError)
		return
	}
}

func GetFlightByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID рейса", http.StatusBadRequest)
		return
	}

	for _, flight := range Flights {
		if flight.ID == id {
			json.NewEncoder(w).Encode(flight)
			return
		}
	}

	http.Error(w, "Рейс не найден", http.StatusNotFound)
}

func CreateFlight(w http.ResponseWriter, r *http.Request) {
	var request CreateFlightRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	if request.FlightNumber == "" ||
		request.DepartureAirport == "" ||
		request.ArrivalAirport == "" ||
		request.DepartureTime == "" ||
		request.ArrivalTime == "" ||
		request.AircraftType == "" {
		http.Error(w, "Не заполнены обязательные поля", http.StatusBadRequest)
		return
	}

	if request.DepartureAirport == request.ArrivalAirport {
		http.Error(w, "Аэропорты отправления и прибытия совпадают", http.StatusBadRequest)
		return
	}

	departure, err := time.Parse(time.RFC3339, request.DepartureTime)
	if err != nil {
		http.Error(w, "Некорректное время вылета", http.StatusBadRequest)
		return
	}

	arrival, err := time.Parse(time.RFC3339, request.ArrivalTime)
	if err != nil || !arrival.After(departure) {
		http.Error(w, "Некорректное время прибытия", http.StatusBadRequest)
		return
	}

	newID := 1
	for _, flight := range Flights {
		if flight.ID >= newID {
			newID = flight.ID + 1
		}

		if flight.FlightNumber == request.FlightNumber {
			existingDeparture, err := time.Parse(
				time.RFC3339,
				flight.DepartureTime,
			)
			if err != nil {
				http.Error(w, "Ошибка времени существующего рейса", http.StatusInternalServerError)
				return
			}

			if existingDeparture.Equal(departure) {
				http.Error(w, "Рейс с таким номером и временем уже существует", http.StatusConflict)
				return
			}
		}
	}

	newFlight := FlightResponse{
		ID:               newID,
		FlightNumber:     request.FlightNumber,
		DepartureAirport: request.DepartureAirport,
		ArrivalAirport:   request.ArrivalAirport,
		DepartureTime:    request.DepartureTime,
		ArrivalTime:      request.ArrivalTime,
		AircraftType:     request.AircraftType,
		Status:           "planned",
	}

	Flights = append(Flights, newFlight)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newFlight)
}
