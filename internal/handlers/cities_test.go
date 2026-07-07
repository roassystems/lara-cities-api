package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"lara-cities-api/internal/handlers"
)

func TestGetCities_OK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/lara/cities", nil)
	w := httptest.NewRecorder()

	handlers.GetCities(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}

	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if _, ok := body["cities"]; !ok {
		t.Error("response missing 'cities' key")
	}

	count, ok := body["count"].(float64)
	if !ok || count < 5 {
		t.Errorf("expected at least 5 cities, got %v", body["count"])
	}

	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}
}

func TestGetCities_MethodNotAllowed(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		req := httptest.NewRequest(method, "/api/v1/lara/cities", nil)
		w := httptest.NewRecorder()

		handlers.GetCities(w, req)

		if w.Result().StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("method %s: expected 405, got %d", method, w.Result().StatusCode)
		}
	}
}

func TestNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/unknown-route", nil)
	w := httptest.NewRecorder()

	handlers.NotFound(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", res.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if body["error"] != "not found" {
		t.Errorf("expected error 'not found', got '%s'", body["error"])
	}
}
