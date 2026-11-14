package main

import (
	"aviamess/internal/httpapi"
	"aviamess/internal/service"
	"log"
	"net/http"
)

func main() {
	flightService := service.NewFlightService()
	pilotService := service.NewPilotService()

	crewService := service.NewCrewService(
		flightService,
		pilotService,
	)

	flightHandler := httpapi.NewFlightHandler(flightService)
	crewHandler := httpapi.NewCrewHandler(crewService)

	http.HandleFunc("GET /api/flights", flightHandler.GetFlights)
	http.HandleFunc("GET /api/flights/{id}", flightHandler.GetFlightByID)
	http.HandleFunc("POST /api/flights", flightHandler.CreateFlight)

	http.HandleFunc("POST /api/flights/{id}/crew", crewHandler.CreateAssignment)
	http.HandleFunc("GET /api/pilots/{id}/flights", crewHandler.GetPilotFlights)

	log.Println("Serv is runnig on port: 8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
