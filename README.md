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

- [Confluence — Glance Project Overview](https://davek.atlassian.net/wiki/spaces/GLA/pages/44695576)
- [Confluence — Implementation Plan](https://davek.atlassian.net/wiki/spaces/GLA/pages/44859393)
- [Jira — GLA Project Board](https://davek.atlassian.net/jira/software/projects/GLA)

### Epic Stories

| Issue | Summary |
|-------|---------|
| [GLA-1](https://davek.atlassian.net/browse/GLA-1) | Glance Backend — Go API Server |
| [GLA-2](https://davek.atlassian.net/browse/GLA-2) | Glance ESP32 — MicroPython Firmware |
| [GLA-3](https://davek.atlassian.net/browse/GLA-3) | Glance Sonos — UPnP Integration |
| [GLA-4](https://davek.atlassian.net/browse/GLA-4) | Glance Weather — Open-Meteo Integration |
| [GLA-5](https://davek.atlassian.net/browse/GLA-5) | Glance Photos — Upload Management & Service |
| [GLA-6](https://davek.atlassian.net/browse/GLA-6) | Glance Integration Testing |

### Backend Subtask Stories (GLA-1)

| Issue | Summary |
|-------|---------|
| [GLA-7](https://davek.atlassian.net/browse/GLA-7) | Database schema — photos & panel_config tables |
| [GLA-8](https://davek.atlassian.net/browse/GLA-8) | Go backend core — router, auth, health, version |
| [GLA-9](https://davek.atlassian.net/browse/GLA-9) | Panel API endpoints — weather, photo, sonos, panels list |
| [GLA-10](https://davek.atlassian.net/browse/GLA-10) | Weather service — Open-Meteo client with caching |
| [GLA-11](https://davek.atlassian.net/browse/GLA-11) | Photo service — upload, convert, store, serve |
| [GLA-12](https://davek.atlassian.net/browse/GLA-12) | Admin web UI — photo management & panel config |
| [GLA-13](https://davek.atlassian.net/browse/GLA-13) | Dockerize — Dockerfile & docker-compose |
| [GLA-14](https://davek.atlassian.net/browse/GLA-14) | CI/CD pipeline — tests, lint, build, version tags |
