package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/CoraCodeDev/glance/services"
)

func TestPanelsHandler_NilDB(t *testing.T) {
	handler := PanelsHandler(nil)

	req := httptest.NewRequest("GET", "/api/panels", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", rec.Code)
	}
}

func TestPanelsHandler_ReturnsJSON(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping integration test")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}
	defer db.Close()

	handler := PanelsHandler(db)

	req := httptest.NewRequest("GET", "/api/panels", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", rec.Header().Get("Content-Type"))
	}

	var panels []PanelConfig
	json.NewDecoder(rec.Body).Decode(&panels)
	if len(panels) < 1 {
		t.Errorf("expected at least 1 panel, got %d", len(panels))
	}
	for i, p := range panels {
		if p.Type == "" {
			t.Errorf("panel %d has empty type", i)
		}
		if p.Interval < 1 {
			t.Errorf("panel %d has invalid interval: %d", i, p.Interval)
		}
	}
}

func TestWeatherPanelHandler(t *testing.T) {
	ws := services.NewWeatherService(nil)
	handler := WeatherPanelHandler(ws)

	req := httptest.NewRequest("GET", "/api/panel/weather", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", rec.Header().Get("Content-Type"))
	}

	var resp WeatherResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.IconCode == "" {
		t.Error("expected non-empty icon_code")
	}
}

func TestPhotoPanelHandler(t *testing.T) {
	handler := PhotoPanelHandler(nil)

	req := httptest.NewRequest("GET", "/api/panel/photo", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", rec.Code)
	}
}

func TestSonosPanelHandler(t *testing.T) {
	ss := services.NewSonosService(nil)
	handler := SonosPanelHandler(ss)

	req := httptest.NewRequest("GET", "/api/panel/sonos", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", rec.Header().Get("Content-Type"))
	}

	var resp SonosResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.Playing {
		t.Error("expected playing to be false by default")
	}
}
