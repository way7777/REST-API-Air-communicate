package httpapi

import (
	"aviamess/internal/crew"
	"aviamess/internal/service"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateCrewAssignmentHTTP(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()

	// Уведомления записываются в журнал, SMTP не используется.
	notifier := service.NewLogCrewNotifier()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		notifier,
	)

	handler := NewCrewHandler(crewService)

	mux := http.NewServeMux()
	mux.HandleFunc(
		"POST /api/flights/{id}/crew",
		handler.CreateAssignment,
	)

	requestBody := []byte(`{
        "pilotId": 1,
        "role": "captain"
    }`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/flights/1/crew",
		bytes.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP 201 Created.
	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"ожидался статус 201, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Проверяем Content-Type.
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatal("ожидался Content-Type: application/json")
	}

	// Декодируем ответ.
	var response crew.CrewAssignment

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("ошибка декодирования JSON: %v", err)
	}

	// Проверяем созданное назначение.
	if response.ID != 1 ||
		response.FlightID != 1 ||
		response.PilotID != 1 ||
		response.Role != "captain" ||
		response.Status != "active" {
		t.Fatalf("некорректное назначение: %+v", response)
	}

	// Проверяем сохранение назначения в сервисе.
	if !crewService.HasActiveAssignments(1) {
		t.Fatal("активное назначение не создано")
	}
}

func TestCreateCrewAssignmentWithNonExistentFlightHTTP(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()
	notifier := service.NewLogCrewNotifier()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		notifier,
	)

	handler := NewCrewHandler(crewService)

	mux := http.NewServeMux()
	mux.HandleFunc(
		"POST /api/flights/{id}/crew",
		handler.CreateAssignment,
	)

	// Рейса № 999 не существует.
	requestBody := []byte(`{
        "pilotId": 1,
        "role": "captain"
    }`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/flights/999/crew",
		bytes.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Ожидаем 404 Not Found.
	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"ожидался статус 404, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Назначений не должно появиться.
	if crewService.HasActiveAssignments(999) {
		t.Fatal("создано назначение на несуществующий рейс")
	}
}

func TestCreateCrewAssignmentWithNonExistentPilotHTTP(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()
	notifier := service.NewLogCrewNotifier()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		notifier,
	)

	handler := NewCrewHandler(crewService)

	mux := http.NewServeMux()
	mux.HandleFunc(
		"POST /api/flights/{id}/crew",
		handler.CreateAssignment,
	)

	// Рейс № 1 существует, но пилота № 999 нет.
	requestBody := []byte(`{
        "pilotId": 999,
        "role": "captain"
    }`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/flights/1/crew",
		bytes.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Ожидаем 404 Not Found.
	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"ожидался статус 404, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Назначение не должно создаваться.
	if crewService.HasActiveAssignments(1) {
		t.Fatal("создано назначение для несуществующего пилота")
	}
}

