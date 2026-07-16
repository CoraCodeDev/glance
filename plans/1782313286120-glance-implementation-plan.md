# Glance by CoraCode — Implementation Plan

A home dashboard on a 2.0" ST7789 IPS display powered by an ESP32, backed by a Go API server with Postgres.

## Architecture Overview

```
┌──────────────┐  HTTP poll   ┌─────────────────────────┐
│  ESP32       │ ──────────── │  Go Backend (Docker)     │
│  ST7789 240x │              │  chi + sqlx + Postgres   │
│  320 display  │              │  ┌─────────────────────┐ │
│              │  JPG binary  │  │ Admin Web UI        │ │
│  st7789_mpy  │ ◄────────── │  │ Photo upload/config  │ │
│  firmware    │              │  └─────────────────────┘ │
└──────────────┘              │  ┌─────────────────────┐ │
                              │  │ Sonos via UPnP       │ │
  NTP (local)                 │  │ (HandyGold75/Gonos)  │ │
  time.localtime()            │  └─────────────────────┘ │
                              │  ┌─────────────────────┐ │
                              │  │ Open-Meteo weather   │ │
                              │  └─────────────────────┘ │
                              └─────────────────────────┘
```

## Repo Structure

```
glance/
├── backend/
│   ├── main.go              # Entry point, chi router
│   ├── handlers/            # HTTP handlers per panel type
│   ├── services/            # Business logic (weather, sonos, photos)
│   ├── db/                  # Postgres migrations, queries
│   ├── templates/           # Admin web UI (html/template)
│   ├── static/              # CSS/JS for admin UI
│   ├── data/photos/         # Processed JPGs on disk (volume mount)
│   ├── Dockerfile           # Multi-stage Go build
│   └── go.mod / go.sum
├── esp32/
│   ├── main.py              # Boot splash, WiFi connect, carousel loop
│   ├── tft_config.py        # ST7789 pin/SPI config (shared with colour-test-2)
│   ├── panels/              # Panel renderer modules
│   │   ├── weather.py
│   │   ├── photo.py
│   │   ├── nowplaying.py
│   │   ├── clock.py
│   │   ├── status.py
│   │   └── kilocode.py
│   ├── fonts/               # Frozen fonts (vga1_8x8, vga1_bold_16x32, etc.)
│   └── config.example.py    # WiFi + API key template (gitignored)
├── plans/                   # Local-only design docs (gitignored)
├── scripts/                 # Database seed, photo migration tools
├── AGENTS.md                # Project-specific AI instructions
├── docker-compose.yml
├── docker-compose.prod.yml
├── .gitignore
├── .kilocodeignore
└── README.md
```

## ESP32 Client

### Hardware

| Display | ESP32 GPIO |
|---------|-----------|
| VCC | 3V3 |
| GND | GND |
| SCL | D18 |
| SDA | D23 |
| DC | D2 |
| CS | D5 |
| RST | D4 |

