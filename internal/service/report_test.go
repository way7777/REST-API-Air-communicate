package service

import (
	"aviamess/internal/model"
	"bytes"
	"encoding/csv"
	"errors"
	"testing"
)

type stubReport struct{ status string }

func (s *stubReport) GetAll(status string) ([]model.Flight, error) {
	s.status = status
	return []model.Flight{{ID: 1, FlightNumber: "Рейс, \"А\"", AircraftType: "  =1+1", Status: status}}, nil
}
func TestFlightReport(t *testing.T) {
	s := &stubReport{}
	if _, e := FlightReport(Principal{Role: Pilot}, "planned", s); !errors.Is(e, ErrForbidden) || s.status != "" {
		t.Fatal("Отказ должен предшествовать чтению")
	}
	if _, e := FlightReport(Principal{Role: Admin}, "unknown", s); !errors.Is(e, ErrInvalidInput) {
		t.Fatal(e)
	}
	data, e := FlightReport(Principal{Role: Admin}, "planned", s)
	if e != nil || s.status != "planned" || bytes.Count(data, []byte("\r\n")) != 2 {
		t.Fatalf("%v %q", e, data)
	}
	rows, e := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if e != nil || len(rows) != 2 || rows[1][1] != "Рейс, \"А\"" || rows[1][6] != "'  =1+1" || rows[1][7] != "planned" {
		t.Fatal(e, rows)
	}
	for _, x := range []string{"-1", "+1", "@1", "  =1", "\t+1"} {
		if csvCell(x)[1] != '\'' {
			t.Fatal(x)
		}
	}
}
