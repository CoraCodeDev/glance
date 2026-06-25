package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	glancedb "github.com/CoraCodeDev/glance/db"
	"github.com/CoraCodeDev/glance/handlers"
	"github.com/CoraCodeDev/glance/middleware"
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

			dbName := parseDBName(databaseURL)
			if err := glancedb.RunMigrations(db.DB, dbName); err != nil {
				log.Printf("WARNING: database migration failed: %v", err)
			}
		}
	}

	r := chi.NewRouter()

	r.Get("/health", handlers.HealthHandler(db))

	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.APIKey)
		r.Get("/version", handlers.VersionHandler(Version))
	})

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Glance backend starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

func parseDBName(url string) string {
	parts := strings.Split(url, "/")
	if len(parts) < 2 {
		return "glance"
	}
	last := parts[len(parts)-1]
	if idx := strings.Index(last, "?"); idx >= 0 {
		last = last[:idx]
	}
	return last
}
