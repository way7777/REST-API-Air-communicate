package flight

import (
	"encoding/json"
	"net/http"
	"strconv"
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
