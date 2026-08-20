package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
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
	username    string
	password    string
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
	username := configVal(configStore, "rail_username", "")
	password := configVal(configStore, "rail_password", "")

	return &RailService{
		client:      &http.Client{Timeout: 10 * time.Second},
		configStore: configStore,
		username:    username,
		password:    password,
		stationCRS:  stationCRS,
		stationName: stationName,
		ttl:         ttl,
	}
}

// IsConfigured reports whether rail credentials are present in the config
// store. Used to distinguish "not set up" from upstream API failures.
func (r *RailService) IsConfigured() bool {
	username := configVal(r.configStore, "rail_username", "")
	password := configVal(r.configStore, "rail_password", "")
	return username != "" && password != ""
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
		log.Printf("rail: fetch error: %v", err)
		r.mu.RLock()
		if r.cache != nil && time.Since(r.cachedAt) < 10*time.Minute {
			cached := *r.cache
			r.mu.RUnlock()
			log.Printf("rail: returning cached data (%.0fs old)", time.Since(r.cachedAt).Seconds())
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
	username := configVal(r.configStore, "rail_username", "")
	password := configVal(r.configStore, "rail_password", "")
	stationCRS := configVal(r.configStore, "rail_station_crs", "MAN")

	if username == "" || password == "" {
		return nil, fmt.Errorf("rail credentials not configured")
	}

	url := fmt.Sprintf(
		"https://api1.raildata.org.uk/1010-live-departure-board-dep1_2/LDBWS/api/20220120/GetDepartureBoard/%s?numRows=5",
		stationCRS,
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("rail request failed: %w", err)
	}

	req.Header.Set("x-apikey", username)
	req.Header.Set("Accept", "application/json")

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

	return r.parseResponse(body)
}

func (r *RailService) parseResponse(body []byte) (*RailData, error) {
	var board struct {
		LocationName  string `json:"locationName"`
		CRS           string `json:"crs"`
		TrainServices []struct {
			STD         string `json:"std"`
			ETD         string `json:"etd"`
			Platform    string `json:"platform"`
			Operator    string `json:"operator"`
			ServiceID   string `json:"serviceID"`
			IsCancelled bool   `json:"isCancelled"`
			Destination []struct {
				LocationName string `json:"locationName"`
			} `json:"destination"`
		} `json:"trainServices"`
	}

	if err := json.Unmarshal(body, &board); err != nil {
		return nil, fmt.Errorf("rail JSON parse failed: %w", err)
	}

	stationName := board.LocationName
	if stationName == "" {
		stationName = r.stationName
	}

	departures := make([]Departure, 0)
	for _, svc := range board.TrainServices {
		if svc.STD == "" {
			continue
		}

		dest := ""
		if len(svc.Destination) > 0 {
			dest = svc.Destination[0].LocationName
		}
		if dest == "" {
			continue
		}

		status := "On time"
		expected := svc.STD

		if svc.IsCancelled {
			status = "Cancelled"
			expected = "--:--"
		} else if svc.ETD != "" && svc.ETD != "On time" {
			status = "Delayed"
			expected = svc.ETD
		} else if svc.ETD != "" && svc.ETD == "On time" {
			expected = svc.STD
		}

		platform := svc.Platform
		if platform == "" {
			platform = "-"
		}

		departures = append(departures, Departure{
			Service:     svc.ServiceID,
			Destination: dest,
			Scheduled:   svc.STD,
			Expected:    expected,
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
