package httpapi

import (
	"aviamess/internal/model"
	"aviamess/internal/repository"
	"aviamess/internal/service"
	"bytes"
	"database/sql"
	"io"
	"log"
	"net/http"
	"strconv"
)

type handlers struct {
	flight *FlightHandler
	crew   *CrewHandler
	pilot  *PilotHandler
	edit   editHandler
}

type route func(handlers) http.HandlerFunc

// Права закреплены за тем же шаблоном, что и обработчик.
// Незарегистрированные операции закрыты для обеих ролей.
func NewRouter(db *sql.DB, auth *Security, notify service.CrewNotifier, spec []byte, swagger string) http.Handler {
	pub := http.NewServeMux()
	pub.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		w.Write(spec)
	})
	pub.HandleFunc("GET /swagger/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, swagger)
	})
	api := http.NewServeMux()
	api.HandleFunc("GET /api/me", profile)
	api.HandleFunc("GET /api/csrf", auth.csrf)
	register := func(pattern string, right permission, selectHandler route) {
		api.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			serveData(w, r, db, notify, right, selectHandler)
		})
	}
	register("GET /api/flights", adminOnly, func(h handlers) http.HandlerFunc { return h.flight.GetFlights })
	register("GET /api/flights/{id}", ownFlight, func(h handlers) http.HandlerFunc { return h.flight.GetFlightByID })
	register("POST /api/flights", adminOnly, func(h handlers) http.HandlerFunc { return h.flight.CreateFlight })
	register("PATCH /api/flights/{id}", adminOnly, func(h handlers) http.HandlerFunc { return h.edit.changeFlight })
	register("DELETE /api/flights/{id}", adminOnly, func(h handlers) http.HandlerFunc { return h.flight.DeleteFlight })
	register("PATCH /api/flights/{id}/cancel", adminOnly, func(h handlers) http.HandlerFunc { return h.flight.CancelFlight })
	register("POST /api/flights/{id}/crew", adminOnly, func(h handlers) http.HandlerFunc { return h.crew.CreateAssignment })
	register("GET /api/flights/{id}/crew", ownFlight, func(h handlers) http.HandlerFunc { return h.crew.GetFlightCrew })
	register("PATCH /api/crew/{id}", adminOnly, func(h handlers) http.HandlerFunc { return h.crew.UpdateAssignmentRole })
	register("PATCH /api/crew/{id}/pilot", adminOnly, func(h handlers) http.HandlerFunc { return h.crew.ReplacePilot })
	register("DELETE /api/crew/{id}", adminOnly, func(h handlers) http.HandlerFunc { return h.crew.DeleteAssignment })
	register("GET /api/pilots", adminOnly, func(h handlers) http.HandlerFunc { return h.edit.list })
	register("POST /api/pilots", adminOnly, func(h handlers) http.HandlerFunc { return h.edit.save })
	register("PATCH /api/pilots/{id}", adminOnly, func(h handlers) http.HandlerFunc { return h.edit.save })
	register("GET /api/pilots/{id}", ownPilot, func(h handlers) http.HandlerFunc { return h.pilot.GetPilotByID })
	register("GET /api/pilots/{id}/flights", ownPilot, func(h handlers) http.HandlerFunc { return h.crew.GetPilotFlights })
	register("DELETE /api/pilots/{id}", adminOnly, func(h handlers) http.HandlerFunc { return h.pilot.DeletePilot })
	register("GET /api/reports/flights", adminOnly, func(h handlers) http.HandlerFunc { return h.edit.report })
	api.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { denied(w) })
	pub.Handle("/", auth.authenticate(api))
	return pub
}

