package main

import (
	"log"
	"net/http"

	"lara-cities-api/internal/handlers"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/lara/cities", handlers.GetCities)
	mux.HandleFunc("/", handlers.NotFound)

	log.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
