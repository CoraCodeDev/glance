package services

import (
	"testing"
)

func TestMapWMOCode(t *testing.T) {
	tests := []struct {
		code         int
		expectedIcon string
		expectedCond string
	}{
		{0, "sun", "Clear"},
		{1, "partly-cloudy", "Mainly Clear"},
		{2, "partly-cloudy", "Partly Cloudy"},
		{3, "cloud", "Overcast"},
		{45, "cloud", "Fog"},
		{48, "cloud", "Fog"},
		{51, "drizzle", "Drizzle"},
		{55, "drizzle", "Drizzle"},
		{61, "rain", "Rain"},
		{65, "rain", "Rain"},
		{71, "snow", "Snowfall"},
		{75, "snow", "Snowfall"},
		{77, "snow", "Snow Grains"},
		{80, "rain", "Rain Showers"},
		{82, "rain", "Rain Showers"},
		{85, "snow", "Snow Showers"},
		{86, "snow", "Snow Showers"},
		{95, "thunderstorm", "Thunderstorm"},
		{99, "thunderstorm", "Thunderstorm"},
		{100, "cloud", "Unknown"},
		{200, "cloud", "Unknown"},
		{-1, "cloud", "Unknown"},
	}

	for _, tt := range tests {
		icon, cond := mapWMOCode(tt.code)
		if icon != tt.expectedIcon {
			t.Errorf("mapWMOCode(%d) icon = %q, want %q", tt.code, icon, tt.expectedIcon)
		}
		if cond != tt.expectedCond {
			t.Errorf("mapWMOCode(%d) condition = %q, want %q", tt.code, cond, tt.expectedCond)
		}
	}
}
