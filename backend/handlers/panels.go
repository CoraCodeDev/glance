package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"github.com/CoraCodeDev/glance/services"
)

type PanelConfig struct {
	Type           string `json:"type" db:"type"`
	Interval       int    `json:"interval" db:"interval_seconds"`
	ExtendOnActive bool   `json:"extend_on_active" db:"extend_on_active"`
}

type WeatherResponse struct {
	Temp      float64                `json:"temp"`
	Condition string                 `json:"condition"`
	IconCode  string                 `json:"icon_code"`
	High      float64                `json:"high"`
	Low       float64                `json:"low"`
	Location  string                 `json:"location"`
	Forecast  []services.ForecastDay `json:"forecast"`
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

type RailResponse struct {
	StationName string               `json:"station_name"`
	Departures  []services.Departure `json:"departures"`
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

func WeatherPanelHandler(weatherService *services.WeatherService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		data, err := weatherService.GetWeather()
		if err != nil {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(WeatherResponse{
				Condition: "unavailable",
				IconCode:  "cloud",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(WeatherResponse{
			Temp:      data.TempCelsius,
			Condition: data.ConditionText,
			IconCode:  data.IconCode,
			High:      data.HighCelsius,
			Low:       data.LowCelsius,
			Location:  data.LocationName,
			Forecast:  data.Forecast,
		})
	}
}

func PhotoPanelHandler(photoService *services.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if photoService == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		id := r.URL.Query().Get("id")
		var err error
		var data []byte

		if id != "" {
			_, data, err = photoService.GetByID(id)
		} else {
			_, data, err = photoService.GetRandom(true)
		}

		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		w.Header().Set("Content-Type", "image/jpeg")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}
}

func SonosPanelHandler(sonosService *services.SonosService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		track, err := sonosService.Poll()
		if err != nil || track == nil {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(SonosResponse{
				Playing: false,
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(SonosResponse{
			Playing:         track.Playing,
			Title:           track.Title,
			Artist:          track.Artist,
			Album:           track.Album,
			Progress:        track.ProgressSeconds,
			Duration:        track.DurationSeconds,
			AlbumArtChanged: track.AlbumArtChanged,
			AlbumArtURL:     track.AlbumArtURL,
		})
	}
}

func SonosArtHandler(sonosService *services.SonosService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		artID := chi.URLParam(r, "id")
		data, err := sonosService.GetArt(artID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "image/jpeg")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}
}

func RailPanelHandler(railService *services.RailService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		data, err := railService.GetDepartures()
		if err != nil {
			log.Printf("rail: GetDepartures error: %v", err)
			w.WriteHeader(http.StatusOK)
			resp := map[string]interface{}{
				"station_name": "unavailable",
				"departures":   []services.Departure{},
				"configured":   false,
			}
			// Distinguish "no credentials" from an upstream API failure so the
			// admin/logs make the cause obvious.
			if railService.IsConfigured() {
				resp["error"] = "rail API failed: " + err.Error()
			} else {
				resp["error"] = "rail credentials not configured"
			}
			json.NewEncoder(w).Encode(resp)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"station_name": data.StationName,
			"departures":   data.Departures,
			"configured":   true,
		})
	}
}

func CalendarPanelHandler(calendarService *services.CalendarService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		data, err := calendarService.GetEvents()
		if err != nil {
			log.Printf("calendar: GetEvents error: %v", err)
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"name":       "unavailable",
				"events":     []services.CalendarEvent{},
				"configured": false,
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"name":       data.Name,
			"events":     data.Events,
			"configured": true,
		})
	}
}

func KilocodePanelHandler(svc *services.KilocodeService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		data, err := svc.GetProfile()
		if err != nil {
			log.Printf("kilocode: GetProfile error: %v", err)
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"name":        "unavailable",
				"balance_usd": 0,
				"plan":        "",
				"configured":  false,
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(data)
	}
}
