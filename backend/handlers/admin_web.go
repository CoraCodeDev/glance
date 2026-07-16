package handlers

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	glancedb "github.com/CoraCodeDev/glance/db"
	"github.com/CoraCodeDev/glance/services"
	tmpl "github.com/CoraCodeDev/glance/templates"
)

type pageData struct {
	Title      string
	CSRFToken  string
	Version    string
	Content    template.HTML
	Photos     []services.Photo
	Panels     []FullPanelConfig
	Location   string
	Latitude   float64
	Longitude  float64
	StationName  string
	StationCRS    string
	RailUsername  string
	RailPassword  string
	CalendarICSURL string
	CalendarName   string
	Error        string
	Message    string
	PhotoCount int
	PanelCount int
}

type FullPanelConfig struct {
	ID              string `db:"id"`
	Type            string `db:"type"`
	DisplayOrder    int    `db:"display_order"`
	IntervalSeconds int    `db:"interval_seconds"`
	Enabled         bool   `db:"enabled"`
	ExtendOnActive  bool   `db:"extend_on_active"`
}

func csrfToken(r *http.Request) string {
	if c, err := r.Cookie("glance_csrf"); err == nil {
		return c.Value
	}
	return ""
}

func renderWithContent(w http.ResponseWriter, contentName string, data *pageData) {
	var buf bytes.Buffer
	if err := tmpl.All.ExecuteTemplate(&buf, contentName, data); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data.Content = template.HTML(buf.String())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.All.ExecuteTemplate(w, "layout.html", data); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
	}
}

func AdminDashboardHandler(db *sqlx.DB, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := &pageData{
			Title:     "Dashboard",
			CSRFToken: csrfToken(r),
			Version:   version,
		}

		if db != nil {
			if err := db.Get(&data.PhotoCount, "SELECT count(*) FROM photos"); err != nil {
				log.Printf("dashboard: failed to get photo count: %v", err)
			}
			if err := db.Get(&data.PanelCount, "SELECT count(*) FROM panel_config WHERE enabled = true"); err != nil {
				log.Printf("dashboard: failed to get panel count: %v", err)
			}
		}

		renderWithContent(w, "dashboard-content", data)
	}
}

func AdminPhotosPageHandler(db *sqlx.DB, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := &pageData{
			Title:     "Photos",
			CSRFToken: csrfToken(r),
			Version:   version,
		}

		if db != nil {
			if err := db.Select(&data.Photos, "SELECT id, filename, enabled, uploaded_at FROM photos ORDER BY uploaded_at DESC"); err != nil {
				log.Printf("photos: failed to list photos: %v", err)
			}
			if data.Photos == nil {
				data.Photos = []services.Photo{}
			}
		}

		errorMsg := r.URL.Query().Get("error")
		messageMsg := r.URL.Query().Get("message")
		if errorMsg != "" {
			data.Error = errorMsg
		}
		if messageMsg != "" {
			data.Message = messageMsg
		}

		renderWithContent(w, "photos-content", data)
	}
}

func AdminPanelsPageHandler(db *sqlx.DB, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := &pageData{
			Title:     "Panels",
			CSRFToken: csrfToken(r),
			Version:   version,
		}

		if db != nil {
			if err := db.Select(&data.Panels, "SELECT id, type, display_order, interval_seconds, enabled, extend_on_active FROM panel_config ORDER BY display_order"); err != nil {
				log.Printf("panels: failed to list panels: %v", err)
			}
			if data.Panels == nil {
				data.Panels = []FullPanelConfig{}
			}
		}

		messageMsg := r.URL.Query().Get("message")
		if messageMsg != "" {
			data.Message = messageMsg
		}

		renderWithContent(w, "panels-content", data)
	}
}

func AdminWeatherPageHandler(configStore *glancedb.ConfigStore, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lat, lon, location := loadWeatherConfig(configStore)

		data := &pageData{
			Title:     "Weather Settings",
			CSRFToken: csrfToken(r),
			Version:   version,
			Location:  location,
			Latitude:  lat,
			Longitude: lon,
		}

		errorMsg := r.URL.Query().Get("error")
		messageMsg := r.URL.Query().Get("message")
		if errorMsg != "" {
			data.Error = errorMsg
		}
		if messageMsg != "" {
			data.Message = messageMsg
		}

		renderWithContent(w, "weather-content", data)
	}
}

