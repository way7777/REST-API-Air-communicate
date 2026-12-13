package httpapi

import (
	"aviamess/internal/flight"
	"aviamess/internal/service"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetFlightsHTTP(t *testing.T) {
	// Создаём сервис с тремя демонстрационными рейсами.
	flightService := newTestFlightService()

	// Для GET /api/flights сервис экипажа не используется.
	handler := NewFlightHandler(flightService, nil)

	// Регистрируем маршрут в отдельном маршрутизаторе.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/flights", handler.GetFlights)

	// Создаём тестовый HTTP-запрос.
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/flights",
		nil,
	)

	// Записываем HTTP-ответ в память.
	recorder := httptest.NewRecorder()

	// Передаём запрос обработчику через маршрутизатор.
	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP-статус.
	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"ожидался статус 200, получен %d",
			recorder.Code,
		)
	}

	// Проверяем Content-Type.
	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf(
			"ожидался application/json, получен %s",
			contentType,
		)
	}

	// Декодируем JSON-ответ.
	var flights []flight.FlightResponse

	if err := json.Unmarshal(recorder.Body.Bytes(), &flights); err != nil {
		t.Fatalf("не удалось декодировать JSON: %v", err)
	}

	// Проверяем количество рейсов.
	if len(flights) != 3 {
		t.Fatalf(
			"ожидалось 3 рейса, получено %d",
			len(flights),
		)
	}
}

func TestGetFlightsWithStatusFilterHTTP(t *testing.T) {
	tests := []struct {
		name          string
		url           string
		expectedCount int
	}{
		{
			name:          "Запланированные рейсы",
			url:           "/api/flights?status=planned",
			expectedCount: 2,
		},
		{
			name:          "Неизвестный статус",
			url:           "/api/flights?status=unknown",
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flightService := newTestFlightService()
			handler := NewFlightHandler(flightService, nil)

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/flights", handler.GetFlights)

			request := httptest.NewRequest(
				http.MethodGet,
				tt.url,
				nil,
			)
			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf(
					"ожидался HTTP 200, получен %d",
					recorder.Code,
				)
			}

			var flights []flight.FlightResponse

			if err := json.Unmarshal(recorder.Body.Bytes(), &flights); err != nil {
				t.Fatalf("ошибка декодирования JSON: %v", err)
			}

			if len(flights) != tt.expectedCount {
				t.Fatalf(
					"ожидалось %d рейсов, получено %d",
					tt.expectedCount,
					len(flights),
				)
			}

			// Даже без совпадений API должен вернуть [],
			// а не null.
			if tt.expectedCount == 0 &&
				string(recorder.Body.Bytes()) != "[]\n" {
				t.Fatalf(
					"ожидался пустой JSON-массив, получено: %s",
					recorder.Body.String(),
				)
			}
		})
	}
}

func TestGetFlightByIDHTTP(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Существующий рейс",
			url:            "/api/flights/2",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Несуществующий рейс",
			url:            "/api/flights/999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Некорректный ID",
			url:            "/api/flights/abc",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flightService := newTestFlightService()
			handler := NewFlightHandler(flightService, nil)

			mux := http.NewServeMux()
			mux.HandleFunc(
				"GET /api/flights/{id}",
				handler.GetFlightByID,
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

			// Дополнительно проверяем JSON существующего рейса.
			if tt.expectedStatus == http.StatusOK {
				var response flight.FlightResponse

				if err := json.Unmarshal(
					recorder.Body.Bytes(),
					&response,
				); err != nil {
					t.Fatalf("ошибка декодирования JSON: %v", err)
				}

				if response.FlightNumber != "SU-205" {
					t.Fatalf(
						"ожидался рейс SU-205, получен %s",
						response.FlightNumber,
					)
				}
			}
		})
	}
}

