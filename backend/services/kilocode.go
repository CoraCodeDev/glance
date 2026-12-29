package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	glancedb "github.com/CoraCodeDev/glance/db"
)

type KilocodeData struct {
	Name        string  `json:"name"`
	Email       string  `json:"email"`
	BalanceUSD  float64 `json:"balance_usd"`
	Plan        string  `json:"plan"`
	Configured  bool    `json:"configured"`
}

type KilocodeService struct {
	client      *http.Client
	configStore *glancedb.ConfigStore
	apiKey      string
	apiBase     string

	mu       sync.RWMutex
	cache    *KilocodeData
	cachedAt time.Time
	ttl      time.Duration
}

func NewKilocodeService(configStore *glancedb.ConfigStore) *KilocodeService {
	apiKey, _ := configStore.Get("kilocode_api_key")

	return &KilocodeService{
		client:      &http.Client{Timeout: 10 * time.Second},
		configStore: configStore,
		apiKey:      apiKey,
		apiBase:     "https://api.kilo.ai",
		ttl:         5 * time.Minute,
	}
}

func (s *KilocodeService) GetProfile() (*KilocodeData, error) {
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
		return &KilocodeData{Configured: false}, nil
	}

	s.mu.Lock()
	s.cache = data
	s.cachedAt = time.Now()
	s.mu.Unlock()

	return data, nil
}

func (s *KilocodeService) refreshConfig() {
	if key, err := s.configStore.Get("kilocode_api_key"); err == nil && key != "" {
		s.apiKey = key
	}
}

func (s *KilocodeService) fetch() (*KilocodeData, error) {
	if s.apiKey == "" {
		return nil, fmt.Errorf("kilocode API key not configured")
	}

	profile, err := s.fetchProfile()
	balance, balanceOK := s.fetchBalance()

	if err != nil {
		// Some credentials (e.g. personal access tokens scoped to gateway
		// inference) may be accepted by the balance endpoint but rejected
		// by the profile endpoint. The balance is the panel's main value,
		// so fall back to balance-only rather than blanking the panel.
		if !balanceOK {
			return nil, err
		}
		log.Printf("kilocode: profile fetch failed (%v); showing balance only", err)
		return &KilocodeData{
			BalanceUSD: balance,
			Plan:       "personal",
			Configured: true,
		}, nil
	}

	return &KilocodeData{
		Name:       profile.Name,
		Email:      profile.Email,
		BalanceUSD: balance,
		Plan:       profile.Plan,
		Configured: true,
	}, nil
}

func (s *KilocodeService) fetchProfile() (*struct {
	Name  string
	Email string
	Plan  string
}, error) {
	req, err := http.NewRequest("GET", s.apiBase+"/api/profile", nil)
	if err != nil {
		return nil, fmt.Errorf("kilocode request failed: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kilocode profile request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("kilocode profile read failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kilocode profile returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		User *struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"user"`
		Organizations []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"organizations"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("kilocode profile JSON parse failed: %w", err)
	}

	profile := &struct {
		Name  string
		Email string
		Plan  string
	}{Plan: "personal"}

	if result.User != nil {
		if result.User.Name != "" {
			profile.Name = result.User.Name
		}
		if result.User.Email != "" {
			profile.Email = result.User.Email
		}
	}
	if len(result.Organizations) > 0 {
		profile.Plan = "teams"
	}

	return profile, nil
}

func (s *KilocodeService) fetchBalance() (float64, bool) {
	req, err := http.NewRequest("GET", s.apiBase+"/api/profile/balance", nil)
	if err != nil {
		return 0, false
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, false
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, false
	}

	var result struct {
		Balance float64 `json:"balance"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, false
	}

	return result.Balance, true
}