func TestCreateCrewAssignmentWithInvalidIDsHTTP(t *testing.T) {
	tests := []struct {
		name string
		url  string
		body string
	}{
		{
			name: "Некорректный ID рейса",
			url:  "/api/flights/abc/crew",
			body: `{"pilotId":1,"role":"captain"}`,
		},
		{
			name: "Нулевой ID пилота",
			url:  "/api/flights/1/crew",
			body: `{"pilotId":0,"role":"captain"}`,
		},
		{
			name: "Отрицательный ID пилота",
			url:  "/api/flights/1/crew",
			body: `{"pilotId":-5,"role":"captain"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flightService := service.NewFlightService()
			pilotService := service.NewPilotService()
			notifier := service.NewLogCrewNotifier()

			crewService := service.NewCrewService(
				flightService,
				pilotService,
				notifier,
			)

			handler := NewCrewHandler(crewService)

			mux := http.NewServeMux()
			mux.HandleFunc(
				"POST /api/flights/{id}/crew",
				handler.CreateAssignment,
			)

			request := httptest.NewRequest(
				http.MethodPost,
				tt.url,
				bytes.NewBufferString(tt.body),
			)
			request.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf(
					"ожидался статус 400, получен %d; тело: %s",
					recorder.Code,
					recorder.Body.String(),
				)
			}

			// При некорректном ID назначение не создаётся.
			if crewService.HasActiveAssignments(1) {
				t.Fatal("создано назначение с некорректным ID")
			}
		})
	}
}

func TestDuplicateCrewAssignmentHTTP(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()
	notifier := service.NewLogCrewNotifier()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		notifier,
	)

	handler := NewCrewHandler(crewService)

	mux := http.NewServeMux()
	mux.HandleFunc(
		"POST /api/flights/{id}/crew",
		handler.CreateAssignment,
	)

	requestBody := `{"pilotId":1,"role":"captain"}`

	// Первое назначение должно пройти успешно.
	firstRequest := httptest.NewRequest(
		http.MethodPost,
		"/api/flights/1/crew",
		bytes.NewBufferString(requestBody),
	)
	firstRequest.Header.Set("Content-Type", "application/json")

	firstRecorder := httptest.NewRecorder()
	mux.ServeHTTP(firstRecorder, firstRequest)

	if firstRecorder.Code != http.StatusCreated {
		t.Fatalf(
			"ожидался статус 201, получен %d; тело: %s",
			firstRecorder.Code,
			firstRecorder.Body.String(),
		)
	}

	// Повторно отправляем такой же запрос.
	secondRequest := httptest.NewRequest(
		http.MethodPost,
		"/api/flights/1/crew",
		bytes.NewBufferString(requestBody),
	)
	secondRequest.Header.Set("Content-Type", "application/json")

	secondRecorder := httptest.NewRecorder()
	mux.ServeHTTP(secondRecorder, secondRequest)

	// Повторное назначение должно вызвать конфликт.
	if secondRecorder.Code != http.StatusConflict {
		t.Fatalf(
			"ожидался статус 409, получен %d; тело: %s",
			secondRecorder.Code,
			secondRecorder.Body.String(),
		)
	}

	// У пилота должно остаться только одно назначение.
	flights, err := crewService.GetPilotFlights(1)
	if err != nil {
		t.Fatalf("не удалось получить рейсы пилота: %v", err)
	}

	if len(flights) != 1 {
		t.Fatalf(
			"ожидалось 1 назначение, получено %d",
			len(flights),
		)
	}
}

func TestGetPilotFlightsHTTP(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()
	notifier := service.NewLogCrewNotifier()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Назначаем пилота № 1 капитаном рейса № 2.
	_, err := crewService.CreateAssignment(2, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать назначение: %v", err)
	}

	handler := NewCrewHandler(crewService)

	mux := http.NewServeMux()
	mux.HandleFunc(
		"GET /api/pilots/{id}/flights",
		handler.GetPilotFlights,
	)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/pilots/1/flights",
		nil,
	)

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP-статус.
	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"ожидался статус 200, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Проверяем Content-Type.
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatal("ожидался Content-Type: application/json")
	}

	// Декодируем JSON-ответ.
	var response []crew.PilotFlightResponse

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("ошибка декодирования JSON: %v", err)
	}

	// Проверяем количество рейсов.
	if len(response) != 1 {
		t.Fatalf(
			"ожидался 1 рейс, получено %d",
			len(response),
		)
	}

	// Проверяем роль пилота.
	// Проверяем номер рейса.
	if response[0].FlightNumber != "SU-205" {
		t.Fatalf(
			"ожидался рейс SU-205, получен %s",
			response[0].FlightNumber,
		)
	}

	// Проверяем роль пилота.
	if response[0].CrewRole != "captain" {
		t.Fatalf(
			"ожидалась роль captain, получена %s",
			response[0].CrewRole,
		)
	}

	// Проверяем идентификатор рейса.
	if response[0].FlightID != 2 {
		t.Fatalf(
			"ожидался FlightID=2, получен %d",
			response[0].FlightID,
		)
	}
}

func TestGetPilotFlightsWithInvalidIDHTTP(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Несуществующий пилот",
			url:            "/api/pilots/999/flights",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Некорректный ID пилота",
			url:            "/api/pilots/abc/flights",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flightService := service.NewFlightService()
			pilotService := service.NewPilotService()
			notifier := service.NewLogCrewNotifier()

			crewService := service.NewCrewService(
				flightService,
				pilotService,
				notifier,
			)

			handler := NewCrewHandler(crewService)

			mux := http.NewServeMux()
			mux.HandleFunc(
				"GET /api/pilots/{id}/flights",
				handler.GetPilotFlights,
			)

			request := httptest.NewRequest(
				http.MethodGet,
				tt.url,
				nil,
			)
			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Fatalf(
					"ожидался статус %d, получен %d; тело: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			// При ошибке данные не должны измениться.
			if len(flightService.GetAll("")) != 3 {
				t.Fatal("список рейсов изменился после ошибочного запроса")
			}
		})
	}
}

func TestDeleteCrewAssignmentHTTP(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()
	notifier := service.NewLogCrewNotifier()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Создаём назначение пилота на рейс № 1.
	assignment, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("ошибка создания назначения: %v", err)
	}

	handler := NewCrewHandler(crewService)

	mux := http.NewServeMux()
	mux.HandleFunc(
		"DELETE /api/crew/{id}",
		handler.DeleteAssignment,
	)

	request := httptest.NewRequest(
		http.MethodDelete,
		"/api/crew/1",
		nil,
	)
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP-статус.
	if recorder.Code != http.StatusNoContent {
		t.Fatalf(
			"ожидался статус 204, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Ответ 204 должен иметь пустое тело.
	if recorder.Body.Len() != 0 {
		t.Fatalf(
			"ожидалось пустое тело ответа, получено: %s",
			recorder.Body.String(),
		)
	}

	// Проверяем, что активное назначение удалено.
	if crewService.HasActiveAssignments(assignment.FlightID) {
		t.Fatal("активное назначение сохранилось после удаления")
	}

	// Проверяем, что пилот больше не связан с этим рейсом.
	flights, err := crewService.GetPilotFlights(assignment.PilotID)
	if err != nil {
		t.Fatalf("ошибка получения рейсов пилота: %v", err)
	}

	if len(flights) != 0 {
		t.Fatalf(
			"ожидалось 0 рейсов пилота, получено %d",
			len(flights),
		)
	}
}

func TestDeleteCrewAssignmentWithInvalidIDHTTP(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Несуществующее назначение",
			url:            "/api/crew/999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Некорректный ID",
			url:            "/api/crew/abc",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flightService := service.NewFlightService()
			pilotService := service.NewPilotService()
			notifier := service.NewLogCrewNotifier()

			crewService := service.NewCrewService(
				flightService,
				pilotService,
				notifier,
			)

			handler := NewCrewHandler(crewService)

			mux := http.NewServeMux()
			mux.HandleFunc(
				"DELETE /api/crew/{id}",
				handler.DeleteAssignment,
			)

			request := httptest.NewRequest(
				http.MethodDelete,
				tt.url,
				nil,
			)
			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Fatalf(
					"ожидался статус %d, получен %d; тело: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			// При ошибке данные должны остаться без изменений.
			if crewService.HasActiveAssignments(1) {
				t.Fatal("неожиданно появилось активное назначение")
			}

			if len(flightService.GetAll("")) != 3 {
				t.Fatal("список рейсов изменился после ошибочного запроса")
			}
		})
	}
}

func TestUpdateCrewAssignmentRoleHTTP(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()
	notifier := service.NewLogCrewNotifier()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Создаём назначение пилота капитаном рейса № 1.
	assignment, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать назначение: %v", err)
	}

	handler := NewCrewHandler(crewService)

	mux := http.NewServeMux()
	mux.HandleFunc(
		"PATCH /api/crew/{id}",
		handler.UpdateAssignmentRole,
	)

	// Меняем роль капитана на второго пилота.
	requestBody := []byte(`{"role":"first_officer"}`)

	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/crew/1",
		bytes.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP 200 OK.
	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"ожидался статус 200, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Проверяем Content-Type.
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatal("ожидался Content-Type: application/json")
	}

	// Декодируем JSON-ответ.
	var response crew.CrewAssignment

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("ошибка декодирования JSON: %v", err)
	}

	// Проверяем обновлённую роль и остальные поля.
	if response.ID != assignment.ID ||
		response.FlightID != 1 ||
		response.PilotID != 1 ||
		response.Role != "first_officer" ||
		response.Status != "active" {
		t.Fatalf("некорректное назначение после изменения: %+v", response)
	}

	// Проверяем, что новая роль сохранилась.
	flights, err := crewService.GetPilotFlights(1)
	if err != nil {
		t.Fatalf("не удалось получить рейсы пилота: %v", err)
	}

	if len(flights) != 1 {
		t.Fatalf("ожидался 1 рейс пилота, получено %d", len(flights))
	}

	if flights[0].Role != "first_officer" {
		t.Fatalf(
			"ожидалась сохранённая роль first_officer, получена %s",
			flights[0].Role,
		)
	}
}

func TestUpdateCrewAssignmentWithInvalidDataHTTP(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		body           string
		expectedStatus int
	}{
		{
			name:           "Несуществующее назначение",
			url:            "/api/crew/999",
			body:           `{"role":"captain"}`,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Некорректный ID",
			url:            "/api/crew/abc",
			body:           `{"role":"captain"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Недопустимая роль",
			url:            "/api/crew/1",
			body:           `{"role":"navigator"}`,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flightService := service.NewFlightService()
			pilotService := service.NewPilotService()
			notifier := service.NewLogCrewNotifier()

			crewService := service.NewCrewService(
				flightService,
				pilotService,
				notifier,
			)

			// Для проверки недопустимой роли создаём
			// существующее назначение.
			if tt.name == "Недопустимая роль" {
				_, err := crewService.CreateAssignment(1, 1, "captain")
				if err != nil {
					t.Fatalf("не удалось создать назначение: %v", err)
				}
			}

			handler := NewCrewHandler(crewService)

			mux := http.NewServeMux()
			mux.HandleFunc(
				"PATCH /api/crew/{id}",
				handler.UpdateAssignmentRole,
			)

			request := httptest.NewRequest(
				http.MethodPatch,
				tt.url,
				bytes.NewBufferString(tt.body),
			)
			request.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Fatalf(
					"ожидался статус %d, получен %d; тело: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			// При ошибке существующее назначение не должно
			// измениться или исчезнуть.
			if tt.name == "Недопустимая роль" {
				flights, err := crewService.GetPilotFlights(1)
				if err != nil {
					t.Fatalf("ошибка получения рейсов пилота: %v", err)
				}

				if len(flights) != 1 || flights[0].Role != "captain" {
					t.Fatalf(
						"назначение изменилось после ошибки: %+v",
						flights,
					)
				}
			}
		})
	}
}

func TestHTTPCrewLifecycle(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		service.NewLogCrewNotifier(),
	)

	flightHandler := NewFlightHandler(flightService, crewService)
	crewHandler := NewCrewHandler(crewService)
	pilotHandler := NewPilotHandler(pilotService, crewService)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/flights/{id}/crew",
		crewHandler.CreateAssignment)

	mux.HandleFunc("GET /api/flights/{id}/crew",
		crewHandler.GetFlightCrew)

	mux.HandleFunc("PATCH /api/flights/{id}/cancel",
		flightHandler.CancelFlight)

	mux.HandleFunc("PATCH /api/crew/{id}/pilot",
		crewHandler.ReplacePilot)

	mux.HandleFunc("GET /api/pilots/{id}",
		pilotHandler.GetPilotByID)

	mux.HandleFunc("DELETE /api/pilots/{id}",
		pilotHandler.DeletePilot)

	mux.HandleFunc("GET /api/pilots/{id}/flights",
		crewHandler.GetPilotFlights)

	request := func(
		method string,
		path string,
		body string,
		wantStatus int,
	) *httptest.ResponseRecorder {

		t.Helper()

		req := httptest.NewRequest(
			method,
			path,
			strings.NewReader(body),
		)

		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != wantStatus {
			t.Fatalf(
				"%s %s: ожидался статус %d, получен %d, ответ: %s",
				method,
				path,
				wantStatus,
				rec.Code,
				rec.Body.String(),
			)
		}

		return rec
	}

	checkCrew := func(wantReady bool, wantCount int) {
		t.Helper()

		rec := request(
			"GET",
			"/api/flights/1/crew",
			"",
			200,
		)

		var response struct {
			Ready       bool              `json:"ready"`
			Assignments []json.RawMessage `json:"assignments"`
		}

		if err := json.Unmarshal(
			rec.Body.Bytes(),
			&response,
		); err != nil {
			t.Fatal(err)
		}

		if response.Ready != wantReady {
			t.Fatalf(
				"ожидалась готовность %v, получено %v",
				wantReady,
				response.Ready,
			)
		}

		if len(response.Assignments) != wantCount {
			t.Fatalf(
				"ожидалось назначений %d, получено %d",
				wantCount,
				len(response.Assignments),
			)
		}
	}

	// 1. Изначально экипаж пуст.
	checkCrew(false, 0)

	// 2. Получаем квалификационные сведения пилота.
	rec := request("GET", "/api/pilots/1", "", 200)

	var pilotResponse struct {
		ID                int    `json:"id"`
		LicenseType       string `json:"licenseType"`
		LicenseValidUntil string `json:"licenseValidUntil"`
	}

	if err := json.Unmarshal(
		rec.Body.Bytes(),
		&pilotResponse,
	); err != nil {
		t.Fatal(err)
	}

	if pilotResponse.ID != 1 ||
		pilotResponse.LicenseType != "ATPL" ||
		pilotResponse.LicenseValidUntil == "" {

		t.Fatal("некорректные квалификационные сведения пилота")
	}

	// 3. Назначаем командира.
	request(
		"POST",
		"/api/flights/1/crew",
		`{"pilotId":1,"role":"captain"}`,
		201,
	)

	checkCrew(false, 1)

	// 4. Назначаем второго пилота.
	request(
		"POST",
		"/api/flights/1/crew",
		`{"pilotId":2,"role":"first_officer"}`,
		201,
	)

	checkCrew(true, 2)

	// 5. Запрещаем удаление назначенного пилота.
	request("DELETE", "/api/pilots/1", "", 409)

	// 6. Отклоняем замену КВС неподходящим кандидатом.
	request(
		"PATCH",
		"/api/crew/1/pilot",
		`{"pilotId":2}`,
		422,
	)

	checkCrew(true, 2)

	// 7. Успешно заменяем командира.
	rec = request(
		"PATCH",
		"/api/crew/1/pilot",
		`{"pilotId":4}`,
		200,
	)

	var assignment struct {
		ID      int    `json:"id"`
		PilotID int    `json:"pilotId"`
		Role    string `json:"role"`
	}

	if err := json.Unmarshal(
		rec.Body.Bytes(),
		&assignment,
	); err != nil {
		t.Fatal(err)
	}

	if assignment.ID != 1 ||
		assignment.PilotID != 4 ||
		assignment.Role != "captain" {

		t.Fatal("некорректный результат замены пилота")
	}

	checkCrew(true, 2)

	// 8. У прежнего пилота больше нет активных назначений.
	request("DELETE", "/api/pilots/1", "", 204)
	request("GET", "/api/pilots/1", "", 404)

	// 9. Отменяем рейс.
	rec = request(
		"PATCH",
		"/api/flights/1/cancel",
		"",
		200,
	)

	var cancelledFlight struct {
		Status string `json:"status"`
	}

	if err := json.Unmarshal(
		rec.Body.Bytes(),
		&cancelledFlight,
	); err != nil {
		t.Fatal(err)
	}

	if cancelledFlight.Status != "cancelled" {
		t.Fatal("рейс не получил статус cancelled")
	}

	// 10. Экипаж больше не активен.
	checkCrew(false, 0)

	// 11. Отменённый рейс отсутствует в расписании пилота.
	rec = request(
		"GET",
		"/api/pilots/4/flights",
		"",
		200,
	)

	var flights []json.RawMessage

	if err := json.Unmarshal(
		rec.Body.Bytes(),
		&flights,
	); err != nil {
		t.Fatal(err)
	}

	if len(flights) != 0 {
		t.Fatal("отменённый рейс остался в расписании пилота")
	}

	// 12. Повторная отмена запрещена.
	request(
		"PATCH",
		"/api/flights/1/cancel",
		"",
		409,
	)

	// 13. Назначение на отменённый рейс запрещено.
	request(
		"POST",
		"/api/flights/1/crew",
		`{"pilotId":4,"role":"captain"}`,
		409,
	)

	// 14. После отмены рейса пилота можно удалить.
	request("DELETE", "/api/pilots/4", "", 204)
}

