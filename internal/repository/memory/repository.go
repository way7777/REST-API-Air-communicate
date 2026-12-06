// Package memory contains test doubles for unit tests. The server uses PostgreSQL.
package memory

import (
	"aviamess/internal/model"
	"database/sql"
	"time"
)

type FlightRepository struct {
	Flights []model.Flight
	nextID  int
	Crew    *CrewRepository
}

func NewFlightRepository() *FlightRepository {
	msk := time.FixedZone("MSK", 3*60*60)

	return &FlightRepository{
		nextID: 4,
		Crew:   &CrewRepository{nextID: 1},
		Flights: []model.Flight{
			{
				ID:               1,
				FlightNumber:     "SU-101",
				DepartureAirport: "SVO",
				ArrivalAirport:   "KZN",
				DepartureTime:    time.Date(2026, 11, 15, 10, 0, 0, 0, msk),
				ArrivalTime:      time.Date(2026, 11, 15, 11, 30, 0, 0, msk),
				AircraftType:     "Airbus A320",
				Status:           "planned",
			},
			{
				ID:               2,
				FlightNumber:     "SU-205",
				DepartureAirport: "SVO",
				ArrivalAirport:   "AER",
				DepartureTime:    time.Date(2026, 11, 16, 9, 0, 0, 0, msk),
				ArrivalTime:      time.Date(2026, 11, 16, 11, 30, 0, 0, msk),
				AircraftType:     "Boeing 737",
				Status:           "planned",
			},
			{
				ID:               3,
				FlightNumber:     "SU-310",
				DepartureAirport: "LED",
				ArrivalAirport:   "DME",
				DepartureTime:    time.Date(2026, 11, 17, 14, 0, 0, 0, msk),
				ArrivalTime:      time.Date(2026, 11, 17, 15, 30, 0, 0, msk),
				AircraftType:     "Airbus A320",
				Status:           "cancelled",
			},
		},
	}
}

func (r *FlightRepository) GetAll(status string) ([]model.Flight, error) {
	result := []model.Flight{}
	for _, f := range r.Flights {
		if status == "" || f.Status == status {
			result = append(result, f)
		}
	}
	return result, nil
}
func (r *FlightRepository) GetByID(id int) (model.Flight, bool, error) {
	for _, f := range r.Flights {
		if f.ID == id {
			return f, true, nil
		}
	}
	return model.Flight{}, false, nil
}
func (r *FlightRepository) FindDuplicate(number string, dep time.Time) (model.Flight, bool, error) {
	for _, f := range r.Flights {
		if f.FlightNumber == number && f.DepartureTime.Equal(dep) {
			return f, true, nil
		}
	}
	return model.Flight{}, false, nil
}
func (r *FlightRepository) Create(f model.Flight) (model.Flight, error) {
	f.ID = r.nextID
	r.nextID++
	r.Flights = append(r.Flights, f)
	return f, nil
}
func (r *FlightRepository) Delete(id int) error {
	for i, f := range r.Flights {
		if f.ID == id {
			r.Flights = append(r.Flights[:i], r.Flights[i+1:]...)
			r.Crew.remove(func(a model.CrewAssignment) bool { return a.FlightID == id })
			return nil
		}
	}
	return sql.ErrNoRows
}
func (r *FlightRepository) Cancel(id int) (model.Flight, []model.CrewAssignment, error) {
	for i, f := range r.Flights {
		if f.ID == id && f.Status == "planned" {
			r.Flights[i].Status = "cancelled"
			changed := []model.CrewAssignment{}
			for j, a := range r.Crew.Assignments {
				if a.FlightID == id && a.Status == "active" {
					r.Crew.Assignments[j].Status = "cancelled"
					changed = append(changed, r.Crew.Assignments[j])
				}
			}
			return r.Flights[i], changed, nil
		}
	}
	return model.Flight{}, nil, sql.ErrNoRows
}

type PilotRepository struct {
	Pilots []model.Pilot
	Crew   *CrewRepository
}