func AdminPhotosUploadWebHandler(photoService *services.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(10 << 20)

		file, header, err := r.FormFile("photo")
		if err != nil {
			http.Redirect(w, r, "/admin/photos?error=No+file+selected", http.StatusSeeOther)
			return
		}
		defer file.Close()

		raw, err := io.ReadAll(file)
		if err != nil {
			http.Redirect(w, r, "/admin/photos?error=Failed+to+read+file", http.StatusSeeOther)
			return
		}

		_, err = photoService.ProcessAndSave(raw, header.Filename)
		if err != nil {
			http.Redirect(w, r, "/admin/photos?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/admin/photos?message=Photo+uploaded+successfully", http.StatusSeeOther)
	}
}

func AdminPhotosToggleWebHandler(photoService *services.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if _, err := photoService.Toggle(id); err != nil {
			http.Redirect(w, r, "/admin/photos?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/admin/photos?message=Toggled+successfully", http.StatusSeeOther)
	}
}

func AdminPhotosDeleteWebHandler(photoService *services.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if err := photoService.Delete(id); err != nil {
			http.Redirect(w, r, "/admin/photos?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/admin/photos?message=Photo+deleted", http.StatusSeeOther)
	}
}

func AdminPanelsUpdateHandler(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("panels: failed to parse form: %v", err)
		}

		var panels []FullPanelConfig
		if err := db.Select(&panels, "SELECT id, type, display_order, interval_seconds, enabled, extend_on_active FROM panel_config ORDER BY display_order"); err != nil {
			log.Printf("panels: failed to select panels: %v", err)
		}

		for _, p := range panels {
			order := r.FormValue("order_" + p.ID)
			interval := r.FormValue("interval_" + p.ID)
			enabled := r.FormValue("enabled_"+p.ID) == "on"
			extend := r.FormValue("extend_"+p.ID) == "on"

			orderInt, _ := strconv.Atoi(order)
			intervalInt, _ := strconv.Atoi(interval)
			if intervalInt < 1 {
				intervalInt = 10
			}

			_, err := db.Exec(
				"UPDATE panel_config SET display_order = $1, interval_seconds = $2, enabled = $3, extend_on_active = $4 WHERE id = $5",
				orderInt, intervalInt, enabled, extend, p.ID,
			)
			if err != nil {
				log.Printf("panels: failed to update panel %s: %v", p.ID, err)
			}
		}

		http.Redirect(w, r, "/admin/panels?message=Panel+configuration+updated", http.StatusSeeOther)
	}
}

func AdminWeatherUpdateHandler(configStore *glancedb.ConfigStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("weather: failed to parse form: %v", err)
		}
		location := r.FormValue("location")
		lat := r.FormValue("latitude")
		lon := r.FormValue("longitude")

		if location != "" {
			configStore.Set("weather_location", location)
		}
		if lat != "" {
			configStore.Set("weather_latitude", lat)
		}
		if lon != "" {
			configStore.Set("weather_longitude", lon)
		}

		http.Redirect(w, r, "/admin/weather?message=Weather+settings+updated", http.StatusSeeOther)
	}
}

func loadWeatherConfig(configStore *glancedb.ConfigStore) (lat, lon float64, location string) {
	lat = 53.4830
	lon = -2.2931
	location = "Salford"

	if val, err := configStore.Get("weather_latitude"); err == nil && val != "" {
		if v, err := strconv.ParseFloat(val, 64); err == nil && v != 0 {
			lat = v
		}
	}
	if val, err := configStore.Get("weather_longitude"); err == nil && val != "" {
		if v, err := strconv.ParseFloat(val, 64); err == nil && v != 0 {
			lon = v
		}
	}
	if val, err := configStore.Get("weather_location"); err == nil && val != "" {
		location = val
	}
	return
}

func AdminLoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("glance_csrf"); err != nil {
			token := make([]byte, 32)
			rand.Read(token)
			http.SetCookie(w, &http.Cookie{
				Name:     "glance_csrf",
				Value:    hex.EncodeToString(token),
				Path:     "/admin",
				Expires:  time.Now().Add(12 * time.Hour),
				HttpOnly: false,
				SameSite: http.SameSiteLaxMode,
			})
		}
		http.Redirect(w, r, "/admin/", http.StatusSeeOther)
	}
}

