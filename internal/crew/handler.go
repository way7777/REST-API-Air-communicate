package crew

import (
	"aviamess/internal/flight"
	"aviamess/internal/pilot"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func CreateAssigment(w http.ResponseWriter, r *http.Request) {
	flightID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || flightID <= 0 {
		http.Error(w, "Некорректный ID рейса", http.StatusBadRequest)
		return
	}

	var selectedFlight *flight.FlightResponse

	for i := range flight.Flights {
		if flight.Flights[i].ID == flightID {
			selectedFlight = &flight.Flights[i]
			break
		}
	}

	if selectedFlight == nil {
		http.Error(w, "Рейс не найден", http.StatusNotFound)
		return
	}

	var request CreateCrewAssignmentRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	if request.PilotID <= 0 {
		http.Error(w, "Некорректный ID пилота", http.StatusBadRequest)
		return
	}

	var selectedPilot *pilot.Pilot

	for i := range pilot.Pilots {
		if pilot.Pilots[i].ID == request.PilotID {
			selectedPilot = &pilot.Pilots[i]
			break
		}
	}

	if selectedPilot == nil {
		http.Error(w, "Пилот не найден", http.StatusNotFound)
		return
	}

	if request.Role != "captain" && request.Role != "first_officer" {
		http.Error(w, "Некорректная роль пилота", http.StatusBadRequest)
		return
	}

	hasRating := false

	for _, aircraftType := range selectedPilot.AircraftRatings {
		if aircraftType == selectedFlight.AircraftType {
			hasRating = true
			break
		}
	}

	if !hasRating {
		http.Error(
			w,
			"У пилота отсутствует допуск к данному типу воздушного судна",
			http.StatusUnprocessableEntity,
		)
		return
	}

	medicalValidUntil, err := time.Parse(
		"2006-01-02",
		selectedPilot.MedicalValidUntil,
	)
	if err != nil {
		http.Error(
			w,
			"Некорректная дата медицинского заключения",
			http.StatusUnprocessableEntity,
		)
		return
	}

	departureTime, err := time.Parse(
		time.RFC3339,
		selectedFlight.DepartureTime,
	)
	if err != nil {
		http.Error(
			w,
			"Некорректное время вылета рейса",
			http.StatusUnprocessableEntity,
		)
		return
	}

	departureDate := departureTime.Format("2006-01-02")
	medicalExpiryDate := medicalValidUntil.Format("2006-01-02")

	if medicalExpiryDate < departureDate {
		http.Error(
			w,
			"Срок действия медицинского заключения пилота истёк",
			http.StatusUnprocessableEntity,
		)
		return
	}

}