func NewPilotRepository() *PilotRepository {
	validUntil := time.Date(
		2027, 12, 31, 0, 0, 0, 0, time.UTC,
	)

	return &PilotRepository{
		Pilots: []model.Pilot{
			{
				ID:                1,
				FullName:          "Иванов Иван Иванович",
				Email:             "ivanov@example.com",
				LicenseType:       "ATPL",
				LicenseValidUntil: validUntil,
				AircraftRatings:   []string{"Airbus A320", "Boeing 737"},
				QualificationRatings: []model.QualificationRating{
					{
						AircraftType: "Airbus A320",
						ValidUntil:   validUntil,
					},
					{
						AircraftType: "Boeing 737",
						ValidUntil:   validUntil,
					},
				},
				MedicalValidUntil: validUntil,
				EnglishLevel:      4,
				EnglishValidUntil: validUntil,
			},
			{
				ID:                2,
				FullName:          "Петров Пётр Петрович",
				Email:             "petrov@example.com",
				LicenseType:       "CPL",
				LicenseValidUntil: validUntil,
				AircraftRatings:   []string{"Airbus A320"},
				QualificationRatings: []model.QualificationRating{
					{
						AircraftType: "Airbus A320",
						ValidUntil:   validUntil,
					},
				},
				MedicalValidUntil: time.Date(
					2027, 6, 30, 0, 0, 0, 0, time.UTC,
				),
				EnglishLevel:      4,
				EnglishValidUntil: validUntil,
			},
			{
				ID:                3,
				FullName:          "Сидоров Алексей Сергеевич",
				Email:             "sidorov@example.com",
				LicenseType:       "ATPL",
				LicenseValidUntil: validUntil,
				AircraftRatings:   []string{"Boeing 737"},
				QualificationRatings: []model.QualificationRating{
					{
						AircraftType: "Boeing 737",
						ValidUntil:   validUntil,
					},
				},
				MedicalValidUntil: time.Date(
					2026, 10, 1, 0, 0, 0, 0, time.UTC,
				),
				EnglishLevel:      3,
				EnglishValidUntil: validUntil,
			},
			{
				ID:                4,
				FullName:          "Смирнов Андрей Викторович",
				Email:             "smirnov@example.com",
				LicenseType:       "ATPL",
				LicenseValidUntil: validUntil,
				AircraftRatings:   []string{"Airbus A320"},
				QualificationRatings: []model.QualificationRating{
					{
						AircraftType: "Airbus A320",
						ValidUntil:   validUntil,
					},
				},
				MedicalValidUntil: validUntil,
				EnglishLevel:      4,
				EnglishValidUntil: validUntil,
				UnavailabilityPeriods: []model.UnavailabilityPeriod{
					{
						Start: time.Date(
							2026, 12, 10, 0, 0, 0, 0, time.UTC,
						),
						End: time.Date(
							2026, 12, 20, 0, 0, 0, 0, time.UTC,
						),
						Reason: "Отпуск",
					},
				},
			},
		},
	}
}

// copyPilot создаёт копию пилота вместе с его срезами.
func copyPilot(p model.Pilot) model.Pilot {
	p.AircraftRatings = append(
		[]string(nil),
		p.AircraftRatings...,
	)

	p.QualificationRatings = append(
		[]model.QualificationRating(nil),
		p.QualificationRatings...,
	)

	p.UnavailabilityPeriods = append(
		[]model.UnavailabilityPeriod(nil),
		p.UnavailabilityPeriods...,
	)

	return p
}

func (r *PilotRepository) GetAll() ([]model.Pilot, error) {
	result := make([]model.Pilot, 0, len(r.Pilots))
	for _, p := range r.Pilots {
		result = append(result, copyPilot(p))
	}
	return result, nil
}
func (r *PilotRepository) GetByID(id int) (model.Pilot, bool, error) {
	for _, p := range r.Pilots {
		if p.ID == id {
			return copyPilot(p), true, nil
		}
	}
	return model.Pilot{}, false, nil
}
func (r *PilotRepository) Delete(id int) error {
	for i, p := range r.Pilots {
		if p.ID == id {
			r.Pilots = append(r.Pilots[:i], r.Pilots[i+1:]...)
			if r.Crew != nil {
				r.Crew.remove(func(a model.CrewAssignment) bool { return a.PilotID == id })
			}
			return nil
		}
	}
	return sql.ErrNoRows
}

type CrewRepository struct {
	Assignments []model.CrewAssignment
	nextID      int
}

func (r *CrewRepository) GetByID(id int) (model.CrewAssignment, bool, error) {
	for _, a := range r.Assignments {
		if a.ID == id {
			return a, true, nil
		}
	}
	return model.CrewAssignment{}, false, nil
}
func (r *CrewRepository) GetByFlight(id int) ([]model.CrewAssignment, error) {
	result := []model.CrewAssignment{}
	for _, a := range r.Assignments {
		if a.FlightID == id && a.Status == "active" {
			result = append(result, a)
		}
	}
	return result, nil
}
func (r *CrewRepository) GetByPilot(id int) ([]model.CrewAssignment, error) {
	result := []model.CrewAssignment{}
	for _, a := range r.Assignments {
		if a.PilotID == id && a.Status == "active" {
			result = append(result, a)
		}
	}
	return result, nil
}
func (r *CrewRepository) Create(a model.CrewAssignment) (model.CrewAssignment, error) {
	a.ID = r.nextID
	r.nextID++
	r.Assignments = append(r.Assignments, a)
	return a, nil
}
func (r *CrewRepository) Delete(id int) (model.CrewAssignment, error) {
	for i, a := range r.Assignments {
		if a.ID == id {
			r.Assignments = append(r.Assignments[:i], r.Assignments[i+1:]...)
			return a, nil
		}
	}
	return model.CrewAssignment{}, sql.ErrNoRows
}
func (r *CrewRepository) UpdateRole(id int, role string) (model.CrewAssignment, error) {
	for i, a := range r.Assignments {
		if a.ID == id && a.Status == "active" {
			r.Assignments[i].Role = role
			return r.Assignments[i], nil
		}
	}
	return model.CrewAssignment{}, sql.ErrNoRows
}
func (r *CrewRepository) ReplacePilot(id, pilotID int) (model.CrewAssignment, error) {
	for i, a := range r.Assignments {
		if a.ID == id && a.Status == "active" {
			r.Assignments[i].PilotID = pilotID
			return r.Assignments[i], nil
		}
	}
	return model.CrewAssignment{}, sql.ErrNoRows
}
func (r *CrewRepository) remove(matches func(model.CrewAssignment) bool) {
	kept := []model.CrewAssignment{}
	for _, a := range r.Assignments {
		if !matches(a) {
			kept = append(kept, a)
		}
	}
	r.Assignments = kept
}