func AdminPhotoPreviewHandler(photoService *services.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		_, data, err := photoService.GetByID(id)
		if err != nil {
			http.Error(w, "photo not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(data)
	}
}

func AdminRailPageHandler(configStore *glancedb.ConfigStore, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		crs, stationName, username, password := loadRailConfig(configStore)

		data := &pageData{
			Title:        "Rail Settings",
			CSRFToken:    csrfToken(r),
			Version:      version,
			StationCRS:   crs,
			StationName:  stationName,
			RailUsername:  username,
			RailPassword:  password,
		}

		errorMsg := r.URL.Query().Get("error")
		messageMsg := r.URL.Query().Get("message")
		if errorMsg != "" {
			data.Error = errorMsg
		}
		if messageMsg != "" {
			data.Message = messageMsg
		}

		renderWithContent(w, "rail-content", data)
	}
}

func AdminRailUpdateHandler(configStore *glancedb.ConfigStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("rail: failed to parse form: %v", err)
		}
		crs := strings.TrimSpace(r.FormValue("station_crs"))
		stationName := r.FormValue("station_name")
		username := r.FormValue("rail_username")
		password := r.FormValue("rail_password")

		if crs != "" {
			crs = strings.ToUpper(crs)
			if len(crs) != 3 {
				http.Redirect(w, r, "/admin/rail?error=CRS+code+must+be+exactly+3+characters", http.StatusSeeOther)
				return
			}
			configStore.Set("rail_station_crs", crs)
		}
		if stationName != "" {
			configStore.Set("rail_station_name", stationName)
		}
		if username != "" {
			configStore.Set("rail_username", username)
		}
		if password != "" {
			configStore.Set("rail_password", password)
		}

		http.Redirect(w, r, "/admin/rail?message=Rail+settings+updated", http.StatusSeeOther)
	}
}

func loadRailConfig(configStore *glancedb.ConfigStore) (crs, stationName, username, password string) {
	crs = "MAN"
	stationName = "Manchester Piccadilly"

	if val, err := configStore.Get("rail_station_crs"); err == nil && val != "" {
		crs = val
	}
	if val, err := configStore.Get("rail_station_name"); err == nil && val != "" {
		stationName = val
	}
	if val, err := configStore.Get("rail_username"); err == nil && val != "" {
		username = val
	}
	if val, err := configStore.Get("rail_password"); err == nil && val != "" {
		password = val
	}
	return
}

func AdminCalendarPageHandler(configStore *glancedb.ConfigStore, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		icsURL, name := loadCalendarConfig(configStore)

		data := &pageData{
			Title:          "Calendar Settings",
			CSRFToken:      csrfToken(r),
			Version:        version,
			CalendarICSURL: icsURL,
			CalendarName:   name,
		}

		errorMsg := r.URL.Query().Get("error")
		messageMsg := r.URL.Query().Get("message")
		if errorMsg != "" {
			data.Error = errorMsg
		}
		if messageMsg != "" {
			data.Message = messageMsg
		}

		renderWithContent(w, "calendar-content", data)
	}
}

func AdminCalendarUpdateHandler(configStore *glancedb.ConfigStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("calendar: failed to parse form: %v", err)
		}
		icsURL := r.FormValue("ics_url")
		name := r.FormValue("calendar_name")

		if icsURL != "" {
			configStore.Set("calendar_ics_url", icsURL)
		}
		if name != "" {
			configStore.Set("calendar_name", name)
		}

		http.Redirect(w, r, "/admin/calendar?message=Calendar+settings+updated", http.StatusSeeOther)
	}
}

func loadCalendarConfig(configStore *glancedb.ConfigStore) (icsURL, name string) {
	if val, err := configStore.Get("calendar_ics_url"); err == nil && val != "" {
		icsURL = val
	}
	if val, err := configStore.Get("calendar_name"); err == nil && val != "" {
		name = val
	}
	if name == "" {
		name = "Calendar"
	}
	return
}
