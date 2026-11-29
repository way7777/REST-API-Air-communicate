package main

import (
	"aviamess/internal/crew"
	"aviamess/internal/flight"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("GET /api/flights", flight.GetFlights)
	http.HandleFunc("GET /api/flights/{id}", flight.GetFlightByID)
	http.HandleFunc("POST /api/flights", flight.CreateFlight)

	http.HandleFunc("POST /api/flights/{id}/crew", crew.CreateAssignment)
	http.HandleFunc("GET /api/pilots/{id}/flights", crew.GetPilotFlights)

	log.Println("Serv is runnig on port: 8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
