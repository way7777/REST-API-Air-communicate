package httpapi

import (
	"aviamess/internal/flight"
	"aviamess/internal/mapper"
	"aviamess/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type FlightHandler struct {
	service     service.FlightService
	crewService service.CrewService
}

func NewFlightHandler(flightService service.FlightService, crewService service.CrewService) *FlightHandler {
	return &FlightHandler{
		service:     flightService,
		crewService: crewService,
	}
}

func (h *FlightHandler) GetFlights(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	flights, err := h.service.GetAll(status)
	if err != nil {
		writeStorageError(w, err)
		return
	}

	result := make([]flight.FlightResponse, 0, len(flights))

	for _, f := range flights {
		result = append(result, mapper.ToFlightResponse(f))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(result)
}

func (h *FlightHandler) GetFlightByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	selectedFlight, found, err := h.service.GetByID(id)
	if err != nil {
		writeStorageError(w, err)
		return
	}

	if !found {
		writeError(w, http.StatusNotFound, "Авиарейс с идентификатором "+strconv.Itoa(id)+" не найден.")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(mapper.ToFlightResponse(selectedFlight))
}

func (h *FlightHandler) CreateFlight(w http.ResponseWriter, r *http.Request) {
	var request flight.CreateFlightRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONDecodeError(w, err)
		return
	}

	newFlight, err := mapper.ToFlightModel(request)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	createdFlight, err := h.service.Create(newFlight)

	if err != nil {
		if errors.Is(err, service.ErrStorage) {
			writeStorageError(w, err)
			return
		}
		if errors.Is(err, service.ErrFlightAlreadyExists) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}

		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := mapper.ToFlightResponse(createdFlight)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/api/flights/"+strconv.Itoa(createdFlight.ID))
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(response)
}

func (h *FlightHandler) DeleteFlight(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	err = h.service.Delete(id, h.crewService.HasActiveAssignments)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrFlightNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, service.ErrFlightHasActiveAssignments):
			writeError(w, http.StatusConflict, err.Error())

		default:
			writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *FlightHandler) CancelFlight(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	cancelledFlight, err := h.crewService.CancelFlight(id)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrFlightNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, service.ErrFlightCannotBeCancelled):
			writeError(w, http.StatusConflict, err.Error())

		default:
			writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(
		mapper.ToFlightResponse(cancelledFlight),
	)
}
