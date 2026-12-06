package main

import (
	"aviamess/internal/httpapi"
	"aviamess/internal/repository"
	"aviamess/internal/service"
	_ "embed"
	"log"
	"net/http"
	"os"
	"sync"
)

//go:embed docs/openapi.yaml
var openAPISpec []byte

const swaggerHTML = `
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Авиасообщение — Swagger UI</title>

    <link rel="stylesheet"
          href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
    <div id="swagger-ui"></div>

    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>

    <script>
        window.onload = function () {
            SwaggerUIBundle({
                url: "/openapi.yaml",
                dom_id: "#swagger-ui",
                deepLinking: true
            });
        };
    </script>
</body>
</html>
`

func main() {
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		log.Fatal("Задайте DB_URL для подключения к PostgreSQL")
	}
	db, err := repository.Open(dsn)
	if err != nil {
		log.Fatalf("Не удалось подключиться к PostgreSQL: %v", err)
	}
	defer db.Close()
	log.Println("Подключение к PostgreSQL установлено")
	flightService := service.NewFlightService(repository.NewFlightRepository(db))
	pilotService := service.NewPilotService(repository.NewPilotRepository(db))

	var notifier service.CrewNotifier

	if os.Getenv("SMTP_ENABLED") == "true" {
		config := service.LoadEmailConfig()

		emailNotifier, err := service.NewEmailCrewNotifier(
			config,
			pilotService,
		)
		if err != nil {
			log.Fatalf("Ошибка настройки SMTP: %v", err)
		}

		notifier = emailNotifier
		log.Println("Уведомления по электронной почте включены")
	} else {
		notifier = service.NewLogCrewNotifier()
		log.Println("Уведомления записываются в журнал")
	}

	crewService := service.NewCrewService(
		flightService,
		pilotService,
		notifier,
		repository.NewCrewRepository(db),
	)

	flightHandler := httpapi.NewFlightHandler(flightService, crewService)
	crewHandler := httpapi.NewCrewHandler(crewService)
	pilotHandler := httpapi.NewPilotHandler(pilotService, crewService)

	http.HandleFunc("GET /api/flights", flightHandler.GetFlights)
	http.HandleFunc("GET /api/flights/{id}", flightHandler.GetFlightByID)
	http.HandleFunc("POST /api/flights", flightHandler.CreateFlight)
	http.HandleFunc("DELETE /api/flights/{id}", flightHandler.DeleteFlight)

	http.HandleFunc("POST /api/flights/{id}/crew", crewHandler.CreateAssignment)
	http.HandleFunc("GET /api/pilots/{id}/flights", crewHandler.GetPilotFlights)
	http.HandleFunc("DELETE /api/crew/{id}", crewHandler.DeleteAssignment)
	http.HandleFunc("PATCH /api/crew/{id}", crewHandler.UpdateAssignmentRole)

	http.HandleFunc("PATCH /api/flights/{id}/cancel", flightHandler.CancelFlight)
	http.HandleFunc("GET /api/flights/{id}/crew", crewHandler.GetFlightCrew)

	http.HandleFunc("PATCH /api/crew/{id}/pilot", crewHandler.ReplacePilot)

	http.HandleFunc("GET /api/pilots/{id}", pilotHandler.GetPilotByID)
	http.HandleFunc("DELETE /api/pilots/{id}", pilotHandler.DeletePilot)

	http.HandleFunc("GET /openapi.yaml", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set(
			"Content-Type",
			"application/yaml; charset=utf-8",
		)

		w.Write(openAPISpec)
	})

	http.HandleFunc("GET /swagger/", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set(
			"Content-Type",
			"text/html; charset=utf-8",
		)

		w.Write([]byte(swaggerHTML))
	})

	log.Println("Сервер запущен на порту 8080")

	// В одном экземпляре приложения исключаем пересечение проверок и записи.
	var mu sync.Mutex
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		http.DefaultServeMux.ServeHTTP(w, r)
	})
	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}
