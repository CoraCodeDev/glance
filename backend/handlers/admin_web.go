package handlers

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	glancedb "github.com/CoraCodeDev/glance/db"
	"github.com/CoraCodeDev/glance/services"
	tmpl "github.com/CoraCodeDev/glance/templates"
)

type pageData struct {
	Title          string
	CSRFToken      string
	Version        string
	Content        template.HTML
	Photos         []services.Photo
	Panels         []FullPanelConfig
	Location       string
	Latitude       float64
	Longitude      float64
	StationName    string
	StationCRS     string
	RailUsername   string
	RailPassword   string
	CalendarICSURL string
	CalendarName   string
	KilocodeAPIKey string
	SonosZone      string
	SonosMethod    string
	SonosIPRange   string
	SonosTimeout   int
	Error          string
	Message        string
	PhotoCount     int
	PanelCount     int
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
	if err := tmpl.All.ExecuteTemplate(w, "layout.html", data); err != nil {
		log.Printf("layout render error: %v", err)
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
			if err := db.Get(&data.PanelCount, "SELECT count(*) FROM panel_config"); err != nil {
				log.Printf("dashboard: failed to get panel count: %v", err)
			}
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		renderWithContent(w, "dashboard-content", data)
	}
}

func AdminLoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("login: failed to parse form: %v", err)
		}

		password := r.FormValue("password")
		expectedPassword := os.Getenv("ADMIN_PASSWORD")
		if expectedPassword == "" {
			expectedPassword = "admin"
		}

		if password != expectedPassword {
			http.Redirect(w, r, "/admin?error=Invalid+password", http.StatusSeeOther)
			return
		}

		token := make([]byte, 32)
		rand.Read(token)
		sessionToken := hex.EncodeToString(token)

		http.SetCookie(w, &http.Cookie{
			Name:     "glance_session",
			Value:    sessionToken,
			Path:     "/",
			MaxAge:   86400,
			HttpOnly: true,
		})

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func AdminPhotosPageHandler(db *sqlx.DB, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := &pageData{
			Title:     "Photo Management",
			CSRFToken: csrfToken(r),
			Version:   version,
		}

		if db != nil {
			var photos []services.Photo
			if err := db.Select(&photos, "SELECT id, filename, enabled, uploaded_at FROM photos ORDER BY uploaded_at DESC"); err != nil {
				log.Printf("photos: failed to list photos: %v", err)
			}
			if photos == nil {
				photos = []services.Photo{}
			}
			data.Photos = photos
			data.PhotoCount = len(photos)
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		renderWithContent(w, "photos-content", data)
	}
}

func AdminPanelsPageHandler(db *sqlx.DB, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := &pageData{
			Title:     "Panel Configuration",
			CSRFToken: csrfToken(r),
			Version:   version,
		}

		if db != nil {
			var panels []FullPanelConfig
			if err := db.Select(&panels, "SELECT id, type, display_order, interval_seconds, enabled, extend_on_active FROM panel_config ORDER BY display_order"); err != nil {
				log.Printf("panels: failed to list panels: %v", err)
			}
			if panels == nil {
				panels = []FullPanelConfig{}
			}
			data.Panels = panels
			data.PanelCount = len(panels)
		}

		if msg := r.URL.Query().Get("error"); msg != "" {
			data.Error = msg
		}
		if msg := r.URL.Query().Get("message"); msg != "" {
			data.Message = msg
		}

		renderWithContent(w, "panels-content", data)
	}
}

func AdminPanelsUpdateHandler(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("panels: failed to parse form: %v", err)
		}

		// Load all panels so we can write every row exactly as the form
		// reflects. HTML checkboxes are omitted when unticked, so absence of an
		// enabled_<id> key means the panel is disabled (unchecked). This makes
		// "save = what you see" reliable for enable, disable, order and interval.
		var panels []FullPanelConfig
		if err := db.Select(&panels, "SELECT id, type, display_order, interval_seconds, enabled, extend_on_active FROM panel_config ORDER BY display_order"); err != nil {
			log.Printf("panels: failed to list panels in update: %v", err)
			http.Redirect(w, r, "/admin/panels?error=Failed+to+load+panels", http.StatusSeeOther)
			return
		}

		for _, p := range panels {
			id := p.ID

			// HTML checkboxes are omitted when unticked, so a panel is enabled
			// only if its enabled_<id> key is present and "true".
			// A ticked checkbox submits either its value or, if no value attr,
			// the browser default "on". Accept both so the save behaves the same
			// regardless of the form markup.
			vals, hasKey := r.Form["enabled_"+id]
			enabled := hasKey && len(vals) > 0 && (vals[0] == "true" || vals[0] == "on")

			interval := p.IntervalSeconds
			if v, err := strconv.Atoi(r.Form.Get("interval_" + id)); err == nil && v > 0 {
				interval = v
			}

			extVals, extHas := r.Form["extend_"+id]
			extendOnActive := extHas && len(extVals) > 0 && (extVals[0] == "true" || extVals[0] == "on")

			order := p.DisplayOrder
			if v, err := strconv.Atoi(r.Form.Get("order_" + id)); err == nil {
				order = v
			}

			_, err := db.Exec(
				"UPDATE panel_config SET display_order = $1, enabled = $2, interval_seconds = $3, extend_on_active = $4 WHERE id = $5",
				order, enabled, interval, extendOnActive, id,
			)
			if err != nil {
				log.Printf("panels: failed to update panel %s: %v", id, err)
			}
		}

		http.Redirect(w, r, "/admin/panels?message=Panel+configuration+updated", http.StatusSeeOther)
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

		if msg := r.URL.Query().Get("error"); msg != "" {
			data.Error = msg
		}
		if msg := r.URL.Query().Get("message"); msg != "" {
			data.Message = msg
		}

		renderWithContent(w, "weather-content", data)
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

