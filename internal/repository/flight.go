package repository

import (
	"aviamess/internal/model"
	"database/sql"
	"errors"
	"time"
)

type FlightRepository struct {
	db *sql.DB
}

func NewFlightRepository(db *sql.DB) *FlightRepository {
	return &FlightRepository{db: db}
}

const flightColumns = `
	id, flight_number, departure_airport, arrival_airport,
	departure_time, arrival_time, departure_offset,
	arrival_offset, aircraft_type, status, is_international
`

func scanFlight(row scanner) (model.Flight, error) {
	var f model.Flight
	var depOffset, arrOffset int

	err := row.Scan(
		&f.ID,
		&f.FlightNumber,
		&f.DepartureAirport,
		&f.ArrivalAirport,
		&f.DepartureTime,
		&f.ArrivalTime,
		&depOffset,
		&arrOffset,
		&f.AircraftType,
		&f.Status,
		&f.IsInternational,
	)
	if err != nil {
		return model.Flight{}, err
	}

	f.DepartureTime = f.DepartureTime.In(
		time.FixedZone("", depOffset),
	)
	f.ArrivalTime = f.ArrivalTime.In(
		time.FixedZone("", arrOffset),
	)

	return f, nil
}

func (r *FlightRepository) GetAll(status string) ([]model.Flight, error) {
	rows, err := r.db.Query(
		`SELECT `+flightColumns+`
		FROM flights
		WHERE ($1 = '' OR status = $1)
		ORDER BY id`, status,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []model.Flight{}

	for rows.Next() {
		f, err := scanFlight(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, f)
	}

	return result, rows.Err()
}

func (r *FlightRepository) GetByID(id int) (model.Flight, bool, error) {
	f, err := scanFlight(r.db.QueryRow(
		`SELECT `+flightColumns+`
		FROM flights WHERE id = $1`, id,
	))

	if errors.Is(err, sql.ErrNoRows) {
		return model.Flight{}, false, nil
	}

	return f, err == nil, err
}

func (r *FlightRepository) FindDuplicate(
	number string,
	departure time.Time,
) (model.Flight, bool, error) {
	f, err := scanFlight(r.db.QueryRow(
		`SELECT `+flightColumns+`
		FROM flights
		WHERE flight_number = $1
		AND departure_time = $2`,
		number, departure,
	))

	if errors.Is(err, sql.ErrNoRows) {
		return model.Flight{}, false, nil
	}

	return f, err == nil, err
}

func (r *FlightRepository) Create(f model.Flight) (model.Flight, error) {
	_, depOffset := f.DepartureTime.Zone()
	_, arrOffset := f.ArrivalTime.Zone()

	return scanFlight(r.db.QueryRow(
		`INSERT INTO flights (
			flight_number, departure_airport,
			arrival_airport, departure_time,
			arrival_time, departure_offset,
			arrival_offset, aircraft_type,
			status, is_international
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING `+flightColumns,
		f.FlightNumber,
		f.DepartureAirport,
		f.ArrivalAirport,
		f.DepartureTime,
		f.ArrivalTime,
		depOffset,
		arrOffset,
		f.AircraftType,
		f.Status,
		f.IsInternational,
	))
}

func (r *FlightRepository) Delete(id int) error {
	var deletedID int

	return r.db.QueryRow(
		`DELETE FROM flights WHERE id = $1 RETURNING id`,
		id,
	).Scan(&deletedID)
}

// Отмена рейса и его назначений в одной транзакции.
func (r *FlightRepository) Cancel(
	id int,
) (model.Flight, []model.CrewAssignment, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return model.Flight{}, nil, err
	}
	defer tx.Rollback()

	f, err := scanFlight(tx.QueryRow(
		`UPDATE flights SET status = 'cancelled'
		WHERE id = $1 AND status = 'planned'
		RETURNING `+flightColumns,
		id,
	))
	if err != nil {
		return model.Flight{}, nil, err
	}

	rows, err := tx.Query(
		`UPDATE crew_assignments
		SET status = 'cancelled'
		WHERE flight_id = $1 AND status = 'active'
		RETURNING id, flight_id, pilot_id, role, status`,
		id,
	)
	if err != nil {
		return model.Flight{}, nil, err
	}

	assignments := []model.CrewAssignment{}

	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			rows.Close()
			return model.Flight{}, nil, err
		}
		assignments = append(assignments, a)
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return model.Flight{}, nil, err
	}

	if err := tx.Commit(); err != nil {
		return model.Flight{}, nil, err
	}

	return f, assignments, nil
}
