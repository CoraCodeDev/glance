package db

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrations embed.FS

func RunMigrations(db *sql.DB, databaseName string) error {
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("failed to create migration source: %w", err)
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{
		DatabaseName: databaseName,
	})
	if err != nil {
		return fmt.Errorf("failed to create postgres driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, databaseName, driver)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("database migrations applied successfully")
	return nil
}

func ParseDBName(url string) string {
	if url == "" {
		return "glance"
	}

	afterProtocol := url
	if protoIdx := strings.Index(url, "://"); protoIdx >= 0 {
		afterProtocol = url[protoIdx+3:]
	}
	afterProtocol = strings.TrimRight(afterProtocol, "/")

	slashIdx := strings.LastIndex(afterProtocol, "/")
	if slashIdx >= 0 {
		path := afterProtocol[slashIdx+1:]
		if qIdx := strings.Index(path, "?"); qIdx >= 0 {
			path = path[:qIdx]
		}
		if path != "" {
			return path
		}
	}

	return "glance"
}
