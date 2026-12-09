package httpapi

import (
	"aviamess/internal/service"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGlobalErrorHandler(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
	}{
		{"invalid_flight", service.ErrInvalidFlight, 400},
		{"invalid_role", service.ErrInvalidCrewRole, 400},
		{"flight_not_found", service.ErrFlightNotFound, 404},
		{"pilot_not_found", service.ErrPilotNotFound, 404},
		{"assignment_not_found", service.ErrAssignmentNotFound, 404},
		{"duplicate_flight", service.ErrFlightAlreadyExists, 409},
		{"crew_conflict", service.ErrCrewConflict, 409},
		{"active_flight_assignments", service.ErrFlightHasActiveAssignments, 409},
		{"active_pilot_assignments", service.ErrPilotHasActiveAssignments, 409},
		{"cancel_conflict", service.ErrFlightCannotBeCancelled, 409},
		{"pilot_qualification", service.ErrPilotNotQualified, 422},
		{"invalid_schedule", service.ErrInvalidFlightSchedule, 422},
		{"missing_assignment_flight", service.ErrAssignmentFlightNotFound, 500},
		{"storage_error", service.ErrStorage, 500},
		{"unknown_error", errors.New("technical error"), 500},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := fmt.Errorf("test context: %w", tc.err)

			recorder := httptest.NewRecorder()
			handleError(recorder, err)

			if recorder.Code != tc.status {
				t.Fatalf(
					"expected status %d, got %d",
					tc.status, recorder.Code,
				)
			}

			if !strings.HasPrefix(
				recorder.Header().Get("Content-Type"),
				"application/json",
			) {
				t.Fatal("expected JSON response")
			}

			var response map[string]any

			if err := json.Unmarshal(
				recorder.Body.Bytes(),
				&response,
			); err != nil {
				t.Fatal(err)
			}

			message, ok := response["message"].(string)

			if !ok || message == "" || len(response) != 1 {
				t.Fatalf("invalid ApiError: %v", response)
			}

			if tc.status == http.StatusInternalServerError {
				if strings.Contains(message, "test context") ||
					strings.Contains(message, tc.err.Error()) {
					t.Fatal("internal error details exposed")
				}
			} else if message != err.Error() {
				t.Fatal("original error message was lost")
			}
		})
	}
}
