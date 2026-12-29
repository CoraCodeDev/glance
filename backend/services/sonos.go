package services

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	glancedb "github.com/CoraCodeDev/glance/db"
	"github.com/HandyGold75/Gonos"
	"github.com/google/uuid"
)

const (
	// maxAlbumArtFiles caps the number of cached album art JPGs kept on disk.
	maxAlbumArtFiles = 100
	// albumArtMaxDim bounds the longest edge of stored album art. Sonos serves
	// large originals; the ESP32 is heap-constrained, so we keep art small to
	// keep the fetch/decode memory footprint low while it upscales to the
	// on-screen art box.
	albumArtMaxDim = 160
	// maxArtDownloadBytes caps the album-art payload read from the source URI so
	// a huge/malformed response can't spike backend memory during the fetch.
	maxArtDownloadBytes = int64(10 << 20) // 10 MB
)

type SonosTrack struct {
	Playing         bool   `json:"playing"`
	Title           string `json:"title"`
	Artist          string `json:"artist"`
	Album           string `json:"album"`
	ProgressSeconds int    `json:"progress"`
	DurationSeconds int    `json:"duration"`
	AlbumArtChanged bool   `json:"album_art_changed"`
	AlbumArtURL     string `json:"album_art_url"`
}

type SonosService struct {
	mu              sync.RWMutex
	currentTrack    *SonosTrack
	lastAlbumArtID  string
	lastAlbumArtURI string
	artDir          string
	configStore     *glancedb.ConfigStore
	player          *Gonos.ZonePlayer
	playerZone      string

	// Coalescing/cache state for ListZones (admin discovery only; the
	// ESP32 /panel/sonos path via Poll/resolvePlayer is unaffected).
	zonesMu         sync.Mutex
	zonesInFlight   chan struct{} // non-nil while a scan runs, closed when it finishes
	zonesCache      []string
	zonesCacheFP    string
	zonesExpires    time.Time
	discoverZonesFn func() ([]string, error) // test seam; nil means use discoverZoneNames
}

// zonesCacheTTL bounds how long a ListZones result is reused. It coalesces
// rapid reloads/concurrent admin requests into a single discovery scan while
// bounding staleness (including an empty result cached during an outage).
const zonesCacheTTL = 10 * time.Second

// discoveryMethod is how the service finds Sonos players. SSDP (multicast)
// is the default and works when the backend runs on the host network; when
// running containerised (Docker bridge) SSDP multicast can't reach the LAN,
// so ip_range (a direct TCP scan) is required.
type discoveryMethod int

const (
	discoverSSDP discoveryMethod = iota
	discoverIPRange
)

func NewSonosService(store *glancedb.ConfigStore) *SonosService {
	dir := os.Getenv("SONOS_ART_DIR")
	if dir == "" {
		dir = "data/sonos"
	}
	os.MkdirAll(dir, 0755)

	return &SonosService{artDir: dir, configStore: store}
}

func (s *SonosService) Poll() (*SonosTrack, error) {
	player := s.resolvePlayer()
	if player == nil {
		if cached := s.getCached(); cached != nil {
			return cached, nil
		}
		return &SonosTrack{Playing: false}, nil
	}

	trackInfo, err := player.GetTrackInfo()
	if err != nil {
		// Player may have gone away — drop it and try fresh discovery next poll.
		s.mu.Lock()
		s.player = nil
		s.mu.Unlock()

		if cached := s.getCached(); cached != nil {
			return cached, nil
		}
		return &SonosTrack{Playing: false}, nil
	}

	state, err := player.GetCurrentTransportState()
	if err != nil {
		state = "STOPPED"
	}

	track := &SonosTrack{
		Playing:         state == "PLAYING",
		Title:           trackInfo.Title,
		Artist:          trackInfo.Creator,
		Album:           trackInfo.Album,
		ProgressSeconds: parseSonosDuration(trackInfo.Progress),
		DurationSeconds: parseSonosDuration(trackInfo.Duration),
	}

	s.mu.Lock()

	// Capture the previous art ID before ensureArt may update it, so the flag
	// reflects a real change (or first fetch) rather than comparing new-vs-new.
	prevArtID := s.lastAlbumArtID

	artID := ""
	if track.Playing {
		artID, err = s.ensureArt(player.URL, trackInfo.AlbumArtURI)
		if err != nil {
			log.Printf("sonos: album art download failed: %v", err)
		}
	}

	if artID != "" {
		track.AlbumArtURL = "/api/sonos/art/" + artID
		track.AlbumArtChanged = artChanged(prevArtID, artID)
		s.lastAlbumArtID = artID
	}

	s.currentTrack = track
	s.mu.Unlock()

	return track, nil
}