func AdminPhotosUploadWebHandler(photoService *services.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(10 << 20)
		file, header, err := r.FormFile("photo")
		if err != nil {
			http.Redirect(w, r, "/admin/photos?error=Failed+to+read+uploaded+file", http.StatusSeeOther)
			return
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			http.Redirect(w, r, "/admin/photos?error=Failed+to+read+uploaded+file", http.StatusSeeOther)
			return
		}

		_, err = photoService.ProcessAndSave(data, header.Filename)
		if err != nil {
			log.Printf("photos: upload failed: %v", err)
			http.Redirect(w, r, "/admin/photos?error=Failed+to+process+photo", http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/admin/photos?message=Photo+uploaded+successfully", http.StatusSeeOther)
	}
}

func AdminPhotosToggleWebHandler(photoService *services.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		_, err := photoService.Toggle(id)
		if err != nil {
			log.Printf("photos: toggle failed: %v", err)
		}
		http.Redirect(w, r, "/admin/photos?message=Photo+toggled", http.StatusSeeOther)
	}
}

func AdminPhotosDeleteWebHandler(photoService *services.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if err := photoService.Delete(id); err != nil {
			log.Printf("photos: delete failed: %v", err)
		}
		http.Redirect(w, r, "/admin/photos?message=Photo+deleted", http.StatusSeeOther)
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
			RailUsername: username,
			RailPassword: password,
		}

		if msg := r.URL.Query().Get("error"); msg != "" {
			data.Error = msg
		}
		if msg := r.URL.Query().Get("message"); msg != "" {
			data.Message = msg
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
			if err := configStore.Set("rail_station_crs", crs); err != nil {
				log.Printf("rail: failed to save station crs: %v", err)
				http.Redirect(w, r, "/admin/rail?error=Failed+to+save+station+code", http.StatusSeeOther)
				return
			}
		}
		if stationName != "" {
			if err := configStore.Set("rail_station_name", stationName); err != nil {
				log.Printf("rail: failed to save station name: %v", err)
				http.Redirect(w, r, "/admin/rail?error=Failed+to+save+station+name", http.StatusSeeOther)
				return
			}
		}
		if username != "" {
			if err := configStore.Set("rail_username", username); err != nil {
				log.Printf("rail: failed to save username: %v", err)
				http.Redirect(w, r, "/admin/rail?error=Failed+to+save+username", http.StatusSeeOther)
				return
			}
		}
		if password != "" {
			if err := configStore.Set("rail_password", password); err != nil {
				log.Printf("rail: failed to save password: %v", err)
				http.Redirect(w, r, "/admin/rail?error=Failed+to+save+password", http.StatusSeeOther)
				return
			}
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

		if msg := r.URL.Query().Get("error"); msg != "" {
			data.Error = msg
		}
		if msg := r.URL.Query().Get("message"); msg != "" {
			data.Message = msg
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

func AdminKilocodePageHandler(configStore *glancedb.ConfigStore, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, _ := configStore.Get("kilocode_api_key")
		data := &pageData{
			Title:          "Kilocode Settings",
			CSRFToken:      csrfToken(r),
			Version:        version,
			KilocodeAPIKey: apiKey,
		}
		if msg := r.URL.Query().Get("error"); msg != "" {
			data.Error = msg
		}
		if msg := r.URL.Query().Get("message"); msg != "" {
			data.Message = msg
		}
		renderWithContent(w, "kilocode-content", data)
	}
}

func AdminKilocodeUpdateHandler(configStore *glancedb.ConfigStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("kilocode: failed to parse form: %v", err)
		}
		apiKey := r.FormValue("api_key")
		if apiKey != "" {
			configStore.Set("kilocode_api_key", apiKey)
		}
		http.Redirect(w, r, "/admin/kilocode?message=Kilocode+settings+updated", http.StatusSeeOther)
	}
}

