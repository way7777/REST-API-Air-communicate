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

	flights := h.service.GetAll(status)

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
		http.Error(w, "Некорректный ID рейса", http.StatusBadRequest)
		return
	}

	selectedFlight, found := h.service.GetByID(id)

	if !found {
		http.Error(w, "Рейс не найден", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(mapper.ToFlightResponse(selectedFlight))
}

func (h *FlightHandler) CreateFlight(w http.ResponseWriter, r *http.Request) {
	var request flight.CreateFlightRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	newFlight, err := mapper.ToFlightModel(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createdFlight, err := h.service.Create(newFlight)

	if err != nil {
		if errors.Is(err, service.ErrFlightAlreadyExists) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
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
		http.Error(w, "Некорректный ID рейса", http.StatusBadRequest)
		return
	}

	err = h.service.Delete(id, h.crewService.HasActiveAssignments)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrFlightNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)

		case errors.Is(err, service.ErrFlightHasActiveAssignments):
			http.Error(w, err.Error(), http.StatusConflict)

		default:
			http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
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
		http.Error(
			w,
			"Некорректный ID рейса",
			http.StatusBadRequest,
		)
		return
	}

	cancelledFlight, err := h.crewService.CancelFlight(id)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrFlightNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)

		case errors.Is(err, service.ErrFlightCannotBeCancelled):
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

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(
		mapper.ToFlightResponse(cancelledFlight),
	)
}