func TestHTTPNewOperationsInvalidRequests(t *testing.T) {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		service.NewLogCrewNotifier(),
	)

	flightHandler := NewFlightHandler(flightService, crewService)
	crewHandler := NewCrewHandler(crewService)
	pilotHandler := NewPilotHandler(pilotService, crewService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/flights/{id}/crew",
		crewHandler.GetFlightCrew)

	mux.HandleFunc("PATCH /api/flights/{id}/cancel",
		flightHandler.CancelFlight)

	mux.HandleFunc("PATCH /api/crew/{id}/pilot",
		crewHandler.ReplacePilot)

	mux.HandleFunc("GET /api/pilots/{id}",
		pilotHandler.GetPilotByID)

	mux.HandleFunc("DELETE /api/pilots/{id}",
		pilotHandler.DeletePilot)

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{
			"Некорректный ID рейса",
			"GET", "/api/flights/abc/crew", "", 400,
		},
		{
			"Экипаж несуществующего рейса",
			"GET", "/api/flights/999/crew", "", 404,
		},
		{
			"Отмена рейса с некорректным ID",
			"PATCH", "/api/flights/abc/cancel", "", 400,
		},
		{
			"Отмена несуществующего рейса",
			"PATCH", "/api/flights/999/cancel", "", 404,
		},
		{
			"Повторная отмена рейса",
			"PATCH", "/api/flights/3/cancel", "", 409,
		},
		{
			"Некорректный ID назначения",
			"PATCH", "/api/crew/abc/pilot",
			`{"pilotId":4}`, 400,
		},
		{
			"Некорректный JSON при замене",
			"PATCH", "/api/crew/1/pilot",
			`{`, 400,
		},
		{
			"Некорректный ID нового пилота",
			"PATCH", "/api/crew/1/pilot",
			`{"pilotId":0}`, 400,
		},
		{
			"Несуществующее назначение",
			"PATCH", "/api/crew/999/pilot",
			`{"pilotId":4}`, 404,
		},
		{
			"Получение пилота с некорректным ID",
			"GET", "/api/pilots/abc", "", 400,
		},
		{
			"Получение несуществующего пилота",
			"GET", "/api/pilots/999", "", 404,
		},
		{
			"Удаление пилота с некорректным ID",
			"DELETE", "/api/pilots/0", "", 400,
		},
		{
			"Удаление несуществующего пилота",
			"DELETE", "/api/pilots/999", "", 404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				tt.method,
				tt.path,
				strings.NewReader(tt.body),
			)

			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"ожидался статус %d, получен %d, ответ: %s",
					tt.wantStatus,
					rec.Code,
					rec.Body.String(),
				)
			}
		})
	}
}
