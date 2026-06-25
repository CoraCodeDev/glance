package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/jmoiron/sqlx"
)

type PanelConfig struct {
	Type           string `json:"type" db:"type"`
	Interval       int    `json:"interval" db:"interval_seconds"`
	ExtendOnActive bool   `json:"extend_on_active" db:"extend_on_active"`
}

type WeatherResponse struct {
	Temp        float64 `json:"temp"`
	Condition   string  `json:"condition"`
	IconCode    string  `json:"icon_code"`
	High        float64 `json:"high"`
	Low         float64 `json:"low"`
}

type SonosResponse struct {
	Playing         bool   `json:"playing"`
	Title           string `json:"title"`
	Artist          string `json:"artist"`
	Album           string `json:"album"`
	Progress        int    `json:"progress"`
	Duration        int    `json:"duration"`
	AlbumArtChanged bool   `json:"album_art_changed"`
	AlbumArtURL     string `json:"album_art_url"`
}

func PanelsHandler(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"error": "database not available"})
			return
		}

		var panels []PanelConfig
		err := db.Select(&panels, "SELECT type, interval_seconds, extend_on_active FROM panel_config WHERE enabled = true ORDER BY display_order")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "failed to query panel config"})
			return
		}

		if panels == nil {
			panels = []PanelConfig{}
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(panels)
	}
}

func WeatherPanelHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(WeatherResponse{
			Temp:      0,
			Condition: "unavailable",
			IconCode:  "cloud",
			High:      0,
			Low:       0,
		})
	}
}

func PhotoPanelHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNoContent)
	}
}

func SonosPanelHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(SonosResponse{
			Playing: false,
		})
	}
}
