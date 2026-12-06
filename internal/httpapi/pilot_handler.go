package httpapi

import (
	"aviamess/internal/mapper"
	"aviamess/internal/service"
	"encoding/json"
	"errors"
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
		writeError(w, http.StatusBadRequest, invalidIDMessage("пилота", r.PathValue("id")))
		return
	}

	selectedPilot, found, err := h.service.GetByID(id)
	if err != nil {
		writeStorageError(w, err)
		return
	}

	if !found {
		writeError(w, http.StatusNotFound, "Пилот с идентификатором "+strconv.Itoa(id)+" не найден.")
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
		writeError(w, http.StatusBadRequest, invalidIDMessage("пилота", r.PathValue("id")))
		return
	}

	err = h.service.Delete(
		id,
		h.crewService.HasActivePilotAssignments,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrPilotNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, service.ErrPilotHasActiveAssignments):
			writeError(w, http.StatusConflict, err.Error())

		default:
			writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
		}

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