func TestCreateFlightHTTP(t *testing.T) {
	flightService := newTestFlightService()
	handler := NewFlightHandler(flightService, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/flights", handler.CreateFlight)

	// Данные нового рейса.
	requestBody := []byte(`{
        "flightNumber": "SU-500",
        "departureAirport": "SVO",
        "arrivalAirport": "LED",
        "departureTime": "2026-12-15T10:00:00Z",
        "arrivalTime": "2026-12-15T12:00:00Z",
        "aircraftType": "Airbus A320",
        "isInternational": false
    }`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/flights",
		bytes.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP-статус.
	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"ожидался статус 201, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Проверяем Content-Type.
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("ожидался Content-Type: application/json")
	}

	// Декодируем ответ.
	var response flight.FlightResponse

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("ошибка декодирования JSON: %v", err)
	}

	// Проверяем автоматически назначенные поля.
	if response.ID != 4 {
		t.Fatalf("ожидался ID=4, получен %d", response.ID)
	}

	if response.FlightNumber != "SU-500" {
		t.Fatalf(
			"ожидался номер SU-500, получен %s",
			response.FlightNumber,
		)
	}

	if response.Status != "planned" {
		t.Fatalf(
			"ожидался статус planned, получен %s",
			response.Status,
		)
	}

	// Проверяем сохранение рейса в сервисе.
	saved, exists := mustFound(flightService.GetByID(response.ID))

	if !exists {
		t.Fatal("созданный рейс не найден в сервисе")
	}

	if saved.FlightNumber != "SU-500" {
		t.Fatal("в сервисе сохранился неверный рейс")
	}

	if len(mustValue(flightService.GetAll(""))) != 4 {
		t.Fatal("после создания ожидалось 4 рейса")
	}
}

