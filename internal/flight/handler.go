package flight

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func GetFlights(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(Flights)
	if err != nil {
		http.Error(w, "Ошибка формирования json", http.StatusInternalServerError)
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
