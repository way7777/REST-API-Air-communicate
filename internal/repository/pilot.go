package repository

import (
	"aviamess/internal/model"
	"database/sql"
	"errors"
	"time"
)

type PilotRepository struct {
	db DBTX
}

func NewPilotRepository(db DBTX) *PilotRepository {
	return &PilotRepository{db: db}
}

const pilotColumns = `
	id, full_name, email, license_type,
	license_valid_until, medical_valid_until,
	english_level, english_valid_until
`

func scanPilot(row scanner) (model.Pilot, error) {
	var p model.Pilot
	var license, medical, english sql.NullTime

	err := row.Scan(
		&p.ID,
		&p.FullName,
		&p.Email,
		&p.LicenseType,
		&license,
		&medical,
		&p.EnglishLevel,
		&english,
	)
	if err != nil {
		return model.Pilot{}, err
	}

	p.LicenseValidUntil = license.Time
	p.MedicalValidUntil = medical.Time
	p.EnglishValidUntil = english.Time

	return p, nil
}

func (r *PilotRepository) loadDetails(p *model.Pilot) error {
	p.AircraftRatings = []string{}
	p.QualificationRatings = []model.QualificationRating{}
	p.UnavailabilityPeriods = []model.UnavailabilityPeriod{}

	rows, err := r.db.Query(
		`SELECT aircraft_type, valid_from, valid_until
		FROM qualification_ratings
		WHERE pilot_id = $1 ORDER BY id`,
		p.ID,
	)
	if err != nil {
		return err
	}

	seen := map[string]bool{}

	for rows.Next() {
		var q model.QualificationRating
		var start, valid sql.NullTime

		if err := rows.Scan(&q.AircraftType, &start, &valid); err != nil {
			rows.Close()
			return err
		}

		q.ValidFrom = start.Time
		q.ValidUntil = valid.Time

		p.QualificationRatings = append(
			p.QualificationRatings, q,
		)

		if !seen[q.AircraftType] {
			p.AircraftRatings = append(
				p.AircraftRatings, q.AircraftType,
			)
			seen[q.AircraftType] = true
		}
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}

	rows, err = r.db.Query(
		`SELECT start_time, end_time, reason
		FROM unavailability_periods
		WHERE pilot_id = $1 ORDER BY id`,
		p.ID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var period model.UnavailabilityPeriod

		if err := rows.Scan(
			&period.Start,
			&period.End,
			&period.Reason,
		); err != nil {
			return err
		}

		period.Start = period.Start.UTC()
		period.End = period.End.UTC()

		p.UnavailabilityPeriods = append(
			p.UnavailabilityPeriods, period,
		)
	}

	return rows.Err()
}

func (r *PilotRepository) GetByID(id int) (model.Pilot, bool, error) {
	p, err := scanPilot(r.db.QueryRow(
		`SELECT `+pilotColumns+`
		FROM pilots WHERE id = $1`, id,
	))

	if errors.Is(err, sql.ErrNoRows) {
		return model.Pilot{}, false, nil
	}
	if err != nil {
		return model.Pilot{}, false, err
	}

	if err := r.loadDetails(&p); err != nil {
		return model.Pilot{}, false, err
	}

	return p, true, nil
}

func (r *PilotRepository) GetAll() ([]model.Pilot, error) {
	rows, err := r.db.Query(
		`SELECT ` + pilotColumns + ` FROM pilots ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}

	result := []model.Pilot{}

	for rows.Next() {
		p, err := scanPilot(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		result = append(result, p)
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}

	for i := range result {
		if err := r.loadDetails(&result[i]); err != nil {
			return nil, err
		}
	}

	return result, nil
}

func (r *PilotRepository) Delete(id int) error {
	var deletedID int

	return r.db.QueryRow(
		`DELETE FROM pilots WHERE id = $1 RETURNING id`,
		id,
	).Scan(&deletedID)
}

// Карточка, допуски и периоды сохраняются вместе.
func (r *PilotRepository) Save(p model.Pilot, ratings, periods bool) (model.Pilot, error) {
	var saved model.Pilot
	err := atomicWrite(r.db, func(db DBTX) error {
		args := []any{p.FullName, p.Email, p.LicenseType, p.LicenseValidUntil, p.MedicalValidUntil, p.EnglishLevel, nullableDate(p.EnglishValidUntil)}
		q := `INSERT INTO pilots(full_name,email,license_type,license_valid_until,
 medical_valid_until,english_level,english_valid_until)
 VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`
		if p.ID != 0 {
			q = `UPDATE pilots SET full_name=$1,email=$2,license_type=$3,license_valid_until=$4,
 medical_valid_until=$5,english_level=$6,english_valid_until=$7 WHERE id=$8 RETURNING id`
			args = append(args, p.ID)
		}
		if err := db.QueryRow(q, args...).Scan(&p.ID); err != nil {
			return err
		}
		if ratings {
			if _, err := db.Exec("DELETE FROM qualification_ratings WHERE pilot_id=$1", p.ID); err != nil {
				return err
			}
			for _, v := range p.QualificationRatings {
				if _, err := db.Exec("INSERT INTO qualification_ratings(pilot_id,aircraft_type,valid_from,valid_until) VALUES ($1,$2,$3,$4)", p.ID, v.AircraftType, v.ValidFrom, v.ValidUntil); err != nil {
					return err
				}
			}
		}
		if periods {
			if _, err := db.Exec("DELETE FROM unavailability_periods WHERE pilot_id=$1", p.ID); err != nil {
				return err
			}
			for _, v := range p.UnavailabilityPeriods {
				if _, err := db.Exec("INSERT INTO unavailability_periods(pilot_id,start_time,end_time,reason) VALUES ($1,$2,$3,$4)", p.ID, v.Start, v.End, v.Reason); err != nil {
					return err
				}
			}
		}
		var err error
		saved, _, err = NewPilotRepository(db).GetByID(p.ID)
		return err
	})
	return saved, err
}
func nullableDate(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}
