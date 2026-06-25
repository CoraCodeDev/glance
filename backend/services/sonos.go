package services

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/HandyGold75/Gonos"
	"github.com/google/uuid"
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
	lastAlbumArtURI string
	artDir          string
}

func NewSonosService() *SonosService {
	dir := os.Getenv("SONOS_ART_DIR")
	if dir == "" {
		dir = "data/sonos"
	}
	os.MkdirAll(dir, 0755)

	return &SonosService{artDir: dir}
}

func (s *SonosService) Poll() (*SonosTrack, error) {
	zp, err := Gonos.DiscoverZonePlayer(3 * time.Second)
	if err != nil || len(zp) == 0 {
		if s.getCached() != nil {
			return s.getCached(), nil
		}
		return &SonosTrack{Playing: false}, nil
	}

	player := zp[0]

	trackInfo, err := player.GetTrackInfo()
	if err != nil {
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
	if s.currentTrack != nil && s.lastAlbumArtURI != trackInfo.AlbumArtURI {
		track.AlbumArtChanged = true
	}
	artID, err := s.downloadAndConvertArt(trackInfo.AlbumArtURI)
	if err == nil && artID != "" {
		track.AlbumArtURL = "/api/sonos/art/" + artID
	}

	s.lastAlbumArtURI = trackInfo.AlbumArtURI
	s.currentTrack = track
	s.mu.Unlock()

	return track, nil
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

func (s *SonosService) downloadAndConvertArt(uri string) (string, error) {
	if uri == "" || !strings.HasPrefix(uri, "http") {
		return "", fmt.Errorf("invalid or empty album art URI")
	}

	id := uuid.New().String()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(uri)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}

	artPath := filepath.Join(s.artDir, id+".jpg")
	out, err := os.Create(artPath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if err := jpeg.Encode(out, img, &jpeg.Options{Quality: 85}); err != nil {
		os.Remove(artPath)
		return "", err
	}

	return id, nil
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
