package main

import (
	"aviamess/internal/httpapi"
	"aviamess/internal/service"
	"log"
	"net/http"
	"os"
)

func main() {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()

	var notifier service.CrewNotifier

	if os.Getenv("SMTP_ENABLED") == "true" {
		config := service.LoadEmailConfig()

		emailNotifier, err := service.NewEmailCrewNotifier(config)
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
	)

	flightHandler := httpapi.NewFlightHandler(flightService, crewService)
	crewHandler := httpapi.NewCrewHandler(crewService)

	http.HandleFunc("GET /api/flights", flightHandler.GetFlights)
	http.HandleFunc("GET /api/flights/{id}", flightHandler.GetFlightByID)
	http.HandleFunc("POST /api/flights", flightHandler.CreateFlight)
	http.HandleFunc("DELETE /api/flights/{id}", flightHandler.DeleteFlight)

	http.HandleFunc("POST /api/flights/{id}/crew", crewHandler.CreateAssignment)
	http.HandleFunc("GET /api/pilots/{id}/flights", crewHandler.GetPilotFlights)
	http.HandleFunc("DELETE /api/crew/{id}", crewHandler.DeleteAssignment)
	http.HandleFunc("PATCH /api/crew/{id}", crewHandler.UpdateAssignmentRole)

	log.Println("Serv is runnig on port: 8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
