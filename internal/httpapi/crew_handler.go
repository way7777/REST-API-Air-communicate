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
		writeError(w, http.StatusBadRequest, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	var request crew.CreateCrewAssignmentRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONDecodeError(w, err)
		return
	}

	if request.PilotID <= 0 {
		writeError(w, http.StatusBadRequest, invalidIDMessage("пилота (pilotId)", strconv.Itoa(request.PilotID)))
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
			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, service.ErrInvalidCrewRole):
			writeError(w, http.StatusBadRequest, err.Error())

		case errors.Is(err, service.ErrCrewConflict):
			writeError(w, http.StatusConflict, err.Error())

		case errors.Is(err, service.ErrPilotNotQualified):
			writeError(w, http.StatusUnprocessableEntity, err.Error())

		case errors.Is(err, service.ErrInvalidFlightSchedule):
			writeError(w, http.StatusUnprocessableEntity, err.Error())

		default:
			log.Printf("Ошибка создания назначения или отправки уведомления: %v", err)
			writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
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
		writeError(w, http.StatusBadRequest, invalidIDMessage("пилота", r.PathValue("id")))
		return
	}

	flights, err := h.service.GetPilotFlights(pilotID)

	if err != nil {
		if errors.Is(err, service.ErrPilotNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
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
		writeError(w, http.StatusBadRequest, invalidIDMessage("назначения", r.PathValue("id")))
		return
	}

	err = h.service.DeleteAssignment(id)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrAssignmentNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		default:
			writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CrewHandler) UpdateAssignmentRole(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, invalidIDMessage("назначения", r.PathValue("id")))
		return
	}

	var request struct {
		Role string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONDecodeError(w, err)
		return
	}

	updated, err := h.service.UpdateAssignmentRole(id, request.Role)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrAssignmentNotFound),
			errors.Is(err, service.ErrFlightNotFound),
			errors.Is(err, service.ErrPilotNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, service.ErrInvalidCrewRole):
			writeError(w, http.StatusBadRequest, err.Error())

		case errors.Is(err, service.ErrCrewConflict):
			writeError(w, http.StatusConflict, err.Error())

		case errors.Is(err, service.ErrPilotNotQualified):
			writeError(w, http.StatusUnprocessableEntity, err.Error())

		default:
			writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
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
		writeError(w, http.StatusBadRequest, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	assignments, err := h.service.GetFlightCrew(flightID)

	if err != nil {
		if errors.Is(err, service.ErrFlightNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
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

	ready, err := h.service.IsCrewReady(flightID)
	if err != nil {
		writeStorageError(w, err)
		return
	}
	response := crew.FlightCrewResponse{
		FlightID:    flightID,
		Ready:       ready,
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
		writeError(w, http.StatusBadRequest, invalidIDMessage("назначения", r.PathValue("id")))
		return
	}

	var request crew.ReplacePilotRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONDecodeError(w, err)
		return
	}

	if request.PilotID <= 0 {
		writeError(w, http.StatusBadRequest, invalidIDMessage("пилота (pilotId)", strconv.Itoa(request.PilotID)))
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

			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, service.ErrCrewConflict):

			writeError(w, http.StatusConflict, err.Error())

		case errors.Is(err, service.ErrPilotNotQualified),
			errors.Is(err, service.ErrInvalidFlightSchedule):

			writeError(w, http.StatusUnprocessableEntity, err.Error())

		default:
			log.Printf("Ошибка замены пилота: %v", err)

			writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(
		mapper.ToCrewAssignmentResponse(updated),
	)
}
