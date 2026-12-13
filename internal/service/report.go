package service

import (
	"aviamess/internal/model"
	"bytes"
	"strconv"
	"strings"
	"time"
)

const (
	Admin = "ADMIN"
	Pilot = "PILOT"
)

type Principal struct {
	Username string
	Role     string
	PilotID  int
}

type FlightReader interface {
	GetAll(status string) ([]model.Flight, error)
}

// Только администратор имеет право видеть реестр всех рейсов.
func FlightReport(user Principal, status string, source FlightReader) ([]byte, error) {
	if user.Role != Admin {
		return nil, ErrForbidden
	}
	switch status {
	case "planned", "cancelled", "completed":
	default:
		return nil, newContextError(ErrInvalidInput, "Задайте status: planned, cancelled или completed.")
	}
	flights, err := source.GetAll(status)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteString("id,flightNumber,departureAirport,arrivalAirport,departureTime,arrivalTime,aircraftType,status\r\n")
	for _, f := range flights {
		buf.WriteString(strconv.Itoa(f.ID))
		for _, cell := range []string{f.FlightNumber, f.DepartureAirport, f.ArrivalAirport, f.DepartureTime.Format(time.RFC3339), f.ArrivalTime.Format(time.RFC3339), f.AircraftType, f.Status} {
			buf.WriteByte(',')
			buf.WriteString(csvCell(cell))
		}
		buf.WriteString("\r\n")
	}
	return buf.Bytes(), nil
}

func csvCell(value string) string {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) > 0 && strings.ContainsAny(trimmed[:1], "=+-@") {
		value = "'" + value
	}
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}