// resolvePlayer returns a cached player if usable, otherwise (re)resolves the
// configured zone via discovery. Returns nil if no player can be found.
func (s *SonosService) resolvePlayer() *Gonos.ZonePlayer {
	// If the zone selection changed (e.g. via the admin page), drop the cached
	// player so the next poll re-resolves against the new zone, applying the
	// change without a restart.
	zone := s.currentZone()

	s.mu.Lock()
	if s.player != nil && s.playerZone != zone {
		s.player = nil
	}
	p := s.player
	s.mu.Unlock()
	if p != nil {
		return p
	}

	players, err := s.discoverPlayers()
	if err != nil || len(players) == 0 {
		return nil
	}

	var chosen *Gonos.ZonePlayer
	if zone != "" {
		chosen = s.pickZone(players, zone)
	}
	if chosen == nil {
		chosen = players[0]
	}

	s.mu.Lock()
	s.player = chosen
	s.playerZone = zone
	s.mu.Unlock()
	return chosen
}

// discoverPlayers returns the Sonos players found using the configured
// discovery method. SSDP (multicast) requires host networking; ip_range uses
// a TCP scan of SONOS_IP_RANGE for port 1400 and works from a Docker bridge.
func (s *SonosService) discoverPlayers() ([]*Gonos.ZonePlayer, error) {
	if s.discoveryMethod() == discoverIPRange {
		cidr := configVal(s.configStore, "sonos_ip_range", os.Getenv("SONOS_IP_RANGE"))
		if cidr == "" {
			return nil, fmt.Errorf("SONOS_DISCOVERY_METHOD=ip_range requires SONOS_IP_RANGE")
		}
		return Gonos.ScanZonePlayer(cidr, s.discoveryTimeout())
	}
	return Gonos.DiscoverZonePlayer(s.discoveryTimeout())
}

// discoveryMethod returns how players are found, read live from the config
// store (defaulting to SSDP). Set to "ip_range" when running containerised so
// discovery works over the Docker bridge without host networking.
func (s *SonosService) discoveryMethod() discoveryMethod {
	method := configVal(s.configStore, "sonos_discovery_method", os.Getenv("SONOS_DISCOVERY_METHOD"))
	if strings.EqualFold(method, "ip_range") {
		return discoverIPRange
	}
	return discoverSSDP
}

// discoveryTimeout returns the discovery timeout in seconds, from config
// (default 3s for SSDP; a scan dial timeout is often shorter).
func (s *SonosService) discoveryTimeout() time.Duration {
	secs := 0
	if v := configVal(s.configStore, "sonos_timeout", os.Getenv("SONOS_TIMEOUT")); v != "" {
		secs, _ = strconv.Atoi(v)
	}
	if secs <= 0 {
		if s.discoveryMethod() == discoverIPRange {
			secs = 1
		} else {
			secs = 3
		}
	}
	return time.Duration(secs) * time.Second
}

// currentZone returns the zone to monitor, read live from the config store so
// admin changes apply without a restart. Falls back to the SONOS_ZONE env var
// and then to "" (meaning auto-select the first player).
func (s *SonosService) currentZone() string {
	if s.configStore != nil {
		if val, err := s.configStore.Get("sonos_zone"); err == nil && val != "" {
			return val
		}
	}
	return os.Getenv("SONOS_ZONE")
}

// discoverZoneNames runs a single discovery scan and returns the zone names
// of all players found, skipping players whose name cannot be read. Unlike
// the previous ListZones it returns the discovery error to the caller.
func (s *SonosService) discoverZoneNames() ([]string, error) {
	players, err := s.discoverPlayers()
	if err != nil {
		return nil, err
	}

	zones := make([]string, 0, len(players))
	for _, p := range players {
		if name, err := p.GetZoneName(); err == nil && name != "" {
			zones = append(zones, name)
		}
	}
	return zones, nil
}

