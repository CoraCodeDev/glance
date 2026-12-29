package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	glancedb "github.com/CoraCodeDev/glance/db"
	"github.com/CoraCodeDev/glance/handlers"
	"github.com/CoraCodeDev/glance/middleware"
	"github.com/CoraCodeDev/glance/services"
)

var Version = "dev"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")

	var db *sqlx.DB

	if databaseURL != "" {
		var err error
		db, err = sqlx.Connect("postgres", databaseURL)
		if err != nil {
			log.Printf("WARNING: database connection failed: %v", err)
			db = nil
		} else {
			defer db.Close()

			dbName := glancedb.ParseDBName(databaseURL)
			if err := glancedb.RunMigrations(db.DB, dbName); err != nil {
				log.Fatalf("database migration failed: %v", err)
			}
		}
	}

	configStore := glancedb.NewConfigStore(db)

	r := chi.NewRouter()

	weatherService := services.NewWeatherService(configStore)
	var photoService *services.PhotoService
	if db != nil {
		photoService = services.NewPhotoService(db, "data/photos")
	}
	sonosService := services.NewSonosService(configStore)
	railService := services.NewRailService(configStore)
	calendarService := services.NewCalendarService(configStore)
	kilocodeService := services.NewKilocodeService(configStore)

	r.Get("/health", handlers.HealthHandler(db))

	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.APIKey)
		r.Get("/version", handlers.VersionHandler(Version))
		r.Get("/panels", handlers.PanelsHandler(db))
		r.Get("/panel/weather", handlers.WeatherPanelHandler(weatherService))
		r.Get("/panel/photo", handlers.PhotoPanelHandler(photoService))
		r.Get("/panel/sonos", handlers.SonosPanelHandler(sonosService))
		r.Get("/panel/rail", handlers.RailPanelHandler(railService))
		r.Get("/panel/calendar", handlers.CalendarPanelHandler(calendarService))
		r.Get("/panel/kilocode", handlers.KilocodePanelHandler(kilocodeService))
		r.Get("/sonos/art/{id}", handlers.SonosArtHandler(sonosService))
	})

	r.Route("/admin", func(r chi.Router) {
		r.Use(middleware.WebSession)
		r.Use(middleware.CSRF)
		r.Get("/", handlers.AdminDashboardHandler(db, Version))
		r.Post("/login", handlers.AdminLoginHandler())
		r.Get("/photos", handlers.AdminPhotosPageHandler(db, Version))
		r.Get("/panels", handlers.AdminPanelsPageHandler(db, Version))
		r.Get("/weather", handlers.AdminWeatherPageHandler(configStore, Version))
		r.Get("/rail", handlers.AdminRailPageHandler(configStore, Version))
		r.Get("/calendar", handlers.AdminCalendarPageHandler(configStore, Version))
		r.Get("/kilocode", handlers.AdminKilocodePageHandler(configStore, Version))
		r.Get("/sonos", handlers.AdminSonosPageHandler(configStore, sonosService, Version))
		r.Get("/sonos/zones", handlers.AdminSonosZonesHandler(sonosService))
		r.Get("/photo/{id}", handlers.AdminPhotoPreviewHandler(photoService))

		r.Post("/photos/upload", handlers.AdminPhotosUploadWebHandler(photoService))
		r.Post("/photos/{id}/toggle", handlers.AdminPhotosToggleWebHandler(photoService))
		r.Post("/photos/{id}/delete", handlers.AdminPhotosDeleteWebHandler(photoService))

		r.Post("/panels/update", handlers.AdminPanelsUpdateHandler(db))
		r.Post("/weather/update", handlers.AdminWeatherUpdateHandler(configStore))
		r.Post("/rail/update", handlers.AdminRailUpdateHandler(configStore))
		r.Post("/calendar/update", handlers.AdminCalendarUpdateHandler(configStore))
		r.Post("/kilocode/update", handlers.AdminKilocodeUpdateHandler(configStore))
		r.Post("/sonos/update", handlers.AdminSonosUpdateHandler(configStore))
	})

	r.Route("/admin/api", func(r chi.Router) {
		r.Use(middleware.APIKey)
		r.Get("/photos", handlers.AdminPhotosListHandler(photoService))
		r.Post("/photos", handlers.AdminPhotosUploadHandler(photoService))
		r.Delete("/photos/{id}", handlers.AdminPhotosDeleteHandler(photoService))
		r.Put("/photos/{id}/toggle", handlers.AdminPhotosToggleHandler(photoService))
	})

	fileServer := http.FileServer(http.Dir("static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Glance backend starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
