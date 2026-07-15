package services

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestFormatRailTime(t *testing.T) {
	tests := []struct {
		Name     string
		Input    string
		Expected string
	}{
		{"valid time", "14:30", "14:30"},
		{"single digit hour", "09:05", "09:05"},
		{"blank", "", "--:--"},
		{"empty symbols", "--:--", "--:--"},
		{"spaces trimmed", " 10:45 ", "10:45"},
		{"already formatted", "23:59", "23:59"},
		{"plain string preserved", "Cancelled", "Cancelled"},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			result, err := formatRailTime(tt.Input)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if result != tt.Expected {
				t.Errorf("expected %q, got %q", tt.Expected, result)
			}
		})
	}
}

func TestParseSOAP(t *testing.T) {
	soapXML := `<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <GetDepartureBoardResponse xmlns="http://thalesgroup.com/RTTI/2017-10-01/ldb/">
      <GetStationBoardResult>
        <trainServices>
          <locationName>Test Station</locationName>
          <crs>TST</crs>
          <service>
            <std>10:30</std>
            <etd>On time</etd>
            <platform>1</platform>
            <operator>AW</operator>
            <serviceID>12345</serviceID>
            <destination>
              <locationName>Destination A</locationName>
            </destination>
          </service>
          <service>
            <std>10:45</std>
            <etd>10:50</etd>
            <platform>2</platform>
            <operator>AW</operator>
            <serviceID>12346</serviceID>
            <destination>
              <locationName>Destination B</locationName>
            </destination>
          </service>
          <service>
            <std>Cancelled</std>
            <etd>Cancelled</etd>
            <platform/>
            <operator>AW</operator>
            <serviceID>12347</serviceID>
            <destination>
              <locationName>Destination C</locationName>
            </destination>
          </service>
        </trainServices>
      </GetStationBoardResult>
    </GetDepartureBoardResponse>
  </soap:Body>
</soap:Envelope>`

	type serviceInfo struct {
		STD        string `xml:"std"`
		ETD        string `xml:"etd"`
		Platform   string `xml:"platform"`
		Operator   string `xml:"operator"`
		ServiceID  string `xml:"serviceID"`
		Destination struct {
			LocationName string `xml:"locationName"`
		} `xml:"destination"`
	}
	type boardInfo struct {
		LocationName string        `xml:"locationName"`
		CRS          string        `xml:"crs"`
		Services     []serviceInfo `xml:"service"`
	}

	type responseInfo struct {
		Board boardInfo `xml:"GetStationBoardResult>trainServices"`
	}

	var soapEnvelope struct {
		XMLName xml.Name `xml:"Envelope"`
		Body    struct {
			Resp responseInfo `xml:"GetDepartureBoardResponse"`
		} `xml:"Body"`
	}

	if err := xml.Unmarshal([]byte(soapXML), &soapEnvelope); err != nil {
		t.Fatalf("failed to unmarshal test SOAP: %v", err)
	}

	board := soapEnvelope.Body.Resp.Board

	if board.LocationName != "Test Station" {
		t.Errorf("expected station 'Test Station', got %q", board.LocationName)
	}
	if board.CRS != "TST" {
		t.Errorf("expected CRS 'TST', got %q", board.CRS)
	}
	if len(board.Services) != 3 {
		t.Fatalf("expected 3 services, got %d", len(board.Services))
	}

	s1 := board.Services[0]
	if s1.STD != "10:30" {
		t.Errorf("service 1 STD: expected 10:30, got %s", s1.STD)
	}
	if s1.Destination.LocationName != "Destination A" {
		t.Errorf("service 1 destination: expected Destination A, got %s", s1.Destination.LocationName)
	}
	if s1.Platform != "1" {
		t.Errorf("service 1 platform: expected 1, got %s", s1.Platform)
	}

	s2 := board.Services[1]
	if s2.ETD != "10:50" {
		t.Errorf("service 2 ETD: expected 10:50, got %s", s2.ETD)
	}


	s3 := board.Services[2]
	if s3.STD != "Cancelled" {
		t.Errorf("service 3 STD: expected Cancelled, got %s", s3.STD)
	}
	if s3.Platform != "" {
		t.Errorf("service 3 platform: expected empty, got %s", s3.Platform)
	}
}

func TestRailServiceGetDepartures_NoAPIKey(t *testing.T) {
	rs := &RailService{stationCRS: "MAN", stationName: "Manchester"}
	data, err := rs.GetDepartures()
	if err == nil {
		t.Error("expected error when no API key configured")
	}
	if data != nil {
		t.Error("expected nil data when no API key")
	}
	if err != nil && !strings.Contains(err.Error(), "rail_api_key") {
		t.Errorf("expected error message to mention api key, got: %v", err)
	}
}
