package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type WeatherData struct {
	TempCelsius   float64        `json:"temp"`
	ConditionText string         `json:"condition"`
	IconCode      string         `json:"icon_code"`
	HighCelsius   float64        `json:"high"`
	LowCelsius    float64        `json:"low"`
	LocationName  string         `json:"location"`
	Forecast      []ForecastDay  `json:"forecast"`
}

type ForecastDay struct {
	Label string  `json:"label"`
	High  float64 `json:"high"`
	Low   float64 `json:"low"`
	Icon  string  `json:"icon"`
}

type WeatherService struct {
	client    *http.Client
	latitude  float64
	longitude float64
	location  string

	mu       sync.RWMutex
	cache    *WeatherData
	cachedAt time.Time
	ttl      time.Duration
}

func NewWeatherService() *WeatherService {
	loadConfigFile()

	lat, _ := strconv.ParseFloat(os.Getenv("WEATHER_LATITUDE"), 64)
	if lat == 0 {
		lat = 53.4830
	}

	lon, _ := strconv.ParseFloat(os.Getenv("WEATHER_LONGITUDE"), 64)
	if lon == 0 {
		lon = -2.2931
	}

	ttl := 30 * time.Minute
	if ttlStr := os.Getenv("WEATHER_CACHE_TTL"); ttlStr != "" {
		if d, err := time.ParseDuration(ttlStr); err == nil {
			ttl = d
		}
	}

	location := os.Getenv("WEATHER_LOCATION")
	if location == "" {
		location = "Salford"
	}

	return &WeatherService{
		client:    &http.Client{Timeout: 10 * time.Second},
		latitude:  lat,
		longitude: lon,
		location:  location,
		ttl:       ttl,
	}
}

func loadConfigFile() {
	data, err := os.ReadFile("data/weather.env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

func (w *WeatherService) GetWeather() (*WeatherData, error) {
	w.mu.RLock()
	if w.cache != nil && time.Since(w.cachedAt) < w.ttl {
		data := *w.cache
		w.mu.RUnlock()
		return &data, nil
	}
	w.mu.RUnlock()

	data, err := w.fetch()
	if err != nil {
		w.mu.RLock()
		if w.cache != nil {
			dataCopy := *w.cache
			w.mu.RUnlock()
			return &dataCopy, nil
		}
		w.mu.RUnlock()
		return nil, err
	}

	w.mu.Lock()
	w.cache = data
	w.cachedAt = time.Now()
	w.mu.Unlock()

	return data, nil
}

func (w *WeatherService) fetch() (*WeatherData, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,weather_code&daily=weather_code,temperature_2m_max,temperature_2m_min&timezone=auto&forecast_days=4",
		w.latitude, w.longitude,
	)

	resp, err := w.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("weather request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	var result struct {
		Current struct {
			Temperature2M float64 `json:"temperature_2m"`
			WeatherCode   int     `json:"weather_code"`
		} `json:"current"`
		Daily struct {
			Time             []string  `json:"time"`
			WeatherCode     []int     `json:"weather_code"`
			Temperature2MMax []float64 `json:"temperature_2m_max"`
			Temperature2MMin []float64 `json:"temperature_2m_min"`
		} `json:"daily"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode weather response: %w", err)
	}

	iconCode, condition := mapWMOCode(result.Current.WeatherCode)

	high := 0.0
	low := 0.0
	if len(result.Daily.Temperature2MMax) > 0 {
		high = result.Daily.Temperature2MMax[0]
	}
	if len(result.Daily.Temperature2MMin) > 0 {
		low = result.Daily.Temperature2MMin[0]
	}

	forecast := make([]ForecastDay, 0)
	for i := 0; i < len(result.Daily.Time) && i < 4; i++ {
		dayHigh := 0.0
		dayLow := 0.0
		if i < len(result.Daily.Temperature2MMax) {
			dayHigh = result.Daily.Temperature2MMax[i]
		}
		if i < len(result.Daily.Temperature2MMin) {
			dayLow = result.Daily.Temperature2MMin[i]
		}
		dayIcon := "cloud"
		if i < len(result.Daily.WeatherCode) {
			dayIcon, _ = mapWMOCode(result.Daily.WeatherCode[i])
		}

		label := "Day"
		if t, err := time.Parse("2006-01-02", result.Daily.Time[i]); err == nil {
			label = t.Format("Mon")
		} else if t, err := time.Parse("2006-01-02T15:04:05-07:00", result.Daily.Time[i]); err == nil {
			label = t.Format("Mon")
		}

		forecast = append(forecast, ForecastDay{
			Label: label,
			High:  dayHigh,
			Low:   dayLow,
			Icon:  dayIcon,
		})
	}

	return &WeatherData{
		TempCelsius:   result.Current.Temperature2M,
		ConditionText: condition,
		IconCode:      iconCode,
		HighCelsius:   high,
		LowCelsius:    low,
		LocationName:  w.location,
		Forecast:      forecast,
	}, nil
}

func mapWMOCode(code int) (icon string, condition string) {
	switch {
	case code == 0:
		return "sun", "Clear"
	case code == 1:
		return "partly-cloudy", "Mainly Clear"
	case code == 2:
		return "partly-cloudy", "Partly Cloudy"
	case code == 3:
		return "cloud", "Overcast"
	case code >= 45 && code <= 48:
		return "cloud", "Fog"
	case code >= 51 && code <= 55:
		return "rain", "Drizzle"
	case code >= 56 && code <= 57:
		return "rain", "Freezing Drizzle"
	case code >= 61 && code <= 65:
		return "rain", "Rain"
	case code >= 66 && code <= 67:
		return "rain", "Freezing Rain"
	case code >= 71 && code <= 75:
		return "snow", "Snowfall"
	case code == 77:
		return "snow", "Snow Grains"
	case code >= 80 && code <= 82:
		return "rain", "Rain Showers"
	case code >= 85 && code <= 86:
		return "snow", "Snow Showers"
	case code >= 95 && code <= 99:
		return "thunderstorm", "Thunderstorm"
	default:
		return "cloud", "Unknown"
	}
}
