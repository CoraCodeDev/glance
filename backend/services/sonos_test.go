package services

import (
	"testing"
)

func TestParseSonosDuration(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"00:00:00", 0},
		{"00:01:30", 90},
		{"01:00:00", 3600},
		{"01:30:00", 5400},
		{"02:03:04", 7384},
		{"", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseSonosDuration(tt.input)
			if result != tt.expected {
				t.Errorf("parseSonosDuration(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}
