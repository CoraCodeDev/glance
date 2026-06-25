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

func TestGetArt_PathTraversal(t *testing.T) {
	s := NewSonosService()

	tests := []string{
		"../../../etc/passwd",
		"..\\..\\windows\\system32\\config",
		"../../some/dir/test",
		"/etc/passwd",
		" ",
		"not-a-uuid",
	}

	for _, artID := range tests {
		t.Run(artID, func(t *testing.T) {
			_, err := s.GetArt(artID)
			if err == nil {
				t.Errorf("expected error for path traversal artID %q, got nil", artID)
			}
		})
	}
}

func TestGetArt_ValidUUID(t *testing.T) {
	s := NewSonosService()
	_, err := s.GetArt("550e8400-e29b-41d4-a716-446655440000")
	if err == nil {
		return
	}
	if err.Error() == "invalid art ID" {
		t.Errorf("valid UUID was rejected: %v", err)
	}
}
