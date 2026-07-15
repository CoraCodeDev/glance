package db

import (
	"database/sql"
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func TestConfigStore_GetSet(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping integration test")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS app_config (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT ''
		)
	`); err != nil {
		t.Fatalf("failed to create app_config table: %v", err)
	}
	defer db.Exec("DROP TABLE IF EXISTS app_config")

	store := NewConfigStore(db)

	if err := store.Set("test_key", "test_value"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, err := store.Get("test_key")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "test_value" {
		t.Errorf("expected 'test_value', got %q", val)
	}
}

func TestConfigStore_GetMissing(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping integration test")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS app_config (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT ''
		)
	`); err != nil {
		t.Fatalf("failed to create app_config table: %v", err)
	}
	defer db.Exec("DROP TABLE IF EXISTS app_config")

	store := NewConfigStore(db)

	_, err = store.Get("nonexistent_key")
	if err != sql.ErrNoRows {
		t.Errorf("expected sql.ErrNoRows for missing key, got %v", err)
	}
}

func TestConfigStore_Mset(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping integration test")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS app_config (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT ''
		)
	`); err != nil {
		t.Fatalf("failed to create app_config table: %v", err)
	}
	defer db.Exec("DROP TABLE IF EXISTS app_config")

	store := NewConfigStore(db)

	pairs := map[string]string{
		"k1": "v1",
		"k2": "v2",
		"k3": "v3",
	}
	if err := store.Mset(pairs); err != nil {
		t.Fatalf("Mset failed: %v", err)
	}

	for k, want := range pairs {
		got, err := store.Get(k)
		if err != nil {
			t.Errorf("Get(%q) failed: %v", k, err)
			continue
		}
		if got != want {
			t.Errorf("Get(%q): expected %q, got %q", k, want, got)
		}
	}
}

func TestConfigStore_Upsert(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping integration test")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS app_config (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT ''
		)
	`); err != nil {
		t.Fatalf("failed to create app_config table: %v", err)
	}
	defer db.Exec("DROP TABLE IF EXISTS app_config")

	store := NewConfigStore(db)

	if err := store.Set("upsert_key", "original"); err != nil {
		t.Fatalf("initial Set failed: %v", err)
	}
	if err := store.Set("upsert_key", "updated"); err != nil {
		t.Fatalf("upsert Set failed: %v", err)
	}

	val, _ := store.Get("upsert_key")
	if val != "updated" {
		t.Errorf("expected 'updated' after upsert, got %q", val)
	}
}
