package crew

import (
	"aviamess/internal/flight"
	"aviamess/internal/pilot"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func CreateAssignment(w http.ResponseWriter, r *http.Request) {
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

	if selectedFlight.Status != "planned" {
		http.Error(
			w,
			"Назначение пилота возможно только на запланированный рейс",
			http.StatusConflict,
		)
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

	switch request.Role {
	case "captain":
		if selectedPilot.LicenseType != "ATPL" {
			http.Error(
				w,
				"Для назначения КВС требуется свидетельство ATPL",
				http.StatusUnprocessableEntity,
			)
			return
		}

	case "first_officer":
		if selectedPilot.LicenseType != "CPL" &&
			selectedPilot.LicenseType != "ATPL" {
			http.Error(
				w,
				"Для назначения второго пилота требуется CPL или ATPL",
				http.StatusUnprocessableEntity,
			)
			return
		}
	}

	for _, assignment := range Assignments {
		if assignment.FlightID != flightID || assignment.Status != "active" {
			continue
		}

		if assignment.PilotID == request.PilotID {
			http.Error(
				w,
				"Пилот уже назначен на данный рейс",
				http.StatusConflict,
			)
			return
		}

		if assignment.Role == request.Role {
			http.Error(
				w,
				"Указанная роль в экипаже уже занята",
				http.StatusConflict,
			)
			return
		}
	}

	arrivalTime, err := time.Parse(
		time.RFC3339,
		selectedFlight.ArrivalTime,
	)
	if err != nil || !arrivalTime.After(departureTime) {
		http.Error(
			w,
			"Некорректное расписание авиарейса",
			http.StatusUnprocessableEntity,
		)
		return
	}

	for _, assignment := range Assignments {
		if assignment.PilotID != request.PilotID ||
			assignment.Status != "active" {
			continue
		}

		for _, otherFlight := range flight.Flights {
			if otherFlight.ID != assignment.FlightID {
				continue
			}

			if otherFlight.Status != "planned" {
				break
			}

			otherDeparture, err1 := time.Parse(
				time.RFC3339,
				otherFlight.DepartureTime,
			)

			otherArrival, err2 := time.Parse(
				time.RFC3339,
				otherFlight.ArrivalTime,
			)

			if err1 != nil || err2 != nil {
				http.Error(
					w,
					"Некорректное расписание другого рейса",
					http.StatusUnprocessableEntity,
				)
				return
			}

			if departureTime.Before(otherArrival) &&
				otherDeparture.Before(arrivalTime) {
				http.Error(
					w,
					"Пилот уже назначен на пересекающийся рейс",
					http.StatusConflict,
				)
				return
			}

			break
		}
	}

	newID := 1

	for _, assignment := range Assignments {
		if assignment.ID >= newID {
			newID = assignment.ID + 1
		}
	}

	newAssignment := CrewAssignment{
		ID:       newID,
		FlightID: flightID,
		PilotID:  request.PilotID,
		Role:     request.Role,
		Status:   "active",
	}

	Assignments = append(Assignments, newAssignment)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(newAssignment)
}

func GetPilotFlights(w http.ResponseWriter, r *http.Request) {
	pilotID, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || pilotID <= 0 {
		http.Error(w, "Некорректный ID пилота", http.StatusBadRequest)
		return
	}

	pilotExists := false

	for _, p := range pilot.Pilots {
		if p.ID == pilotID {
			pilotExists = true
			break
		}
	}

	if !pilotExists {
		http.Error(w, "Пилот не найден", http.StatusNotFound)
		return
	}

	result := []PilotFlightResponse{}

	for _, assignment := range Assignments {

		if assignment.PilotID != pilotID || assignment.Status != "active" {
			continue
		}

		for _, f := range flight.Flights {
			if f.ID != assignment.FlightID {
				continue
			}

			pilotFlight := PilotFlightResponse{
				FlightID:         f.ID,
				FlightNumber:     f.FlightNumber,
				DepartureAirport: f.DepartureAirport,
				ArrivalAirport:   f.ArrivalAirport,
				DepartureTime:    f.DepartureTime,
				ArrivalTime:      f.ArrivalTime,
				AircraftType:     f.AircraftType,
				FlightStatus:     f.Status,
				CrewRole:         assignment.Role,
			}

			result = append(result, pilotFlight)
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
