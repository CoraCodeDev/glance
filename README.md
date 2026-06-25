# Glance by CoraCode

A home dashboard on a 2.0" ST7789 IPS display powered by an ESP32, backed by a Go API server with Postgres.

## Hardware

| Component | Detail |
|-----------|--------|
| ESP32 | ESP32-WROOM-32 (DevKitC V4), 4MB flash |
| Display | KMR-2.0-TFT, 2.0" IPS 240×320, ST7789V |

## Wiring

| Display | ESP32 |
|---------|-------|
| VCC | 3V3 |
| GND | GND |
| SCL | D18 |
| SDA | D23 |
| DC | D2 |
| CS | D5 |
| RST | D4 |

## Quick Start

### 1. Flash ESP32 Firmware

```bash
# Download st7789_mpy firmware
cd esp32
curl -sLO https://raw.githubusercontent.com/russhughes/st7789_mpy/master/firmware/GENERIC-7789/firmware.bin

# Flash
esptool --chip esp32 --port /dev/ttyUSB0 erase-flash
esptool --chip esp32 --port /dev/ttyUSB0 --baud 460800 \
  write-flash -z 0x1000 firmware.bin
```

### 2. Configure WiFi

```bash
cd esp32
cp config.example.py config.py
nano config.py  # set SSID, PASSWORD, API_KEY
```

### 3. Start Backend

```bash
cp .env.example .env
nano .env  # set GLANCE_API_KEY
docker compose up -d
```

### 4. Upload ESP32 Code

```bash
# Upload all project files
mpremote cp esp32/main.py :main.py
mpremote cp esp32/tft_config.py :tft_config.py
mpremote cp esp32/config.py :config.py
# ... upload panel modules

mpremote reset
```

## Development

### Backend (Go)

```bash
cd backend
go run .
```

### ESP32 (MicroPython)

```bash
mpremote cp esp32/main.py :main.py
mpremote reset
```

---
See `plans/` for the full implementation plan.

## Links

- [Confluence — Glance Project Overview](https://davek.atlassian.net/wiki/spaces/CCW/pages/44695553)
- [Confluence — Implementation Plan](https://davek.atlassian.net/wiki/spaces/CCW/pages/44662786)
- [Jira — CCW Project Board](https://davek.atlassian.net/jira/software/projects/CCW)

### Jira Epic Stories

| Issue | Summary |
|-------|---------|
| [CCW-14](https://davek.atlassian.net/browse/CCW-14) | Glance Backend — Go API Server |
| [CCW-15](https://davek.atlassian.net/browse/CCW-15) | Glance ESP32 — MicroPython Firmware |
| [CCW-16](https://davek.atlassian.net/browse/CCW-16) | Glance Sonos — UPnP Integration |
| [CCW-17](https://davek.atlassian.net/browse/CCW-17) | Glance Weather — Open-Meteo Integration |
| [CCW-18](https://davek.atlassian.net/browse/CCW-18) | Glance Photos — Upload Management & Service |
| [CCW-19](https://davek.atlassian.net/browse/CCW-19) | Glance Integration Testing |

### Backend Subtask Stories

| Issue | Summary |
|-------|---------|
| [CCW-20](https://davek.atlassian.net/browse/CCW-20) | Database schema — photos & panel_config tables |
| [CCW-21](https://davek.atlassian.net/browse/CCW-21) | Go backend core — router, auth, health, version |
| [CCW-22](https://davek.atlassian.net/browse/CCW-22) | Panel API endpoints — weather, photo, sonos, panels list |
| [CCW-23](https://davek.atlassian.net/browse/CCW-23) | Weather service — Open-Meteo client with caching |
| [CCW-24](https://davek.atlassian.net/browse/CCW-24) | Photo service — upload, convert, store, serve |
| [CCW-25](https://davek.atlassian.net/browse/CCW-25) | Admin web UI — photo management & panel config |
| [CCW-26](https://davek.atlassian.net/browse/CCW-26) | Dockerize — Dockerfile & docker-compose |
| [CCW-27](https://davek.atlassian.net/browse/CCW-27) | CI/CD pipeline — tests, lint, build, version tags |
