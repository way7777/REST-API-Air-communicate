package httpapi

import (
	"aviamess/internal/flight"
	"aviamess/internal/mapper"
	"aviamess/internal/model"
	"aviamess/internal/pilot"
	"aviamess/internal/service"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"time"
)

// Один объект. Неизвестные поля и null не означают «оставить прежнее значение».
func decode(r *http.Request, target any) error {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	first := json.NewDecoder(bytes.NewReader(data))
	if err = first.Decode(&fields); err != nil {
		return err
	}
	if err = first.Decode(new(any)); err != io.EOF {
		return errors.New("требуется один объект")
	}

	if len(fields) == 0 {
		return errors.New("пустой объект")
	}
	for _, v := range fields {
		if string(v) == "null" {
			return errors.New("null")
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(target)
}

type pilotChanges struct {
	FullName          *string                               `json:"fullName"`
	Email             *string                               `json:"email"`
	LicenseType       *string                               `json:"licenseType"`
	LicenseValidUntil *string                               `json:"licenseValidUntil"`
	MedicalValidUntil *string                               `json:"medicalValidUntil"`
	EnglishLevel      *int                                  `json:"englishLevel"`
	EnglishValidUntil *string                               `json:"englishValidUntil"`
	Ratings           *[]pilot.QualificationRatingResponse  `json:"qualificationRatings"`
	Periods           *[]pilot.UnavailabilityPeriodResponse `json:"unavailabilityPeriods"`
}

func set[T any](field *T, value *T) {
	if value != nil {
		*field = *value
	}
}

func (c pilotChanges) apply(p *model.Pilot) error {
	set(&p.FullName, c.FullName)
	set(&p.Email, c.Email)
	set(&p.LicenseType, c.LicenseType)
	set(&p.EnglishLevel, c.EnglishLevel)
	dates := []struct {
		value *string
		dst   *time.Time
	}{
		{c.LicenseValidUntil, &p.LicenseValidUntil}, {c.MedicalValidUntil, &p.MedicalValidUntil}, {c.EnglishValidUntil, &p.EnglishValidUntil},
	}
	for _, v := range dates {
		if v.value == nil {
			continue
		}
		if *v.value == "" && v.dst == &p.EnglishValidUntil {
			*v.dst = time.Time{}
			continue
		}
		d, err := time.Parse(time.DateOnly, *v.value)
		if err != nil {
			return errors.New("Укажите даты документов в формате ГГГГ-ММ-ДД.")
		}
		*v.dst = d
	}
	if c.Ratings != nil {
		p.QualificationRatings = nil
		for _, q := range *c.Ratings {
			start, e1 := time.Parse(time.DateOnly, q.ValidFrom)
			end, e2 := time.Parse(time.DateOnly, q.ValidUntil)
			if e1 != nil || e2 != nil {
				return errors.New("Для каждого допуска укажите validFrom и validUntil в формате ГГГГ-ММ-ДД.")
			}
			p.QualificationRatings = append(p.QualificationRatings, model.QualificationRating{AircraftType: q.AircraftType, ValidFrom: start, ValidUntil: end})
		}
	}
	if c.Periods != nil {
		p.UnavailabilityPeriods = nil
		for _, v := range *c.Periods {
			start, e1 := time.Parse(time.RFC3339, v.Start)
			end, e2 := time.Parse(time.RFC3339, v.End)
			if e1 != nil || e2 != nil {
				return errors.New("Для периода недоступности укажите start и end в формате RFC 3339.")
			}
			p.UnavailabilityPeriods = append(p.UnavailabilityPeriods, model.UnavailabilityPeriod{Start: start, End: end, Reason: v.Reason})
		}
	}
	return nil
}

func jsonResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

type editHandler struct {
	editor  service.Editor
	pilots  service.PilotService
	flights service.FlightService
	crew    service.CrewService
}

func (h editHandler) list(w http.ResponseWriter, r *http.Request) {
	all, err := h.pilots.GetAll()
	if err != nil {
		handleError(w, err)
		return
	}
	result := make([]pilot.Pilot, 0, len(all))
	for _, p := range all {
		result = append(result, mapper.ToPilotResponse(p))
	}
	jsonResponse(w, 200, result)
}

func (h editHandler) save(w http.ResponseWriter, r *http.Request) {
	var p model.Pilot
	if r.Method == http.MethodPatch {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			writeBadRequest(w, invalidIDMessage("пилота", r.PathValue("id")))
			return
		}
		var found bool
		p, found, err = h.pilots.GetByID(id)
		if err != nil {
			handleError(w, err)
			return
		}
		if !found {
			handleError(w, service.ErrPilotNotFound)
			return
		}
	}
	var changes pilotChanges
	if err := decode(r, &changes); err != nil {
		writeJSONDecodeError(w, err)
		return
	}
	if err := changes.apply(&p); err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	saved, err := h.editor.SavePilot(p, changes.Ratings != nil, changes.Periods != nil)
	if err != nil {
		handleError(w, err)
		return
	}
	status := 200
	if r.Method == http.MethodPost {
		status = 201
		w.Header().Set("Location", "/api/pilots/"+strconv.Itoa(saved.ID))
	}
	jsonResponse(w, status, mapper.ToPilotResponse(saved))
}

type flightChanges struct {
	Number        *string `json:"flightNumber"`
	Departure     *string `json:"departureAirport"`
	Arrival       *string `json:"arrivalAirport"`
	Start         *string `json:"departureTime"`
	End           *string `json:"arrivalTime"`
	Aircraft      *string `json:"aircraftType"`
	International *bool   `json:"isInternational"`
	Status        *string `json:"status"`
}

func (h editHandler) changeFlight(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeBadRequest(w, invalidIDMessage("рейса", r.PathValue("id")))
		return
	}
	old, found, err := h.flights.GetByID(id)
	if err != nil {
		handleError(w, err)
		return
	}
	if !found {
		handleError(w, service.ErrFlightNotFound)
		return
	}
	var c flightChanges
	if err = decode(r, &c); err != nil {
		writeJSONDecodeError(w, err)
		return
	}
	var saved model.Flight
	if c.Status != nil {
		status := *c.Status
		c.Status = nil
		if c != (flightChanges{}) {
			writeBadRequest(w, "Измените статус отдельным запросом.")
			return
		}
		switch status {
		case "completed":
			saved, err = h.editor.Complete(old)
		case "cancelled":
			saved, err = h.crew.CancelFlight(id)
		default:
			writeBadRequest(w, "Допустимые конечные статусы: completed и cancelled.")
			return
		}
	} else {
		req := flight.CreateFlightRequest{FlightNumber: old.FlightNumber, DepartureAirport: old.DepartureAirport, ArrivalAirport: old.ArrivalAirport,
			DepartureTime: old.DepartureTime.Format(time.RFC3339Nano), ArrivalTime: old.ArrivalTime.Format(time.RFC3339Nano), AircraftType: old.AircraftType, IsInternational: old.IsInternational}
		set(&req.FlightNumber, c.Number)
		set(&req.DepartureAirport, c.Departure)
		set(&req.ArrivalAirport, c.Arrival)
		set(&req.DepartureTime, c.Start)
		set(&req.ArrivalTime, c.End)
		set(&req.AircraftType, c.Aircraft)
		set(&req.IsInternational, c.International)
		next, e := mapper.ToFlightModel(req)
		if e != nil {
			writeBadRequest(w, e.Error())
			return
		}
		saved, err = h.editor.UpdateFlight(old, next)
	}
	if err != nil {
		handleError(w, err)
		return
	}
	jsonResponse(w, 200, mapper.ToFlightResponse(saved))
}

func (h editHandler) report(w http.ResponseWriter, r *http.Request) {
	q, queryErr := url.ParseQuery(r.URL.RawQuery)
	if len(q) != 1 || len(q["status"]) != 1 || queryErr != nil {
		writeBadRequest(w, "Передайте один фильтр status.")
		return
	}
	data, err := service.FlightReport(current(r), q.Get("status"), h.flights)
	if err != nil {
		handleError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="flights.csv"`)
	w.Write(data)
}