// discoveryFingerprint identifies the discovery-relevant configuration. When
// it changes (e.g. the admin saves a new method/timeout/IP range) the cached
// zones are stale for the new configuration, so the next ListZones rescans.
func (s *SonosService) discoveryFingerprint() string {
	method := strings.ToLower(strings.TrimSpace(
		configVal(s.configStore, "sonos_discovery_method", os.Getenv("SONOS_DISCOVERY_METHOD"))))
	fp := method + "|" + s.discoveryTimeout().String()
	if method == "ip_range" {
		fp += "|" + configVal(s.configStore, "sonos_ip_range", os.Getenv("SONOS_IP_RANGE"))
	}
	return fp
}

// ListZones returns the zone names of all players discovered on the local
// network, for configuration discoverability. Concurrent calls share a
// single in-flight scan, and a fresh result is reused for zonesCacheTTL
// (keyed by discoveryFingerprint). Errors yield an empty (non-nil) slice,
// cached for the TTL so repeat polls during an outage don't each trigger a
// new scan. Returned slices are copies.
func (s *SonosService) ListZones() []string {
	for {
		fp := s.discoveryFingerprint()

		s.zonesMu.Lock()
		if s.zonesCacheFP == fp && time.Now().Before(s.zonesExpires) {
			cached := append([]string{}, s.zonesCache...)
			s.zonesMu.Unlock()
			return cached
		}
		if s.zonesInFlight != nil {
			done := s.zonesInFlight
			s.zonesMu.Unlock()
			<-done
			continue
		}

		// Become the leader: run exactly one scan for all waiters.
		done := make(chan struct{})
		s.zonesInFlight = done
		scanFn := s.discoverZonesFn
		s.zonesMu.Unlock()

		if scanFn == nil {
			scanFn = s.discoverZoneNames
		}
		zones, scanErr := scanFn()
		if scanErr != nil || zones == nil {
			zones = []string{}
		}

		s.zonesMu.Lock()
		s.zonesCache = append([]string{}, zones...)
		s.zonesCacheFP = fp
		s.zonesExpires = time.Now().Add(zonesCacheTTL)
		s.zonesInFlight = nil
		close(done)
		result := append([]string{}, s.zonesCache...)
		s.zonesMu.Unlock()
		return result
	}
}

// pickZone selects a player whose zone name or IP address matches the
// configured zone. Returns nil if no player matches.
func (s *SonosService) pickZone(players []*Gonos.ZonePlayer, zone string) *Gonos.ZonePlayer {
	zone = strings.ToLower(strings.TrimSpace(zone))
	if zone == "" {
		return nil
	}

	for _, p := range players {
		ip := ""
		if info, err := p.GetZoneInfo(); err == nil {
			ip = info.IPAddress
		}
		if strings.EqualFold(ip, zone) {
			return p
		}
		if name, err := p.GetZoneName(); err == nil && strings.ToLower(strings.TrimSpace(name)) == zone {
			return p
		}
	}
	return nil
}

