package main

import (
	"aviamess/internal/crew"
	"aviamess/internal/httpapi"
	"aviamess/internal/service"
	"log"
	"net/http"
)

func main() {
	flightService := service.NewFlightService()

	flightHandler := httpapi.NewFlightHandler(flightService)

	http.HandleFunc("GET /api/flights", flightHandler.GetFlights)
	http.HandleFunc("GET /api/flights/{id}", flightHandler.GetFlightByID)
	http.HandleFunc("POST /api/flights", flightHandler.CreateFlight)

	http.HandleFunc("POST /api/flights/{id}/crew", crew.CreateAssignment)
	http.HandleFunc("GET /api/pilots/{id}/flights", crew.GetPilotFlights)

	log.Println("Serv is runnig on port: 8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
