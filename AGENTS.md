# Glance by CoraCode

## Project Overview

This is an ESP32-based home dashboard that displays a rotating carousel of information panels on a 2.0" ST7789 display.

## Architecture

- **ESP32** (st7789_mpy firmware) — displays panels, polls backend via HTTP
- **Go backend** (chi + sqlx + Postgres) — serves panel data, manages photos, integrates with weather and Sonos
- **Docker Compose** — backend + Postgres

## Key Files

- `/plans/` — implementation plan and design decisions
- `/esp32/` — MicroPython firmware for the ESP32
- `/backend/` — Go API server

## Development Workflow

1. Update `plans/` when making design changes
2. Backend: Docker Compose up, `go run .` in `backend/`
3. ESP32: Upload via `mpremote`, test on hardware
4. Version tags: `v*` triggers Docker image build

## Conventions

- Use `X-API-Key` header for backend auth
- ESP32 polls `/api/panels` on boot, then each panel type on rotation
- Photos stored as baseline JFIF JPG (240×320) for ESP32 compatibility
- Sonos polling: 2-3s intervals while now-playing panel is active