func serveData(w http.ResponseWriter, r *http.Request, db *sql.DB, notify service.CrewNotifier, right permission, selectHandler route) {
	u := current(r)
	if u.Role != service.Admin && (u.Role != service.Pilot || right == adminOnly) {
		denied(w)
		return
	}
	if id := r.PathValue("id"); id != "" {
		n, err := strconv.ParseInt(id, 10, 32)
		if err != nil || n <= 0 {
			writeBadRequest(w, "Идентификатор должен быть целым числом от 1 до 2147483647.")
			return
		}
	}
	read := r.Method == "GET" || r.Method == "HEAD"
	opts := &sql.TxOptions{ReadOnly: read, Isolation: sql.LevelRepeatableRead}
	if !read {
		// Читаем тело до захвата блокировки. В READ COMMITTED после ожидания видны записи предыдущего запроса.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			writeBadRequest(w, "Невозможно прочитать запрос. Максимум 1 МиБ.")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		opts.Isolation = sql.LevelReadCommitted
	}
	tx, err := db.BeginTx(r.Context(), opts)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	defer tx.Rollback()
	if !read {
		if _, err = tx.ExecContext(r.Context(), "SELECT pg_advisory_xact_lock(41006)"); err != nil {
			writeInternalError(w, err)
			return
		}
	}
	fr := repository.NewFlightRepository(tx)
	pr := repository.NewPilotRepository(tx)
	cr := repository.NewCrewRepository(tx)
	if u.Role == service.Pilot {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			writeBadRequest(w, "Ожидается положительный идентификатор.")
			return
		}
		allowed := right == ownPilot && id == u.PilotID
		if right == ownFlight {
			rows, err := cr.GetByFlight(id)
			if err != nil {
				writeInternalError(w, err)
				return
			}
			for _, a := range rows {
				if a.PilotID == u.PilotID {
					allowed = true
				}
			}
		}
		if !allowed {
			denied(w)
			return
		}
	}
	fs := service.NewFlightService(fr)
	ps := service.NewPilotService(pr)
	queue := &pending{dest: notify, ps: ps, fs: fs}
	cs := service.NewCrewService(fs, ps, queue, cr)
	ch := NewCrewHandler(cs)
	ch.pilots = ps
	h := handlers{flight: NewFlightHandler(fs, cs), pilot: NewPilotHandler(ps, cs), crew: ch,
		edit: editHandler{service.Editor{Flights: fr, Pilots: pr, Crew: cr, Notifier: queue}, ps, fs, cs}}
	// Не отправляем успешный ответ или письмо до фиксации всей операции.
	result := &response{headers: make(http.Header), status: 200}
	selectHandler(h)(result, r)
	if result.status < 400 {
		if err := tx.Commit(); err != nil {
			writeInternalError(w, err)
			return
		}
		queue.flush()
	} else {
		tx.Rollback()
	}
	for k, v := range result.headers {
		w.Header()[k] = v
	}
	w.WriteHeader(result.status)
	if result.Len() > 0 {
		w.Write(result.Bytes())
	}
}

type response struct {
	bytes.Buffer
	headers http.Header
	status  int
}

func (b *response) Header() http.Header  { return b.headers }
func (b *response) WriteHeader(code int) { b.status = code }

type pending struct {
	dest  service.CrewNotifier
	ps    service.PilotService
	fs    service.FlightService
	tasks []func() error
}

func (p *pending) target(a model.CrewAssignment) (service.CrewNotifier, error) {
	if email, ok := p.dest.(*service.EmailCrewNotifier); ok {
		return email.Snapshot(a, p.ps, p.fs)
	}
	return p.dest, nil
}

func (p *pending) AssignmentCreated(a model.CrewAssignment) error {
	dest, err := p.target(a)
	if err != nil {
		return err
	}
	p.tasks = append(p.tasks, func() error { return dest.AssignmentCreated(a) })
	return nil
}
func (p *pending) AssignmentUpdated(a model.CrewAssignment) error {
	dest, err := p.target(a)
	if err != nil {
		return err
	}
	p.tasks = append(p.tasks, func() error { return dest.AssignmentUpdated(a) })
	return nil
}
func (p *pending) AssignmentDeleted(a model.CrewAssignment) error {
	dest, err := p.target(a)
	if err != nil {
		return err
	}
	p.tasks = append(p.tasks, func() error { return dest.AssignmentDeleted(a) })
	return nil
}
func (p *pending) flush() {
	for _, send := range p.tasks {
		if err := send(); err != nil {
			log.Printf("Сбой уведомления после сохранения: %v", err)
		}
	}
}
