package services

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	glancedb "github.com/CoraCodeDev/glance/db"
)

func TestParseSonosDuration(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"00:00:00", 0},
		{"00:01:30", 90},
		{"01:00:00", 3600},
		{"01:30:00", 5400},
		{"02:03:04", 7384},
		{"", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseSonosDuration(tt.input)
			if result != tt.expected {
				t.Errorf("parseSonosDuration(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestGetArt_PathTraversal(t *testing.T) {
	s := NewSonosService(nil)

	tests := []string{
		"../../../etc/passwd",
		"..\\..\\windows\\system32\\config",
		"../../some/dir/test",
		"/etc/passwd",
		" ",
		"not-a-uuid",
	}

	for _, artID := range tests {
		t.Run(artID, func(t *testing.T) {
			_, err := s.GetArt(artID)
			if err == nil {
				t.Errorf("expected error for path traversal artID %q, got nil", artID)
			}
		})
	}
}

func TestGetArt_ValidUUID(t *testing.T) {
	s := NewSonosService(nil)
	_, err := s.GetArt("550e8400-e29b-41d4-a716-446655440000")
	if err == nil {
		return
	}
	if err.Error() == "invalid art ID" {
		t.Errorf("valid UUID was rejected: %v", err)
	}
}

func TestPruneOldArt(t *testing.T) {
	dir := t.TempDir()
	s := &SonosService{artDir: dir}

	// Write more files than the cap allows.
	for i := 0; i < maxAlbumArtFiles+5; i++ {
		path := filepath.Join(dir, "art"+string(rune('a'+i%26))+string(rune('0'+i/10))+".jpg")
		os.WriteFile(path, []byte("x"), 0644)
	}

	if err := s.pruneOldArt(); err != nil {
		t.Fatalf("pruneOldArt error: %v", err)
	}

	entries, _ := os.ReadDir(dir)
	if len(entries) > maxAlbumArtFiles {
		t.Errorf("expected at most %d art files, got %d", maxAlbumArtFiles, len(entries))
	}
}

// testArtJPEG returns a minimal valid 1x1 JPEG for use as album art.
func testArtJPEG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("failed to encode test JPEG: %v", err)
	}
	return buf.Bytes()
}

func TestEnsureArt_ReusesUnchangedURI(t *testing.T) {
	dir := t.TempDir()

	// A server that serves art and counts how many times it was fetched.
	var fetches int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches++
		w.Write(testArtJPEG(t))
	}))
	defer srv.Close()

	s := &SonosService{artDir: dir}

	// First fetch for a URI produces art and records the URI (as Poll does,
	// ensureArt leaves lastAlbumArtID to the caller).
	uri := srv.URL + "/art.jpg"
	id1, err := s.ensureArt("", uri)
	if err != nil {
		t.Fatalf("ensureArt(first) error: %v", err)
	}
	s.lastAlbumArtID = id1

	// Same URI again must reuse the cached file — no second fetch.
	id2, err := s.ensureArt("", uri)
	if err != nil {
		t.Fatalf("ensureArt(second) error: %v", err)
	}
	if id1 != id2 {
		t.Errorf("expected same art ID reused for unchanged URI, got %s then %s", id1, id2)
	}
	if fetches != 1 {
		t.Errorf("expected exactly 1 fetch for unchanged URI, got %d", fetches)
	}
}

func TestEnsureArt_ChangedURIFetchesNewArt(t *testing.T) {
	dir := t.TempDir()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(testArtJPEG(t))
	}))
	defer srv.Close()

	s := &SonosService{artDir: dir}

	// Simulate an existing cached art file and URI from a previous track.
	s.lastAlbumArtURI = srv.URL + "/old.jpg"
	s.lastAlbumArtID = "550e8400-e29b-41d4-a716-446655440000"
	if err := os.WriteFile(s.artPath(s.lastAlbumArtID), []byte("stale"), 0644); err != nil {
		t.Fatalf("failed to write stale art: %v", err)
	}

	// A different (new) track URI must produce a NEW art ID, not reuse stale art.
	newURI := srv.URL + "/new.jpg"
	id, err := s.ensureArt("", newURI)
	if err != nil {
		t.Fatalf("ensureArt(new URI) error: %v", err)
	}
	if id == s.lastAlbumArtID {
		t.Error("expected a NEW art ID for a changed URI, but stale art was reused")
	}
	if s.lastAlbumArtURI != newURI {
		t.Errorf("expected lastAlbumArtURI to be %q, got %q", newURI, s.lastAlbumArtURI)
	}
}

