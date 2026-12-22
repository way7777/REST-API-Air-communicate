package httpapi

import (
	"aviamess/internal/mapper"
	"aviamess/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
)

type PilotHandler struct {
	service     service.PilotService
	crewService service.CrewService
}

func NewPilotHandler(
	pilotService service.PilotService,
	crewService service.CrewService,
) *PilotHandler {
	return &PilotHandler{
		service:     pilotService,
		crewService: crewService,
	}
}

func (h *PilotHandler) GetPilotByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeBadRequest(w, invalidIDMessage("пилота", r.PathValue("id")))
		return
	}

	selectedPilot, found, err := h.service.GetByID(id)
	if err != nil {
		handleError(w, err)
		return
	}

	if !found {
		writeNotFound(w, "Пилот с идентификатором "+strconv.Itoa(id)+" не найден.")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(
		mapper.ToPilotResponse(selectedPilot),
	)
}

func (h *PilotHandler) DeletePilot(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeBadRequest(w, invalidIDMessage("пилота", r.PathValue("id")))
		return
	}

	err = h.service.Delete(
		id,
		h.crewService.HasActivePilotAssignments,
	)

	if err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
