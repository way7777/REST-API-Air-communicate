package httpapi

import (
	"aviamess/internal/repository/memory"
	"aviamess/internal/service"
)

type testFlightService struct {
	*service.FlightServiceImpl
	store *memory.FlightRepository
}
type testPilotService struct {
	*service.PilotServiceImpl
	store *memory.PilotRepository
}

func newTestFlightService() *testFlightService {
	r := memory.NewFlightRepository()
	return &testFlightService{service.NewFlightService(r), r}
}
func newTestPilotService() *testPilotService {
	r := memory.NewPilotRepository()
	return &testPilotService{service.NewPilotService(r), r}
}
func newTestCrewService(f *testFlightService, p *testPilotService, n service.CrewNotifier) *service.CrewServiceImpl {
	p.store.Crew = f.store.Crew
	return service.NewCrewService(f, p, n, f.store.Crew)
}

// Any unexpected storage error in a unit test must fail the test, not look like missing data.
func mustValue[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
func mustFound[T any](value T, found bool, err error) (T, bool) {
	if err != nil {
		panic(err)
	}
	return value, found
}
