package db

import (
	"testing"
)

func TestParseDBName(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected string
	}{
		{"standard url", "postgres://user:pass@host:5432/mydb?sslmode=disable", "mydb"},
		{"no query params", "postgres://user:pass@host:5432/mydb", "mydb"},
		{"no credentials", "postgres://host/dbname", "dbname"},
		{"empty string", "", "glance"},
		{"no path", "postgres://host:5432", "glance"},
		{"trailing slash", "postgres://host/mydb/", "mydb"},
		{"localhost", "postgres://glance:password@db:5432/glance?sslmode=disable", "glance"},
		{"complex params", "postgres://user:pass@host:5432/dbname?sslmode=disable&connect_timeout=5", "dbname"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseDBName(tt.url)
			if result != tt.expected {
				t.Errorf("ParseDBName(%q) = %q, want %q", tt.url, result, tt.expected)
			}
		})
	}
}
