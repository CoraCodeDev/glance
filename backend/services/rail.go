package services

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	glancedb "github.com/CoraCodeDev/glance/db"
)

type Departure struct {
	Service     string `json:"service"`
	Destination string `json:"destination"`
	Scheduled   string `json:"scheduled"`
	Expected    string `json:"expected"`
	Platform    string `json:"platform"`
	Status      string `json:"status"`
}

type RailData struct {
	StationName string      `json:"station_name"`
	Departures  []Departure `json:"departures"`
}

type RailService struct {
	client      *http.Client
	configStore *glancedb.ConfigStore
	apiKey      string
	stationCRS  string
	stationName string

	mu       sync.RWMutex
	cache    *RailData
	cachedAt time.Time
	ttl      time.Duration
}

func NewRailService(configStore *glancedb.ConfigStore) *RailService {
	ttl := 60 * time.Second

	stationCRS := configVal(configStore, "rail_station_crs", "MAN")
	stationName := configVal(configStore, "rail_station_name", "Manchester Piccadilly")
	apiKey, _ := configStore.Get("rail_api_key")

	return &RailService{
		client:      &http.Client{Timeout: 10 * time.Second},
		configStore: configStore,
		apiKey:      apiKey,
		stationCRS:  stationCRS,
		stationName: stationName,
		ttl:         ttl,
	}
}

func configVal(store *glancedb.ConfigStore, key, fallback string) string {
	if store == nil {
		return fallback
	}
	val, err := store.Get(key)
	if err != nil || val == "" {
		return fallback
	}
	return val
}

func (r *RailService) GetDepartures() (*RailData, error) {
	r.mu.RLock()
	if r.cache != nil && time.Since(r.cachedAt) < r.ttl {
		data := *r.cache
		r.mu.RUnlock()
		return &data, nil
	}
	r.mu.RUnlock()

	data, err := r.fetch()
	if err != nil {
		r.mu.RLock()
		if r.cache != nil {
			cached := *r.cache
			r.mu.RUnlock()
			return &cached, nil
		}
		r.mu.RUnlock()
		return nil, err
	}

	r.mu.Lock()
	r.cache = data
	r.cachedAt = time.Now()
	r.mu.Unlock()

	return data, nil
}

func (r *RailService) fetch() (*RailData, error) {
	if r.apiKey == "" {
		return nil, fmt.Errorf("rail_api_key not configured")
	}

	soapBody := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
 xmlns:ldb="http://thalesgroup.com/RTTI/2017-10-01/ldb/"
 xmlns:typ="http://thalesgroup.com/RTTI/2017-10-01/ldb/types">
  <soap:Header>
    <typ:AccessToken>
      <typ:TokenValue>%s</typ:TokenValue>
    </typ:AccessToken>
  </soap:Header>
  <soap:Body>
    <ldb:GetDepartureBoardRequest>
      <ldb:crs>%s</ldb:crs>
      <ldb:numRows>5</ldb:numRows>
    </ldb:GetDepartureBoardRequest>
  </soap:Body>
</soap:Envelope>`, r.apiKey, r.stationCRS)

	url := "https://lite.realtime.nationalrail.co.uk/OpenLDBWS/ldb11.asmx"

	req, err := http.NewRequest("POST", url, strings.NewReader(soapBody))
	if err != nil {
		return nil, fmt.Errorf("rail request failed: %w", err)
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://thalesgroup.com/RTTI/2017-10-01/ldb/GetDepartureBoard")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("rail API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("rail read failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rail API returned status %d: %s", resp.StatusCode, string(body))
	}

	return r.parseSOAP(body)
}

func (r *RailService) parseSOAP(body []byte) (*RailData, error) {
	var soapEnvelope struct {
		XMLName xml.Name `xml:"Envelope"`
		Body    struct {
			GetDepartureBoardResponse struct {
				DepartureBoard struct {
					LocationName string `xml:"locationName"`
					CRS          string `xml:"crs"`
					TrainServices struct {
						Services []struct {
							STD        string `xml:"std"`
							ETD        string `xml:"etd"`
							Platform   string `xml:"platform"`
							Operator   string `xml:"operator"`
							ServiceID  string `xml:"serviceID"`
							Destination struct {
								LocationName string `xml:"locationName"`
							} `xml:"destination"`
						} `xml:"service"`
					} `xml:"trainServices"`
				} `xml:"GetStationBoardResult>trainServices"`
			} `xml:"GetDepartureBoardResponse"`
		} `xml:"Body"`
	}

	if err := xml.Unmarshal(body, &soapEnvelope); err != nil {
		return nil, fmt.Errorf("rail XML parse failed: %w", err)
	}

	board := soapEnvelope.Body.GetDepartureBoardResponse.DepartureBoard

	stationName := board.LocationName
	if stationName == "" {
		stationName = r.stationName
	}

	departures := make([]Departure, 0)
	for _, svc := range board.TrainServices.Services {
		if svc.STD == "" {
			continue
		}

		dest := svc.Destination.LocationName
		if dest == "" {
			continue
		}

		status := "On time"
		expected := svc.STD
		if svc.ETD != "" && svc.ETD != "On time" {
			status = "Delayed"
			expected = svc.ETD
		} else if svc.ETD != "" && svc.ETD == "On time" {
			expected = svc.STD
		}

		if svc.STD == "Cancelled" || svc.ETD == "Cancelled" {
			status = "Cancelled"
			expected = "--:--"
		}

		scheduled, err := formatRailTime(svc.STD)
		if err != nil {
			continue
		}

		expectedDisp, _ := formatRailTime(expected)

		platform := svc.Platform
		if platform == "" {
			platform = "-"
		}

		departures = append(departures, Departure{
			Service:     svc.ServiceID,
			Destination: dest,
			Scheduled:   scheduled,
			Expected:    expectedDisp,
			Platform:    platform,
			Status:      status,
		})
	}

	sort.Slice(departures, func(i, j int) bool {
		if departures[i].Scheduled == departures[j].Scheduled {
			return departures[i].Platform < departures[j].Platform
		}
		return departures[i].Scheduled < departures[j].Scheduled
	})

	if r.stationName == "" || r.stationName == r.stationCRS {
		r.stationName = stationName
	}

	return &RailData{
		StationName: stationName,
		Departures:  departures,
	}, nil
}

func formatRailTime(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "--:--" {
		return "--:--", nil
	}

	parts := strings.Split(raw, ":")
	if len(parts) != 2 {
		return raw, nil
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return raw, nil
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return raw, nil
	}

	return fmt.Sprintf("%02d:%02d", hour, minute), nil
}