func (s *SonosService) GetArt(artID string) ([]byte, error) {
	if _, err := uuid.Parse(artID); err != nil {
		return nil, fmt.Errorf("invalid art ID")
	}
	if filepath.Base(artID) != artID {
		return nil, fmt.Errorf("invalid art ID")
	}

	data, err := os.ReadFile(filepath.Join(s.artDir, artID+".jpg"))
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (s *SonosService) getCached() *SonosTrack {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.currentTrack != nil {
		t := *s.currentTrack
		return &t
	}
	return nil
}

// ensureArt returns an art ID for the given URI. When the URI matches the art
// we fetched last time (unchanged track), it reuses the existing cached file
// instead of re-downloading; when it differs (different track), it fetches and
// stores new art. Prunes old art files once the cap is reached. Returns ""
// when downloading/converting fails.
//
// playerBaseURL is the Sonos player's base URL (e.g. "http://10.0.0.5:1400");
// album-art URIs from the player are often relative (/getaa?...), so they are
// resolved against it.
func (s *SonosService) ensureArt(playerBaseURL, uri string) (string, error) {
	if uri == "" {
		return "", fmt.Errorf("empty album art URI")
	}

	// Resolve relative album-art URIs against the player's HTTP endpoint.
	fullURI := uri
	if !strings.HasPrefix(uri, "http") {
		if playerBaseURL == "" {
			return "", fmt.Errorf("relative album art URI %q requires a player base URL", uri)
		}
		// Sonos relative paths begin with "/" and are served on the player's
		// HTTP (port 1400). Some URIs are bare "x-sonos-..." schemes.
		if strings.HasPrefix(uri, "/") {
			fullURI = playerBaseURL + uri
		} else {
			fullURI = playerBaseURL + "/" + uri
		}
	}

	// Same URI as last time, and the cached file still exists — reuse it.
	if s.lastAlbumArtURI == fullURI && s.lastAlbumArtID != "" {
		if _, err := os.Stat(s.artPath(s.lastAlbumArtID)); err == nil {
			return s.lastAlbumArtID, nil
		}
	}

	id := uuid.New().String()
	if err := s.downloadAndConvertArt(fullURI, id); err != nil {
		return "", err
	}

	// Remember which URI this art belongs to so a later poll on the same URI
	// can reuse it. lastAlbumArtID is set by the caller (Poll).
	s.lastAlbumArtURI = fullURI

	if err := s.pruneOldArt(); err != nil {
		log.Printf("sonos: art prune error: %v", err)
	}

	return id, nil
}

func (s *SonosService) artPath(id string) string {
	return filepath.Join(s.artDir, id+".jpg")
}

func (s *SonosService) downloadAndConvertArt(uri, id string) error {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(uri)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Cap how much art we'll read from the source URI to bound memory.
	limited := io.LimitReader(resp.Body, maxArtDownloadBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return err
	}
	if int64(len(raw)) > maxArtDownloadBytes {
		return fmt.Errorf("album art exceeds size limit")
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return err
	}

	// Downscale to bound file size and the ESP32's decode memory requirement.
	thumbnail := resizeFit(img, albumArtMaxDim)

	out, err := os.Create(s.artPath(id))
	if err != nil {
		return err
	}
	defer out.Close()

	// Lower quality keeps the thumbnail small — 120x120 display box is plenty.
	if err := jpeg.Encode(out, thumbnail, &jpeg.Options{Quality: 60}); err != nil {
		os.Remove(s.artPath(id))
		return err
	}

	return nil
}

// resizeFit returns a copy of src scaled to fit within maxDim on its longest
// edge while preserving aspect ratio. Images already within the bounds are
// returned unchanged (as RGB) to avoid upscaling.
func resizeFit(src image.Image, maxDim int) *image.RGBA {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	if w <= maxDim && h <= maxDim {
		// Already small enough — just ensure an RGB surface for JPEG encode.
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Bounds(), src, bounds.Min, draw.Src)
		return dst
	}

	scale := float64(maxDim) / float64(w)
	if h > w {
		scale = float64(maxDim) / float64(h)
	}

	nw := int(float64(w) * scale)
	nh := int(float64(h) * scale)

	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			sx := int(float64(x) / scale)
			sy := int(float64(y) / scale)
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

// pruneOldArt removes the oldest .jpg files until at most maxAlbumArtFiles
// remain. Older files are least likely to still be referenced by the cache.
func (s *SonosService) pruneOldArt() error {
	entries, err := os.ReadDir(s.artDir)
	if err != nil {
		return err
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".jpg" {
			files = append(files, e.Name())
		}
	}

	if len(files) <= maxAlbumArtFiles {
		return nil
	}

	// Sort newest-first by modification time so we can keep the cap.
	filePaths := make([]string, len(files))
	for i, f := range files {
		filePaths[i] = filepath.Join(s.artDir, f)
	}
	sort.Slice(filePaths, func(i, j int) bool {
		fi, errI := os.Stat(filePaths[i])
		fj, errJ := os.Stat(filePaths[j])
		if errI != nil || errJ != nil {
			return i < j
		}
		return fi.ModTime().After(fj.ModTime())
	})

	for _, f := range filePaths[maxAlbumArtFiles:] {
		os.Remove(f)
	}
	return nil
}

// artChanged reports whether the current art ID should be flagged as a change
// against the previous one. It returns true when a new art is fetched for the
// first time (no prior ID) or when the art differs — so the ESP32 knows to
// download and display artwork on the first track, not just on later changes.
func artChanged(prevID, curID string) bool {
	return prevID != curID
}

func parseSonosDuration(s string) int {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0
	}

	h := parseIntField(parts[0])
	m := parseIntField(parts[1])
	sec := parseIntField(parts[2])

	return h*3600 + m*60 + sec
}

func parseIntField(s string) int {
	var n int
	fmt.Sscanf(s, "%d", &n)
	return n
}