func TestEnsureArt_ResolvesRelativeURI(t *testing.T) {
	dir := t.TempDir()
	s := &SonosService{artDir: dir}

	// Relative art URI should be resolved against the player's base URL and
	// downloaded from the player's HTTP server.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/getaa" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Write(testArtJPEG(t))
	}))
	defer srv.Close()

	// The httptest server acts as the "player"; its base URL (scheme://host)
	// resolves the relative /getaa path.
	base := srv.URL
	id, err := s.ensureArt(base, "/getaa?s=1&u=x")
	if err != nil {
		t.Fatalf("ensureArt(relative) error: %v", err)
	}
	if id == "" {
		t.Error("expected an art ID for a resolved relative URI")
	}
}

func TestEnsureArt_RelativeWithoutBase(t *testing.T) {
	s := &SonosService{artDir: t.TempDir()}
	_, err := s.ensureArt("", "/getaa?s=1")
	if err == nil {
		t.Error("expected error for relative URI with no player base URL")
	}
}

func TestEnsureArt_InvalidURI(t *testing.T) {
	s := &SonosService{artDir: t.TempDir()}

	_, err := s.ensureArt("", "")
	if err == nil {
		t.Error("expected error for empty URI")
	}
	// A relative URI with no base is rejected.
	_, err = s.ensureArt("", "file:///etc/passwd")
	if err == nil {
		t.Error("expected error for relative non-HTTP URI with no base")
	}
}

func TestResizeFit_Downscales(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3000, 3000))
	out := resizeFit(src, albumArtMaxDim)

	b := out.Bounds()
	if b.Dx() != albumArtMaxDim || b.Dy() != albumArtMaxDim {
		t.Errorf("expected %dx%d, got %dx%d", albumArtMaxDim, albumArtMaxDim, b.Dx(), b.Dy())
	}
}

func TestResizeFit_PreservesAspectRatio(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4000, 2000))
	out := resizeFit(src, albumArtMaxDim)

	b := out.Bounds()
	wantW, wantH := albumArtMaxDim, albumArtMaxDim/2
	if b.Dx() != wantW || b.Dy() != wantH {
		t.Errorf("expected %dx%d, got %dx%d", wantW, wantH, b.Dx(), b.Dy())
	}
}

func TestResizeFit_WithinBoundsUnchanged(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 64, 48))
	out := resizeFit(src, albumArtMaxDim)

	b := out.Bounds()
	if b.Dx() != 64 || b.Dy() != 48 {
		t.Errorf("expected original 64x48 unchanged, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestArtChanged(t *testing.T) {
	cases := []struct {
		name   string
		prev   string
		cur    string
		expect bool
	}{
		{"first track, no prior art", "", "abc", true},
		{"subsequent poll, unchanged art", "abc", "abc", false},
		{"track change, new art", "abc", "def", true},
		{"empty current", "abc", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := artChanged(tc.prev, tc.cur); got != tc.expect {
				t.Errorf("artChanged(%q, %q) = %v, want %v", tc.prev, tc.cur, got, tc.expect)
			}
		})
	}
}

func TestDiscoveryMethod_DefaultIsSSDP(t *testing.T) {
	s := NewSonosService(glancedb.NewConfigStore(nil))
	if method := s.discoveryMethod(); method != discoverSSDP {
		t.Errorf("expected default SSDP discovery, got %v", method)
	}
}

func TestDiscoveryMethod_IPRangeFromEnv(t *testing.T) {
	t.Setenv("SONOS_DISCOVERY_METHOD", "ip_range")
	s := NewSonosService(glancedb.NewConfigStore(nil))
	if method := s.discoveryMethod(); method != discoverIPRange {
		t.Errorf("expected ip_range discovery, got %v", method)
	}
}

