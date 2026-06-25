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

## Development Guardrails

### Branch & Commit Rules

1. **Branch per story**: Each Jira story is implemented on a new branch. Branch naming: `feature/GLA-XX-short-slug` (e.g. `feature/GLA-15-go-backend-core`).
2. **No direct commits to main**: All work happens on feature branches. Never commit directly to `main`.
3. **PR-only merges**: All code reaching `main` must go through a pull request. No force-push to main, no bypassing PR checks.
4. **Branch from main**: Create feature branches from the latest `main`. Rebase onto `main` before opening PR if behind.

### Story Gates

5. **Pre-work gate**: Before starting implementation on any Jira story, verify:
   - Story has a scoped implementation plan in its description
   - Story has specific, testable acceptance criteria listed
   - Story has a link to the relevant Confluence documentation
   - If any of these are missing, add them (or request them) before writing code
6. **Completion gate**: A story is not done until:
   - Every acceptance criterion has been met and verified
   - Code has been pushed to the feature branch
   - PR has been opened, reviewed, and merged to `main`
   - Jira story is transitioned to Done

### Commit Conventions

7. **Reference Jira key**: Include the Jira issue key in commit messages (e.g. `feat(GLA-15): add chi router and health endpoint`)
8. **Keep commits focused**: Each commit should represent one logical change. Avoid mixing unrelated changes in one commit.

- Use `X-API-Key` header for backend auth
- ESP32 polls `/api/panels` on boot, then each panel type on rotation
- Photos stored as baseline JFIF JPG (240×320) for ESP32 compatibility
- Sonos polling: 2-3s intervals while now-playing panel is active