// sonosZoneLister abstracts Sonos zone discovery for the admin handlers,
// so the page shell handler never needs to block on a scan.
type sonosZoneLister interface {
	ListZones() []string
}

func AdminSonosPageHandler(configStore *glancedb.ConfigStore, sonosService sonosZoneLister, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zone, method, ipRange, timeout := loadSonosConfig(configStore)

		data := &pageData{
			Title:        "Sonos Settings",
			CSRFToken:    csrfToken(r),
			Version:      version,
			SonosZone:    zone,
			SonosMethod:  method,
			SonosIPRange: ipRange,
			SonosTimeout: timeout,
		}

		// Zone discovery is async via /admin/sonos/zones so the shell
		// never blocks on a scan; the template shows a scanning
		// placeholder that the client-side script populates.

		if msg := r.URL.Query().Get("error"); msg != "" {
			data.Error = msg
		}
		if msg := r.URL.Query().Get("message"); msg != "" {
			data.Message = msg
		}

		renderWithContent(w, "sonos-content", data)
	}
}

// AdminSonosZonesHandler returns discovered Sonos zone names as JSON for
// the async population of the Sonos admin page. This endpoint (its own
// request only) blocks until the coalesced scan completes; nil service or
// nil zones yield an empty array, never null.
func AdminSonosZonesHandler(sonosService sonosZoneLister) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zones := []string{}
		if sonosService != nil {
			if list := sonosService.ListZones(); list != nil {
				zones = list
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(struct {
			Zones []string `json:"zones"`
		}{Zones: zones})
	}
}

func AdminSonosUpdateHandler(configStore *glancedb.ConfigStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("sonos: failed to parse form: %v", err)
		}
		zone := strings.TrimSpace(r.FormValue("sonos_zone"))
		method := strings.TrimSpace(r.FormValue("sonos_method"))
		ipRange := strings.TrimSpace(r.FormValue("sonos_ip_range"))
		timeoutStr := strings.TrimSpace(r.FormValue("sonos_timeout"))

		var timeout int
		if timeoutStr != "" {
			v, err := strconv.Atoi(timeoutStr)
			if err != nil || v <= 0 {
				http.Redirect(w, r, "/admin/sonos?error=Timeout+must+be+a+positive+number", http.StatusSeeOther)
				return
			}
			timeout = v
		}

		if method != "" {
			if method != "ssdp" && method != "ip_range" {
				http.Redirect(w, r, "/admin/sonos?error=Discovery+method+must+be+ssdp+or+ip_range", http.StatusSeeOther)
				return
			}
			if err := configStore.Set("sonos_discovery_method", method); err != nil {
				log.Printf("sonos: failed to set method: %v", err)
				http.Redirect(w, r, "/admin/sonos?error=Failed+to+save+method", http.StatusSeeOther)
				return
			}
		}
		if ipRange != "" {
			if err := configStore.Set("sonos_ip_range", ipRange); err != nil {
				log.Printf("sonos: failed to set ip range: %v", err)
				http.Redirect(w, r, "/admin/sonos?error=Failed+to+save+IP+range", http.StatusSeeOther)
				return
			}
		}
		if timeout > 0 {
			if err := configStore.Set("sonos_timeout", strconv.Itoa(timeout)); err != nil {
				log.Printf("sonos: failed to set timeout: %v", err)
				http.Redirect(w, r, "/admin/sonos?error=Failed+to+save+timeout", http.StatusSeeOther)
				return
			}
		}
		if zone != "" {
			if err := configStore.Set("sonos_zone", zone); err != nil {
				log.Printf("sonos: failed to set zone: %v", err)
				http.Redirect(w, r, "/admin/sonos?error=Failed+to+save+zone", http.StatusSeeOther)
				return
			}
		}
		http.Redirect(w, r, "/admin/sonos?message=Sonos+settings+updated", http.StatusSeeOther)
	}
}

func loadSonosConfig(configStore *glancedb.ConfigStore) (zone, method, ipRange string, timeout int) {
	method = "ssdp"
	timeout = 0

	if val, err := configStore.Get("sonos_zone"); err == nil {
		zone = val
	}
	if val, err := configStore.Get("sonos_discovery_method"); err == nil && val != "" {
		method = val
	}
	if val, err := configStore.Get("sonos_ip_range"); err == nil {
		ipRange = val
	}
	if val, err := configStore.Get("sonos_timeout"); err == nil && val != "" {
		if v, err := strconv.Atoi(val); err == nil && v > 0 {
			timeout = v
		}
	}
	return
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
