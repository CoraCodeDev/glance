package services

import (
	"strings"
	"testing"
)

func TestRailServiceGetDepartures_NoCredentials(t *testing.T) {
	rs := &RailService{stationCRS: "MAN", stationName: "Manchester"}
	data, err := rs.GetDepartures()
	if err == nil {
		t.Error("expected error when no credentials configured")
	}
	if data != nil {
		t.Error("expected nil data when no credentials")
	}
	if err != nil && !strings.Contains(err.Error(), "credentials") {
		t.Errorf("expected error message to mention credentials, got: %v", err)
	}
}

func TestParseLDBWSResponse(t *testing.T) {
	rs := &RailService{stationName: "Manchester Piccadilly", stationCRS: "MAN"}

	jsonBody := `{
		"locationName": "Manchester Piccadilly",
		"crs": "MAN",
		"trainServices": [
			{
				"std": "10:30",
				"etd": "On time",
				"platform": "1",
				"operator": "Northern",
				"serviceID": "ABC123",
				"isCancelled": false,
				"destination": [{"locationName": "Liverpool Lime Street"}]
			},
			{
				"std": "10:45",
				"etd": "10:50",
				"platform": "2",
				"operator": "Avanti West Coast",
				"serviceID": "XYZ789",
				"isCancelled": false,
				"destination": [{"locationName": "London Euston"}]
			},
			{
				"std": "11:00",
				"etd": "Cancelled",
				"platform": "3",
				"operator": "TransPennine Express",
				"serviceID": "DEF456",
				"isCancelled": true,
				"destination": [{"locationName": "York"}]
			}
		]
	}`

	data, err := rs.parseResponse([]byte(jsonBody))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if data.StationName != "Manchester Piccadilly" {
		t.Errorf("expected station 'Manchester Piccadilly', got %q", data.StationName)
	}

	if len(data.Departures) != 3 {
		t.Fatalf("expected 3 departures, got %d", len(data.Departures))
	}

	d1 := data.Departures[0]
	if d1.Status != "On time" {
		t.Errorf("departure 1: expected 'On time', got %q", d1.Status)
	}
	if d1.Platform != "1" {
		t.Errorf("departure 1: expected platform 1, got %q", d1.Platform)
	}
	if d1.Destination != "Liverpool Lime Street" {
		t.Errorf("departure 1: expected 'Liverpool Lime Street', got %q", d1.Destination)
	}

	d2 := data.Departures[1]
	if d2.Status != "Delayed" {
		t.Errorf("departure 2: expected 'Delayed', got %q", d2.Status)
	}
	if d2.Expected != "10:50" {
		t.Errorf("departure 2: expected etd '10:50', got %q", d2.Expected)
	}

	d3 := data.Departures[2]
	if d3.Status != "Cancelled" {
		t.Errorf("departure 3: expected 'Cancelled', got %q", d3.Status)
	}
	if d3.Expected != "--:--" {
		t.Errorf("departure 3: expected '--:--', got %q", d3.Expected)
	}
}

func TestParseLDBWSResponse_Empty(t *testing.T) {
	rs := &RailService{stationName: "Empty Station", stationCRS: "EMP"}

	jsonBody := `{
		"locationName": "Empty Station",
		"crs": "EMP",
		"trainServices": []
	}`

	data, err := rs.parseResponse([]byte(jsonBody))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data.Departures) != 0 {
		t.Errorf("expected 0 departures, got %d", len(data.Departures))
	}
}