- ST7789 240×320 portrait, 20 MHz SPI mode 3 (polarity=1, phase=1)
- `inversion_mode(True)`, `color_order=st7789.BGR`
- Firmware: [russhughes/st7789_mpy GENERIC-7789](https://github.com/russhughes/st7789_mpy/tree/master/firmware/GENERIC-7789)

### Carousel Panel States

1. **Splash screen** (on boot while connecting)
   - "Glance by CoraCode" + versions
   - Connecting status → IP address when connected
   - Transitions to carousel after `/api/panels` succeeds

2. **Weather** (`type: weather`)
   - Calls `GET /api/panel/weather`
   - Renders: temperature (°C), condition text, geometric weather icon
   - Icons: sun, cloud, rain, snow, partly-cloudy, thunderstorm (drawn with `fill_rect`, `circle`, `hline`)

3. **Photo** (`type: photo`)
   - Calls `GET /api/panel/photo` → receives JPG bytes
   - Displays with `tft.jpg(data, 0, 0, st7789.SLOW)`
   - Backend serves random photo from enabled set, already converted to baseline JFIF
   - On failure: skip panel, move to next

4. **Now Playing** (`type: nowplaying`)
   - Calls `GET /api/panel/sonos`
   - If `{playing: false}`: skip immediately
   - If playing: display album art + track info + progress bar
   - Polls every 2-3 seconds while panel is active for track progress updates
   - On `album_art_changed == true`: re-download album art JPG
   - On `playing` → `false`: immediately advance carousel
   - Extended display time: 30 seconds (vs default 10)

5. **Clock** (`type: clock`)
   - No API call — uses `time.localtime()` from RTC (NTP set on boot)
   - Displays time in large font + date
   - Updates every 0.5 seconds

6. **Status** (`type: status`)
   - No API call — uses `network` + `gc` + `machine`
   - Displays: IP address, WiFi signal (RSSI), uptime, free memory

7. **Kilocode Balance** (`type: kilocode`)
   - Calls `GET /api/panel/kilocode`
   - Response: `{balance, currency, last_updated}`
   - Backend runs `kilocode` CLI (or queries API) to fetch credit balance
   - Displays balance value + label on screen

### Polling Behaviour

| Event | Action |
|-------|--------|
| On boot | `GET /api/panels` → get ordered list |
| Each rotation tick | `GET /api/panel/<type>` → render |
| Full rotation cycle complete | `GET /api/panels` → check for config changes |
| Now-playing active | `GET /api/panel/sonos` every 2-3s for progress |
| Now-playing → stopped | Immediately advance carousel |

### Versioning

- `VERSION = "x.y.z"` constant in main.py
- Displayed on splash screen
- Auto-incremented via git tag in CI (GitHub Actions)

### API Communication

All requests include `X-API-Key: <key>` header. Key configured in `config.py` (gitignored).

## Go Backend

### Tech Stack

- `chi` router
- `sqlx` + `pgx` for Postgres
- `HandyGold75/Gonos` for Sonos UPnP
- `html/template` for admin web UI
- `golang-migrate` or `sqlx` migrations
- Postgres 16-alpine

### REST Endpoints

#### ESP32-facing

| Method | Path | Response |
|--------|------|----------|
| GET | `/api/panels` | `[{type, interval, extend_on_active}]` |
| GET | `/api/panel/weather` | `{temp, condition, icon_code, high, low}` |
| GET | `/api/panel/photo` | JPG binary (or redirect to file) |
| GET | `/api/panel/sonos` | `{playing, title, artist, album, progress, duration, album_art_changed, album_art_url}` |
| GET | `/api/panel/kilocode` | `{balance, currency, last_updated}` |
| GET | `/api/version` | `{ui_version, server_version}` |

#### Admin-facing

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/admin` | Admin dashboard |
| GET | `/admin/photos` | List photos (with enabled toggle) |
| POST | `/admin/photos` | Upload photo → convert → store |
| DELETE | `/admin/photos/{id}` | Delete photo |
| PUT | `/admin/photos/{id}/toggle` | Enable/disable photo |
| GET | `/admin/panels` | Get panel config |
| PUT | `/admin/panels` | Update order, intervals, enabled state |
| GET | `/admin/version` | Get current versions |

### Auth

- `X-API-Key` header required on all `/api/` routes
- Admin UI also protected by API key (or basic auth for convenience)
- Key set via `GLANCE_API_KEY` environment variable

### Photo Processing Pipeline

```
User uploads JPG/PNG → 
  RGB conversion → 
  resize 240x320 (centre-crop) → 
  save as baseline JFIF JPEG (progressive=false) →
  store on disk (data/photos/{uuid}.jpg) →
  store metadata in Postgres (id, filename, enabled, uploaded_at)
```

Served directly as binary from disk when ESP32 requests `/api/panel/photo`.

### Weather Service

- Calls Open-Meteo API (no key required): `api.open-meteo.com/v1/forecast`
- Backend caches response (e.g., 15 minutes with Redis or in-memory TTL)
- Maps WMO weather codes to our set of 6-8 icon types

### Sonos Service

- Discovers speakers via SSDP on startup (UDP port 1900)
- Queries `AVTransport.GetPositionInfo` for now-playing
- Downloads album art from `AlbumArtURI`, converts to baseline JFIF, stores temporarily
- Reports `album_art_changed: true` when `AlbumArtURI` differs from last poll
- All UPnP communication on port 1400, local network only

### Kilocode Balance Service

- Invokes Kilocode CLI to retrieve current credit balance
- Caches result (e.g., 5-minute TTL) to avoid excessive CLI calls
- Parses output to extract `balance`, `currency`, and `last_updated`
- If available, uses a Kilocode API/direct integration instead of CLI parsing

### Docker Compose

```yaml
version: "3.8"
services:
  api:
    build: ./backend
    ports: ["8080:8080"]
    volumes:
      - ./backend/data/photos:/app/data/photos
      - ./backend/static:/app/static
    environment:
      - DATABASE_URL=postgres://glance:password@db:5432/glance?sslmode=disable
      - GLANCE_API_KEY=${GLANCE_API_KEY}
      - SERVER_VERSION=${SERVER_VERSION:-dev}
    restart: unless-stopped
    depends_on:
      db:
        condition: service_healthy

  db:
    image: postgres:16-alpine
    volumes:
      - pgdata:/var/lib/postgresql/data
    environment:
      - POSTGRES_USER=glance
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=glance
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U glance"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  pgdata:
```

### Versioning

- `SERVER_VERSION` embedded at build time via `-ldflags "-X main.Version=$VERSION"`
- Git tag (`v1.0.0`) drives version for both backend and ESP32
- GitHub Actions workflow builds, runs tests, pushes Docker image with tag

## CI/CD (GitHub Actions)

- On push to main: run Go tests, lint, build Docker image
- On git tag (`v*`): build Docker image with version tag, push to registry
- ESP32 firmware: no CD (microcontroller, manual flash via esptool/mpremote)

## Phase 2 Features (Deferred)

- Calendar integration (Google Calendar API or CalDAV)
- Reminders (manual JSON config until then)
- Temperature/humidity sensor (DHT22 on ESP32 I2C pins)
- OpenClaw/n8n webhook integration

## Phase 3 Features (Deferred)

- OpenClaw integration
- n8n integration
- Advanced admin UI enhancements
- Multi-display support

## Implementation Order

1. **Repo setup** — Create GitHub repo `glance` under CoraCode, clone, scaffold directories, init go.mod, docker-compose.yml, .gitignore
2. **Database schema** — Postgres migrations: photos table, panel_config table
3. **Go backend core** — chi router, middleware (API key auth, CORS), health endpoint, version endpoint
4. **Panel API endpoints** — weather, photo, sonos, panels list
5. **Weather service** — Open-Meteo client with caching, decode WMO codes to icon types
6. **Photo service** — upload endpoint, convert pipeline (ImageMagick or pure Go library), disk storage, random selection
7. **Admin web UI** — basic HTML page: photo upload, panel config, version info
8. **Dockerize** — multi-stage Dockerfile, docker-compose.prod.yml, health checks
9. **ESP32 firmware** — splash screen, WiFi connect, API client, carousel loop
10. **ESP32 panel renderers** — weather icons, photo display, now-playing, clock, status
11. **Sonos service** — UPnP discovery, AVTransport polling, album art download + convert
12. **Integration test** — full flow: ESP32 boots → splash → carousel cycles all panels
13. **CI/CD** — GitHub Actions: test, lint, build, version tagging
14. **Docs** — README, AGENTS.md, config templates

## ESP32 WiFi Connection Troubleshooting

**Problem**: ESP32 sees SSID in scan but fails to connect with status 1001 (STAT_NO_AP_FOUND). 
WiFi stack gets into a bad state after repeated failed connection attempts.

**Fix applied**:
1. Scan-first, cache BSSID — connect with `wlan.connect(ssid, password, bssid=mac)`
2. Power cycle between retries — `wlan.active(False)`, wait 3s, `wlan.active(True)`, wait 5s
3. On-screen feedback — shows scan, found SSID with channel+RSSI, attempt count, error codes
4. DHCP settle — wait 2s after connect before NTP sync
5. NTP retry — 3 attempts with 1s delay between

