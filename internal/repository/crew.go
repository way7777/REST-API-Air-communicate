package repository

import (
	"aviamess/internal/model"
	"database/sql"
	"errors"
)

type CrewRepository struct {
	db DBTX
}

func NewCrewRepository(db DBTX) *CrewRepository {
	return &CrewRepository{db: db}
}

const assignmentColumns = `
	id, flight_id, pilot_id, role, status
`

func scanAssignment(row scanner) (model.CrewAssignment, error) {
	var a model.CrewAssignment

	err := row.Scan(
		&a.ID,
		&a.FlightID,
		&a.PilotID,
		&a.Role,
		&a.Status,
	)

	return a, err
}

func (r *CrewRepository) GetByID(id int) (
	model.CrewAssignment, bool, error,
) {
	a, err := scanAssignment(r.db.QueryRow(
		`SELECT `+assignmentColumns+`
		FROM crew_assignments WHERE id = $1`, id,
	))

	if errors.Is(err, sql.ErrNoRows) {
		return model.CrewAssignment{}, false, nil
	}

	return a, err == nil, err
}

func (r *CrewRepository) list(
	query string,
	id int,
) ([]model.CrewAssignment, error) {
	rows, err := r.db.Query(query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []model.CrewAssignment{}

	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, a)
	}

	return result, rows.Err()
}

func (r *CrewRepository) GetByFlight(
	id int,
) ([]model.CrewAssignment, error) {
	return r.list(
		`SELECT `+assignmentColumns+`
		FROM crew_assignments
		WHERE flight_id = $1 AND status = 'active'
		ORDER BY id`, id,
	)
}

func (r *CrewRepository) GetByPilot(
	id int,
) ([]model.CrewAssignment, error) {
	return r.list(
		`SELECT `+assignmentColumns+`
		FROM crew_assignments
		WHERE pilot_id = $1 AND status = 'active'
		ORDER BY id`, id,
	)
}

func (r *CrewRepository) Create(
	a model.CrewAssignment,
) (model.CrewAssignment, error) {
	return scanAssignment(r.db.QueryRow(
		`INSERT INTO crew_assignments (
			flight_id, pilot_id, role, status
		)
		VALUES ($1,$2,$3,$4)
		RETURNING `+assignmentColumns,
		a.FlightID, a.PilotID, a.Role, a.Status,
	))
}

func (r *CrewRepository) Delete(
	id int,
) (model.CrewAssignment, error) {
	return scanAssignment(r.db.QueryRow(
		`DELETE FROM crew_assignments
		WHERE id = $1 AND status = 'active'
		RETURNING `+assignmentColumns,
		id,
	))
}

func (r *CrewRepository) UpdateRole(
	id int, role string,
) (model.CrewAssignment, error) {
	return scanAssignment(r.db.QueryRow(
		`UPDATE crew_assignments SET role = $2
		WHERE id = $1 AND status = 'active'
		RETURNING `+assignmentColumns,
		id, role,
	))
}

func (r *CrewRepository) ReplacePilot(
	id, pilotID int,
) (model.CrewAssignment, error) {
	return scanAssignment(r.db.QueryRow(
		`UPDATE crew_assignments SET pilot_id = $2
		WHERE id = $1 AND status = 'active'
		RETURNING `+assignmentColumns,
		id, pilotID,
	))
}
