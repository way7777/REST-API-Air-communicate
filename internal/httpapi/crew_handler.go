package httpapi

import (
	"aviamess/internal/crew"
	"aviamess/internal/mapper"
	"aviamess/internal/service"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type CrewHandler struct {
	service service.CrewService
}

func NewCrewHandler(s service.CrewService) *CrewHandler {
	return &CrewHandler{
		service: s,
	}
}

func (h *CrewHandler) CreateAssignment(w http.ResponseWriter, r *http.Request) {
	flightID, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || flightID <= 0 {
		http.Error(w, "Некорректный ID рейса", http.StatusBadRequest)
		return
	}

	var request crew.CreateCrewAssignmentRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	if request.PilotID <= 0 {
		http.Error(w, "Некорректный ID пилота", http.StatusBadRequest)
		return
	}

	newAssignment, err := h.service.CreateAssignment(
		flightID,
		request.PilotID,
		request.Role,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrFlightNotFound),
			errors.Is(err, service.ErrPilotNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)

		case errors.Is(err, service.ErrInvalidCrewRole):
			http.Error(w, err.Error(), http.StatusBadRequest)

		case errors.Is(err, service.ErrCrewConflict):
			http.Error(w, err.Error(), http.StatusConflict)

		case errors.Is(err, service.ErrPilotNotQualified):
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)

		case errors.Is(err, service.ErrInvalidFlightSchedule):
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)

		default:
			log.Printf("Ошибка создания назначения или отправки уведомления: %v", err)
			http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(mapper.ToCrewAssignmentResponse(newAssignment))
}

func (h *CrewHandler) GetPilotFlights(w http.ResponseWriter, r *http.Request) {
	pilotID, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || pilotID <= 0 {
		http.Error(w, "Некорректный ID пилота", http.StatusBadRequest)
		return
	}

	flights, err := h.service.GetPilotFlights(pilotID)

	if err != nil {
		if errors.Is(err, service.ErrPilotNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	result := make([]crew.PilotFlightResponse, 0, len(flights))

	for _, pf := range flights {
		result = append(
			result,
			mapper.ToPilotFlightResponse(pf.Flight, pf.Role),
		)
	}

	json.NewEncoder(w).Encode(result)
}

func (h *CrewHandler) DeleteAssignment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID назначения", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteAssignment(id)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrAssignmentNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)

		default:
			http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CrewHandler) UpdateAssignmentRole(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID назначения", http.StatusBadRequest)
		return
	}

	var request struct {
		Role string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	updated, err := h.service.UpdateAssignmentRole(id, request.Role)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrAssignmentNotFound),
			errors.Is(err, service.ErrFlightNotFound),
			errors.Is(err, service.ErrPilotNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)

		case errors.Is(err, service.ErrInvalidCrewRole):
			http.Error(w, err.Error(), http.StatusBadRequest)

		case errors.Is(err, service.ErrCrewConflict):
			http.Error(w, err.Error(), http.StatusConflict)

		case errors.Is(err, service.ErrPilotNotQualified):
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)

		default:
			http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(mapper.ToCrewAssignmentResponse(updated))
}

func (h *CrewHandler) GetFlightCrew(
	w http.ResponseWriter,
	r *http.Request,
) {
	flightID, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || flightID <= 0 {
		http.Error(
			w,
			"Некорректный ID рейса",
			http.StatusBadRequest,
		)
		return
	}

	assignments, err := h.service.GetFlightCrew(flightID)

	if err != nil {
		if errors.Is(err, service.ErrFlightNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(
			w,
			"Внутренняя ошибка сервера",
			http.StatusInternalServerError,
		)
		return
	}

	result := make(
		[]crew.CrewAssignment,
		0,
		len(assignments),
	)

	for _, assignment := range assignments {
		result = append(
			result,
			mapper.ToCrewAssignmentResponse(assignment),
		)
	}

	response := crew.FlightCrewResponse{
		FlightID:    flightID,
		Ready:       h.service.IsCrewReady(flightID),
		Assignments: result,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)
}

func (h *CrewHandler) ReplacePilot(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		http.Error(
			w,
			"Некорректный ID назначения",
			http.StatusBadRequest,
		)
		return
	}

	var request crew.ReplacePilotRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(
			w,
			"Некорректный JSON",
			http.StatusBadRequest,
		)
		return
	}

	if request.PilotID <= 0 {
		http.Error(
			w,
			"Некорректный ID пилота",
			http.StatusBadRequest,
		)
		return
	}

	updated, err := h.service.ReplacePilot(
		id,
		request.PilotID,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrAssignmentNotFound),
			errors.Is(err, service.ErrFlightNotFound),
			errors.Is(err, service.ErrPilotNotFound):

			http.Error(w, err.Error(), http.StatusNotFound)

		case errors.Is(err, service.ErrCrewConflict):

			http.Error(w, err.Error(), http.StatusConflict)

		case errors.Is(err, service.ErrPilotNotQualified),
			errors.Is(err, service.ErrInvalidFlightSchedule):

			http.Error(
				w,
				err.Error(),
				http.StatusUnprocessableEntity,
			)

		default:
			log.Printf("Ошибка замены пилота: %v", err)

			http.Error(
				w,
				"Внутренняя ошибка сервера",
				http.StatusInternalServerError,
			)
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(
		mapper.ToCrewAssignmentResponse(updated),
	)
}
