package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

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

	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		log.Printf("WARNING: database not available: %v", err)
	} else {
		defer db.Close()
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