func TestDiscoveryTimeout_Defaults(t *testing.T) {
	t.Setenv("SONOS_DISCOVERY_METHOD", "")
	t.Setenv("SONOS_TIMEOUT", "")
	s := NewSonosService(glancedb.NewConfigStore(nil))

	if d := s.discoveryTimeout(); d != 3*time.Second {
		t.Errorf("expected 3s default timeout, got %v", d)
	}

	t.Setenv("SONOS_DISCOVERY_METHOD", "ip_range")
	s2 := NewSonosService(glancedb.NewConfigStore(nil))
	if d := s2.discoveryTimeout(); d != 1*time.Second {
		t.Errorf("expected 1s ip_range timeout, got %v", d)
	}
}

func TestDiscoveryTimeout_FromEnv(t *testing.T) {
	t.Setenv("SONOS_TIMEOUT", "15")
	s := NewSonosService(glancedb.NewConfigStore(nil))
	if d := s.discoveryTimeout(); d != 15*time.Second {
		t.Errorf("expected 15s timeout, got %v", d)
	}
}

func clearSonosDiscoveryEnv(t *testing.T) {
	t.Helper()
	t.Setenv("SONOS_DISCOVERY_METHOD", "")
	t.Setenv("SONOS_TIMEOUT", "")
	t.Setenv("SONOS_IP_RANGE", "")
	t.Setenv("SONOS_ZONE", "")
}

func TestListZones_CoalescesConcurrentScans(t *testing.T) {
	clearSonosDiscoveryEnv(t)

	var calls int32
	s := &SonosService{}
	s.discoverZonesFn = func() ([]string, error) {
		atomic.AddInt32(&calls, 1)
		time.Sleep(100 * time.Millisecond)
		return []string{"Kitchen"}, nil
	}

	const n = 8
	results := make([][]string, n)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(idx int) {
			defer wg.Done()
			results[idx] = s.ListZones()
		}(i)
	}
	wg.Wait()

	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("expected underlying scan called exactly once, got %d", got)
	}
	for i, r := range results {
		if len(r) != 1 || r[0] != "Kitchen" {
			t.Errorf("goroutine %d: expected [Kitchen], got %v", i, r)
		}
	}
}

func TestListZones_CachesWithinTTL(t *testing.T) {
	clearSonosDiscoveryEnv(t)

	var calls int32
	s := &SonosService{}
	s.discoverZonesFn = func() ([]string, error) {
		atomic.AddInt32(&calls, 1)
		return []string{"Kitchen"}, nil
	}

	if got := s.ListZones(); len(got) != 1 || got[0] != "Kitchen" {
		t.Fatalf("first call: expected [Kitchen], got %v", got)
	}
	if got := s.ListZones(); len(got) != 1 || got[0] != "Kitchen" {
		t.Fatalf("second call: expected [Kitchen], got %v", got)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("expected 1 underlying call within TTL, got %d", got)
	}

	// Force expiry, then the next call must rescan.
	s.zonesMu.Lock()
	s.zonesExpires = time.Now().Add(-time.Second)
	s.zonesMu.Unlock()

	if got := s.ListZones(); len(got) != 1 || got[0] != "Kitchen" {
		t.Fatalf("after expiry: expected [Kitchen], got %v", got)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Errorf("expected 2 underlying calls after expiry, got %d", got)
	}
}

func TestListZones_ErrorResultCachedAsEmpty(t *testing.T) {
	clearSonosDiscoveryEnv(t)

	var calls int32
	s := &SonosService{}
	s.discoverZonesFn = func() ([]string, error) {
		atomic.AddInt32(&calls, 1)
		return nil, errors.New("discovery failed")
	}

	if got := s.ListZones(); len(got) != 0 {
		t.Errorf("expected empty result on error, got %v", got)
	}
	if got := s.ListZones(); len(got) != 0 {
		t.Errorf("expected empty result on cached error, got %v", got)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("expected error result cached (1 underlying call), got %d", got)
	}
}
