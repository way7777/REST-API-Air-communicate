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
		http.Error(
			w,
			"Некорректный ID пилота",
			http.StatusBadRequest,
		)
		return
	}

	selectedPilot, found := h.service.GetByID(id)

	if !found {
		http.Error(
			w,
			"Пилот не найден",
			http.StatusNotFound,
		)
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
		http.Error(
			w,
			"Некорректный ID пилота",
			http.StatusBadRequest,
		)
		return
	}

	err = h.service.Delete(
		id,
		h.crewService.HasActivePilotAssignments,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrPilotNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)

		case errors.Is(err, service.ErrPilotHasActiveAssignments):
			http.Error(w, err.Error(), http.StatusConflict)

		default:
			http.Error(
				w,
				"Внутренняя ошибка сервера",
				http.StatusInternalServerError,
			)
		}

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
