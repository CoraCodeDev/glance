package services

import (
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	glancedb "github.com/CoraCodeDev/glance/db"
)

type CalendarEvent struct {
	Title    string `json:"title"`
	Start    string `json:"start"`
	End      string `json:"end"`
	AllDay   bool   `json:"all_day"`
	Location string `json:"location"`
}

type CalendarData struct {
	Name   string          `json:"name"`
	Events []CalendarEvent `json:"events"`
}

type CalendarService struct {
	client      *http.Client
	configStore *glancedb.ConfigStore
	icsURL      string
	calendarName string

	mu       sync.RWMutex
	cache    *CalendarData
	cachedAt time.Time
	ttl      time.Duration
}

func NewCalendarService(configStore *glancedb.ConfigStore) *CalendarService {
	icsURL, _ := configStore.Get("calendar_ics_url")
	name, _ := configStore.Get("calendar_name")
	if name == "" {
		name = "Calendar"
	}

	return &CalendarService{
		client:       &http.Client{Timeout: 10 * time.Second},
		configStore:  configStore,
		icsURL:       icsURL,
		calendarName: name,
		ttl:          1 * time.Minute,
	}
}

func (s *CalendarService) GetEvents() (*CalendarData, error) {
	s.mu.RLock()
	if s.cache != nil && time.Since(s.cachedAt) < s.ttl {
		data := *s.cache
		s.mu.RUnlock()
		return &data, nil
	}
	s.mu.RUnlock()

	s.refreshConfig()
	data, err := s.fetch()
	if err != nil {
		s.mu.RLock()
		if s.cache != nil {
			cached := *s.cache
			s.mu.RUnlock()
			return &cached, nil
		}
		s.mu.RUnlock()
		return nil, err
	}

	s.mu.Lock()
	s.cache = data
	s.cachedAt = time.Now()
	s.mu.Unlock()

	return data, nil
}

func (s *CalendarService) refreshConfig() {
	if icsURL, err := s.configStore.Get("calendar_ics_url"); err == nil && icsURL != "" {
		s.icsURL = icsURL
	}
	if name, err := s.configStore.Get("calendar_name"); err == nil && name != "" {
		s.calendarName = name
	}
}

func (s *CalendarService) fetch() (*CalendarData, error) {
	if s.icsURL == "" {
		return nil, fmt.Errorf("calendar ICS URL not configured")
	}

	resp, err := s.client.Get(s.icsURL)
	if err != nil {
		return nil, fmt.Errorf("calendar fetch failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("calendar returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("calendar read failed: %w", err)
	}

	events := parseICS(string(body))
	return &CalendarData{
		Name:   s.calendarName,
		Events: events,
	}, nil
}

func parseICS(ics string) []CalendarEvent {
	events := make([]CalendarEvent, 0)
	now := time.Now()

	var current *CalendarEvent

	lines := strings.Split(ics, "\n")
	inEvent := false

	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r")

		if strings.HasPrefix(line, " ") && i > 0 {
			prev := strings.TrimRight(lines[i-1], "\r")
			line = prev + strings.TrimLeft(line, " ")
		}

		if strings.HasPrefix(line, "BEGIN:VEVENT") {
			inEvent = true
			current = &CalendarEvent{}
			continue
		}

		if strings.HasPrefix(line, "END:VEVENT") {
			inEvent = false
			if current != nil && current.Title != "" && current.Start != "" {
				events = append(events, *current)
			}
			current = nil
			continue
		}

		if !inEvent || current == nil {
			continue
		}

		if strings.HasPrefix(line, "SUMMARY:") {
			current.Title = unescapeICS(line[len("SUMMARY:"):])
		} else if strings.HasPrefix(line, "DTSTART;VALUE=DATE:") {
			current.AllDay = true
			current.Start = line[len("DTSTART;VALUE=DATE:"):]
		} else if strings.HasPrefix(line, "DTSTART:") {
			current.Start = line[len("DTSTART:"):]
		} else if strings.HasPrefix(line, "DTEND;VALUE=DATE:") {
			current.End = line[len("DTEND;VALUE=DATE:"):]
		} else if strings.HasPrefix(line, "DTEND:") {
			current.End = line[len("DTEND:"):]
		} else if strings.HasPrefix(line, "LOCATION:") {
			current.Location = unescapeICS(line[len("LOCATION:"):])
		}
	}

	if current != nil && current.Title != "" && current.Start != "" {
		events = append(events, *current)
	}

	events = filterUpcoming(events, now)

	sort.Slice(events, func(i, j int) bool {
		return events[i].Start < events[j].Start
	})

	if len(events) > 10 {
		events = events[:10]
	}

	return events
}

func filterUpcoming(events []CalendarEvent, now time.Time) []CalendarEvent {
	filtered := make([]CalendarEvent, 0)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	for _, e := range events {
		var endTime time.Time
		if e.End != "" {
			endTime = parseICSTime(e.End)
		}
		if e.AllDay && e.Start != "" {
			startTime := parseICSDate(e.Start)
			dayBefore := startTime.AddDate(0, 0, 1)
			if !dayBefore.Before(today) {
				filtered = append(filtered, e)
			}
		} else if e.Start != "" {
			startTime := parseICSTime(e.Start)
			endCheck := startTime
			if endTime.After(startTime) {
				endCheck = endTime
			}
			if endCheck.After(now) {
				filtered = append(filtered, e)
			}
		}
	}

	return filtered
}

func parseICSTime(s string) time.Time {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "Z")

	formats := []string{
		"20060102T150405",
		"20060102T1504",
		"20060102",
	}
	for _, f := range formats {
		t, err := time.Parse(f, s)
		if err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func parseICSDate(s string) time.Time {
	s = strings.TrimSpace(s)
	if len(s) >= 8 {
		t, err := time.Parse("20060102", s[:8])
		if err == nil {
			return t
		}
	}
	return time.Time{}
}

func unescapeICS(s string) string {
	s = strings.ReplaceAll(s, "\\,", ",")
	s = strings.ReplaceAll(s, "\\;", ";")
	s = strings.ReplaceAll(s, "\\n", "\n")
	s = strings.ReplaceAll(s, "\\\\", "\\")
	return s
}
