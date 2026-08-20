package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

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
