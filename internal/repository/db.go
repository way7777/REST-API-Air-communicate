package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("PostgreSQL недоступен: %w", err)
	}

	return db, nil
}

type scanner interface {
	Scan(...any) error
}

// DBTX позволяет всем DAO одного запроса использовать одну транзакцию.
type DBTX interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
	Exec(string, ...any) (sql.Result, error)
}

func atomicWrite(db DBTX, fn func(DBTX) error) error {
	if pool, ok := db.(*sql.DB); ok {
		tx, err := pool.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if err = fn(tx); err != nil {
			return err
		}
		return tx.Commit()
	}
	return fn(db)
}