func TestCreateFlightWithInvalidJSONHTTP(t *testing.T) {
	flightService := newTestFlightService()
	handler := NewFlightHandler(flightService, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/flights", handler.CreateFlight)

	// Некорректный JSON: отсутствует закрывающая скобка.
	invalidJSON := []byte(`{"flightNumber": "SU-500"`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/flights",
		bytes.NewReader(invalidJSON),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP-статус.
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"ожидался статус 400, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Проверяем сообщение об ошибке.

	// Проверяем формат ответа.
	contentType := recorder.Header().Get("Content-Type")

	if !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf(
			"ожидался Content-Type application/json, получено: %s",
			contentType,
		)
	}

	// Декодируем JSON-ответ об ошибке.
	var response ErrorResponse

	if err := json.Unmarshal(
		recorder.Body.Bytes(),
		&response,
	); err != nil {
		t.Fatalf("не удалось декодировать JSON-ошибку: %v", err)
	}

	// Проверяем сообщение об ошибке.
	if !strings.Contains(
		response.Message,
		"незавершённый JSON",
	) {
		t.Fatalf(
			"ожидалось сообщение о незавершённом JSON, получено: %s",
			response.Message,
		)
	}

	// Рейс не должен добавиться в сервис.
	if len(mustValue(flightService.GetAll(""))) != 3 {
		t.Fatal("после некорректного JSON количество рейсов изменилось")
	}
}

func TestCreateDuplicateFlightHTTP(t *testing.T) {
	flightService := newTestFlightService()
	handler := NewFlightHandler(flightService, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/flights", handler.CreateFlight)

	// SU-101 уже существует с вылетом в 10:00 +03:00.
	// 07:00 UTC — тот же самый момент времени.
	requestBody := []byte(`{
        "flightNumber": "SU-101",
        "departureAirport": "SVO",
        "arrivalAirport": "KZN",
        "departureTime": "2026-11-15T07:00:00Z",
        "arrivalTime": "2026-11-15T08:30:00Z",
        "aircraftType": "Airbus A320",
        "isInternational": false
    }`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/flights",
		bytes.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP-статус конфликта.
	if recorder.Code != http.StatusConflict {
		t.Fatalf(
			"ожидался статус 409, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Проверяем, что дубликат не сохранился.
	flights := mustValue(flightService.GetAll(""))

	if len(flights) != 3 {
		t.Fatalf(
			"ожидалось 3 рейса, получено %d",
			len(flights),
		)
	}
}

func TestDeleteFlightHTTP(t *testing.T) {
	// Создаём сервисы с начальными данными.
	flightService := newTestFlightService()
	pilotService := newTestPilotService()
	notifier := service.NewLogCrewNotifier()

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	handler := NewFlightHandler(flightService, crewService)

	// Регистрируем маршрут удаления.
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/flights/{id}", handler.DeleteFlight)

	// Рейс № 1 существует и не имеет назначений.
	request := httptest.NewRequest(
		http.MethodDelete,
		"/api/flights/1",
		nil,
	)

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	// Проверяем HTTP 204 No Content.
	if recorder.Code != http.StatusNoContent {
		t.Fatalf(
			"ожидался статус 204, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// При статусе 204 тело ответа должно быть пустым.
	if recorder.Body.Len() != 0 {
		t.Fatalf(
			"ожидалось пустое тело ответа, получено: %s",
			recorder.Body.String(),
		)
	}

	// Убеждаемся, что рейс действительно удалён.
	_, exists := mustFound(flightService.GetByID(1))
	if exists {
		t.Fatal("рейс остался в системе после удаления")
	}

	// Остальные два рейса должны сохраниться.
	if len(mustValue(flightService.GetAll(""))) != 2 {
		t.Fatal("после удаления ожидалось 2 рейса")
	}
}

func TestDeleteFlightWithActiveCrewHTTP(t *testing.T) {
	flightService := newTestFlightService()
	pilotService := newTestPilotService()

	// Используем тестовый журнал уведомлений.
	// Настоящие письма отправляться не будут.
	notifier := service.NewLogCrewNotifier()

	crewService := newTestCrewService(
		flightService,
		pilotService,
		notifier,
	)

	// Сначала назначаем пилота на рейс № 1.
	_, err := crewService.CreateAssignment(1, 1, "captain")
	if err != nil {
		t.Fatalf("не удалось создать назначение: %v", err)
	}

	handler := NewFlightHandler(flightService, crewService)

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/flights/{id}", handler.DeleteFlight)

	// Пытаемся удалить рейс с активным экипажем.
	request := httptest.NewRequest(
		http.MethodDelete,
		"/api/flights/1",
		nil,
	)
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	// Ожидаем HTTP 409 Conflict.
	if recorder.Code != http.StatusConflict {
		t.Fatalf(
			"ожидался статус 409, получен %d; тело: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Рейс должен остаться в системе.
	_, exists := mustFound(flightService.GetByID(1))
	if !exists {
		t.Fatal("рейс удалён, несмотря на активный экипаж")
	}

	// Назначение тоже должно сохраниться.
	if !mustValue(crewService.HasActiveAssignments(1)) {
		t.Fatal("активное назначение исчезло после отказа в удалении")
	}
}

func TestDeleteFlightWithInvalidIDHTTP(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Несуществующий рейс",
			url:            "/api/flights/999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Некорректный ID",
			url:            "/api/flights/abc",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flightService := newTestFlightService()
			pilotService := newTestPilotService()
			notifier := service.NewLogCrewNotifier()

			crewService := newTestCrewService(
				flightService,
				pilotService,
				notifier,
			)

			handler := NewFlightHandler(flightService, crewService)

			mux := http.NewServeMux()
			mux.HandleFunc(
				"DELETE /api/flights/{id}",
				handler.DeleteFlight,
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

			// При ошибке исходные рейсы должны сохраниться.
			if len(mustValue(flightService.GetAll(""))) != 3 {
				t.Fatal("список рейсов изменился после неудачного удаления")
			}
		})
	}
}

func TestCreateFlightLocationHTTP(t *testing.T) {
	flightService := newTestFlightService()
	handler := NewFlightHandler(flightService, nil)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/flights", handler.CreateFlight)
	mux.HandleFunc("GET /api/flights/{id}", handler.GetFlightByID)

	requestBody := []byte(`{
		"flightNumber": "SU-500",
		"departureAirport": "SVO",
		"arrivalAirport": "LED",
		"departureTime": "2026-12-15T10:00:00Z",
		"arrivalTime": "2026-12-15T12:00:00Z",
		"aircraftType": "Airbus A320",
		"isInternational": false
	}`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/flights",
		bytes.NewReader(requestBody),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("ожидался статус 201, получен %d", recorder.Code)
	}

	location := recorder.Header().Get("Location")

	if location != "/api/flights/4" {
		t.Fatalf("некорректный заголовок Location: %s", location)
	}

	var created flight.FlightResponse

	if err := json.Unmarshal(recorder.Body.Bytes(), &created); err != nil {
		t.Fatalf("ошибка декодирования созданного рейса: %v", err)
	}

	getRequest := httptest.NewRequest(
		http.MethodGet,
		location,
		nil,
	)

	getRecorder := httptest.NewRecorder()

	mux.ServeHTTP(getRecorder, getRequest)

	if getRecorder.Code != http.StatusOK {
		t.Fatalf(
			"ожидался статус 200, получен %d",
			getRecorder.Code,
		)
	}

	var received flight.FlightResponse

	if err := json.Unmarshal(getRecorder.Body.Bytes(), &received); err != nil {
		t.Fatalf("ошибка декодирования полученного рейса: %v", err)
	}

	if created != received {
		t.Fatal("созданный и полученный рейсы различаются")
	}
}
