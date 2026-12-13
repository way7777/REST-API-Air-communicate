package httpapi

import (
	"aviamess/internal/crew"
	"aviamess/internal/mapper"
	"aviamess/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
)

type CrewHandler struct {
	service service.CrewService
	pilots  service.PilotService
}

func NewCrewHandler(s service.CrewService) *CrewHandler {
	return &CrewHandler{
		service: s,
	}
}

func (h *CrewHandler) CreateAssignment(w http.ResponseWriter, r *http.Request) {
	flightID, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || flightID <= 0 {
		writeBadRequest(w, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	var request crew.CreateCrewAssignmentRequest

	if err := decode(r, &request); err != nil {
		writeJSONDecodeError(w, err)
		return
	}

	if request.PilotID <= 0 || request.PilotID > 2147483647 {
		writeBadRequest(w, invalidIDMessage("пилота (pilotId)", strconv.Itoa(request.PilotID)))
		return
	}

	newAssignment, err := h.service.CreateAssignment(
		flightID,
		request.PilotID,
		request.Role,
	)

	if err != nil {
		handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(mapper.ToCrewAssignmentResponse(newAssignment))
}

func (h *CrewHandler) GetPilotFlights(w http.ResponseWriter, r *http.Request) {
	pilotID, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || pilotID <= 0 {
		writeBadRequest(w, invalidIDMessage("пилота", r.PathValue("id")))
		return
	}

	flights, err := h.service.GetPilotFlights(pilotID)

	if err != nil {
		handleError(w, err)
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
		writeBadRequest(w, invalidIDMessage("назначения", r.PathValue("id")))
		return
	}

	err = h.service.DeleteAssignment(id)

	if err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CrewHandler) UpdateAssignmentRole(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeBadRequest(w, invalidIDMessage("назначения", r.PathValue("id")))
		return
	}

	var request struct {
		Role string `json:"role"`
	}

	if err := decode(r, &request); err != nil {
		writeJSONDecodeError(w, err)
		return
	}

	updated, err := h.service.UpdateAssignmentRole(id, request.Role)

	if err != nil {
		handleError(w, err)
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
		writeBadRequest(w, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	assignments, err := h.service.GetFlightCrew(flightID)

	if err != nil {
		handleError(w, err)
		return
	}

	result := make(
		[]crew.CrewAssignment,
		0,
		len(assignments),
	)

	for _, assignment := range assignments {
		row := mapper.ToCrewAssignmentResponse(assignment)
		if h.pilots != nil {
			p, found, err := h.pilots.GetByID(assignment.PilotID)
			if err != nil {
				handleError(w, err)
				return
			}
			if !found {
				writeInternalError(w, service.ErrPilotNotFound)
				return
			}
			row.FullName = p.FullName
		}
		result = append(result, row)
	}

	ready, err := h.service.IsCrewReady(flightID)
	if err != nil {
		handleError(w, err)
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
		writeBadRequest(w, invalidIDMessage("назначения", r.PathValue("id")))
		return
	}

	var request crew.ReplacePilotRequest

	if err := decode(r, &request); err != nil {
		writeJSONDecodeError(w, err)
		return
	}

	if request.PilotID <= 0 || request.PilotID > 2147483647 {
		writeBadRequest(w, invalidIDMessage("пилота (pilotId)", strconv.Itoa(request.PilotID)))
		return
	}

	updated, err := h.service.ReplacePilot(
		id,
		request.PilotID,
	)

	if err != nil {
		handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(
		mapper.ToCrewAssignmentResponse(updated),
	)
}
