package httpapi

import (
	"aviamess/internal/flight"
	"aviamess/internal/mapper"
	"aviamess/internal/service"
	"encoding/json"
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
		handleError(w, err)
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
		writeBadRequest(w, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	selectedFlight, found, err := h.service.GetByID(id)
	if err != nil {
		handleError(w, err)
		return
	}

	if !found {
		writeNotFound(w, "Авиарейс с идентификатором "+strconv.Itoa(id)+" не найден.")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(mapper.ToFlightResponse(selectedFlight))
}

func (h *FlightHandler) CreateFlight(w http.ResponseWriter, r *http.Request) {
	var request struct {
		flight.CreateFlightRequest
		International *bool `json:"isInternational"`
	}

	if err := decode(r, &request); err != nil {
		writeJSONDecodeError(w, err)
		return
	}

	if request.International == nil {
		writeBadRequest(w, "Укажите isInternational (true или false).")
		return
	}
	request.IsInternational = *request.International
	newFlight, err := mapper.ToFlightModel(request.CreateFlightRequest)
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	createdFlight, err := h.service.Create(newFlight)

	if err != nil {
		handleError(w, err)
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
		writeBadRequest(w, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	err = h.service.Delete(id, h.crewService.HasActiveAssignments)

	if err != nil {
		handleError(w, err)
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
		writeBadRequest(w, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}

	cancelledFlight, err := h.crewService.CancelFlight(id)

	if err != nil {
		handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(
		mapper.ToFlightResponse(cancelledFlight),
	)
}
