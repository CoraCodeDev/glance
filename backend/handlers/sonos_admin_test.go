package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	glancedb "github.com/CoraCodeDev/glance/db"
)

func TestAdminSonosPageHandler(t *testing.T) {
	// A store backed by a nil DB matches the no-DB production path; the page
	// should render without panicking.
	handler := AdminSonosPageHandler(glancedb.NewConfigStore(nil), nil, "dev")

	req := httptest.NewRequest("GET", "/admin/sonos", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Sonos Now Playing Configuration") {
		t.Error("expected page header in rendered body")
	}
}

func TestAdminSonosPageHandler_ShowsZone(t *testing.T) {
	// No zone saved in config => the auto/blank hint should be visible.
	handler := AdminSonosPageHandler(glancedb.NewConfigStore(nil), nil, "dev")

	req := httptest.NewRequest("GET", "/admin/sonos", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), "Auto") {
		t.Error("expected auto/blank hint on page without a saved zone")
	}
}

func TestAdminSonosPageHandler_ShowsDiscoveryFields(t *testing.T) {
	handler := AdminSonosPageHandler(glancedb.NewConfigStore(nil), nil, "dev")

	req := httptest.NewRequest("GET", "/admin/sonos", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "Discovery Method") {
		t.Error("expected discovery method selector on the page")
	}
	if !strings.Contains(body, "sonos_ip_range") {
		t.Error("expected IP range field on the page")
	}
	if !strings.Contains(body, "sonos_timeout") {
		t.Error("expected timeout field on the page")
	}
	if !strings.Contains(body, "setSonosZone") {
		t.Error("expected clickable-zone helper on the page")
	}
}

func TestAdminSonosUpdateHandler(t *testing.T) {
	handler := AdminSonosUpdateHandler(glancedb.NewConfigStore(nil))

	form := url.Values{}
	form.Set("_csrf", "token")
	form.Set("sonos_zone", "Kitchen")
	form.Set("sonos_method", "ip_range")
	form.Set("sonos_ip_range", "192.168.1.0/24")
	form.Set("sonos_timeout", "15")

	req := httptest.NewRequest("POST", "/admin/sonos/update", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	// With a nil config store the set is a no-op, but the handler must still
	// redirect (matching the other config handlers' behaviour).
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 redirect, got %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "/admin/sonos") {
		t.Errorf("expected redirect back to /admin/sonos, got %q", loc)
	}
}

func TestAdminSonosUpdateHandler_InvalidMethod(t *testing.T) {
	handler := AdminSonosUpdateHandler(glancedb.NewConfigStore(nil))

	form := url.Values{}
	form.Set("_csrf", "token")
	form.Set("sonos_method", "bogus")

	req := httptest.NewRequest("POST", "/admin/sonos/update", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 redirect, got %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "error=Discovery+method") {
		t.Errorf("expected validation error redirect, got %q", loc)
	}
}

func TestAdminSonosUpdateHandler_InvalidTimeout(t *testing.T) {
	handler := AdminSonosUpdateHandler(glancedb.NewConfigStore(nil))

	form := url.Values{}
	form.Set("_csrf", "token")
	form.Set("sonos_timeout", "abc")

	req := httptest.NewRequest("POST", "/admin/sonos/update", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 redirect, got %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "error=Timeout") {
		t.Errorf("expected timeout validation error redirect, got %q", loc)
	}
}

// fakeSonosZoneLister records ListZones calls and can simulate a slow scan.
type fakeSonosZoneLister struct {
	zones []string
	delay time.Duration
	calls int32
}

func (f *fakeSonosZoneLister) ListZones() []string {
	atomic.AddInt32(&f.calls, 1)
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	return f.zones
}

func TestAdminSonosPageHandler_DoesNotWaitForDiscovery(t *testing.T) {
	fake := &fakeSonosZoneLister{zones: []string{"Kitchen"}, delay: 5 * time.Second}
	handler := AdminSonosPageHandler(glancedb.NewConfigStore(nil), fake, "dev")

	req := httptest.NewRequest("GET", "/admin/sonos", nil)
	rec := httptest.NewRecorder()
	start := time.Now()
	handler.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if elapsed >= time.Second {
		t.Errorf("page handler took %v; expected <1s (must not wait for discovery)", elapsed)
	}
	if got := atomic.LoadInt32(&fake.calls); got != 0 {
		t.Errorf("expected ListZones called 0 times by page handler, got %d", got)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Sonos Now Playing Configuration") {
		t.Error("expected page header in rendered body")
	}
	if !strings.Contains(body, "Scanning for Sonos players") {
		t.Error("expected scanning placeholder in rendered body")
	}
	if !strings.Contains(body, "sonos_zone") {
		t.Error("expected sonos_zone field on the page")
	}
	if !strings.Contains(body, "Discovery Method") {
		t.Error("expected discovery method field on the page")
	}
}

func TestAdminSonosZonesHandler_ReturnsZones(t *testing.T) {
	fake := &fakeSonosZoneLister{zones: []string{"Kitchen", "Living Room"}}
	handler := AdminSonosZonesHandler(fake)

	req := httptest.NewRequest("GET", "/admin/sonos/zones", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}
	var payload struct {
		Zones []string `json:"zones"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(payload.Zones) != 2 || payload.Zones[0] != "Kitchen" || payload.Zones[1] != "Living Room" {
		t.Errorf("expected [Kitchen Living Room], got %v", payload.Zones)
	}
}

func TestAdminSonosZonesHandler_EmptyIsNotNull(t *testing.T) {
	fake := &fakeSonosZoneLister{zones: nil}
	handler := AdminSonosZonesHandler(fake)

	req := httptest.NewRequest("GET", "/admin/sonos/zones", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"zones":[]`) {
		t.Errorf("expected empty array (not null) in body, got %q", rec.Body.String())
	}

	nilHandler := AdminSonosZonesHandler(nil)
	req2 := httptest.NewRequest("GET", "/admin/sonos/zones", nil)
	rec2 := httptest.NewRecorder()
	nilHandler.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for nil service, got %d", rec2.Code)
	}
	if !strings.Contains(rec2.Body.String(), `"zones":[]`) {
		t.Errorf("expected empty array (not null) for nil service, got %q", rec2.Body.String())
	}
}
