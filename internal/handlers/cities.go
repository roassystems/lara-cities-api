package handlers

import (
	"encoding/json"
	"net/http"

	"lara-cities-api/internal/models"
)

type citiesResponse struct {
	Count  int           `json:"count"`
	Cities []models.City `json:"cities"`
}

var cities = []models.City{
	{Name: "Barquisimeto", Population: 1500000, Foundation: "1552"},
	{Name: "Carora", Population: 250000, Foundation: "1572"},
	{Name: "Quíbor", Population: 120000, Foundation: "1620"},
	{Name: "El Tocuyo", Population: 80000, Foundation: "1545"},
	{Name: "Cabudare", Population: 300000, Foundation: "1620"},
	{Name: "Guarico", Population: 60000, Foundation: "1620"},
}

func GetCities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	resp := citiesResponse{
		Count:  len(cities),
		Cities: cities,
	}
	writeJSON(w, http.StatusOK, resp)
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
	}
}
