# Glance enclosure and making guide

![Glance in its 3D-printed enclosure](https://makerworld.bblmw.com/makerworld/model/US61f7339a8f7d75/design/c2d52ee4ba3eba14.jpg)

Glance is a small home dashboard: a 2.0" ST7789 TFT display driven by an
ESP32, showing a rotating carousel of panels (clock, weather, photos,
now playing, rail departures, calendar, status and more) served by a small
Go backend. This guide covers the printed enclosure and putting a unit
together, plus the backend/panel configuration needed for a complete
build. The software itself is documented in the [root README](../README.md).

3D model: [Glance on MakerWorld](https://makerworld.com/en/models/3192511-glance)
(designer: Dave K)

## Licence for the enclosure

The enclosure files are published on MakerWorld under
**CC BY-NC-SA 4.0 (Creative Commons Attribution-NonCommercial-ShareAlike)**,
and this guide mirrors that licence for the enclosure. The code in this
repository is MIT-licensed (see the root `LICENSE`); the MIT licence does
**not** cover the enclosure model.

> Whether the non-commercial (NC) restriction stays, or the model is
> re-published under CC BY-SA, was still an open decision when this guide
> was written. If you fork the model, check the MakerWorld page (and this
> file) for the current terms before sharing or selling prints.

## Model files

The model file is **not in this repository yet**. Dave will add it before
the repository goes public, at the expected location:

- `hardware/glance-enclosure.3mf` (~1.3 MB; single plate/print profile)
  — **not yet committed, do not expect it in this checkout**

Until then, download the model from MakerWorld:
<https://makerworld.com/en/models/3192511-glance>

If editable source files are supplied later (e.g. FreeCAD sources or
STEP exports), they are expected to live under `hardware/` alongside the
`.3mf`. There are no FreeCAD/STEP sources in the repo at the time of
writing — say so plainly rather than assuming otherwise.

## Bill of materials

| Part | Quantity | Notes |
|------|----------|-------|
| 2.0" TFTSPI display (ST7789, 240x320) | 1 | The enclosure is sized for a 2.0" ST7789 TFT module |
| Waveshare ESP32-C3-Zero | 1 | The enclosure is tailored to this board |
| M3 screws | see below | Count needs checking — see discrepancy note |
| PLA filament | — | Example used on MakerWorld: PLA Basic, Mistletoe Green; any suitable PLA works |

> **M3 screw count — discrepancy to check:** the MakerWorld bill of
> materials lists "M3 x 5 Screw x2" (two screws), while the MakerWorld
> summary text says "4 x M3 Screws (for securing the base)". Both numbers
> are quoted here as published; they do not agree. Check the model/BOM
> when you print and use the count that matches your printed parts —
> and if you spot which is correct, please open an issue or PR.
> This guide deliberately does not silently pick one.

You will also need jumper wires or solder for the display connections
(see Wiring below), and a USB cable/power supply for the ESP32-C3-Zero.

## Print settings

Published MakerWorld print profile (models/3192511-glance, single plate):

| Setting | Value |
|---------|-------|
| Layer height | 0.2 mm |
| Walls | 2 |
| Infill | 15% (profile); 15-20% recommended in the model summary |
| Plate | 1 plate |

The example print on MakerWorld used PLA Basic (Mistletoe Green). Other
PLA colours/materials that fit the same profile should be fine.

Design features to know about:

- **Snug clip-fit top** — the top clips on for easy access while wiring,
  rather than needing screws to close the case.
- **Low-profile desk stand** — angled for desk-level viewing of the
  dashboard.

## Assembly

1. Print the enclosure (settings above) and clean up the plate.
2. Test-fit the display and the ESP32-C3-Zero in the case before wiring;
   check the clip-fit top closes cleanly.
3. Wire the display to the ESP32-C3-Zero following the wiring references
   below — do not guess pin numbers.
4. Seat the board and display, route the cable neatly, and close the
   clip-fit top.
5. Secure the base with the M3 screws (see the screw-count note above).
6. Flash and upload the firmware (below), power the unit, and check the
   carousel on the desk stand.

## Wiring

Follow the pin configuration in this repo — it is the authoritative
source, and this guide does not duplicate it:

- Classic ESP32 (ESP32-WROOM-32) builds: the **Wiring** table in the
  [root README](../README.md#wiring) and `esp32/tft_config.py`.
- Waveshare ESP32-C3-Zero builds (the enclosure target): the
  **Waveshare ESP32-C3-Zero wiring** table in
  [`docs/esp32-c3-migration.md`](../docs/esp32-c3-migration.md) and
  `esp32/tft_config_c3.py` (upload that file on the device as
  `tft_config.py`). That document supersedes earlier draft pin-outs —
  use the files in this repo, not numbers from elsewhere.

## Firmware build and upload

Summary only — follow the [root README Quick Start](../README.md#quick-start)
for the classic ESP32 flow, and `docs/esp32-c3-migration.md` for the
C3-Zero flow (including its `GENERIC_C3` firmware and flashing at `0x0`):

1. `cp esp32/config.example.py esp32/config.py` and set your WiFi
   SSID/password, the backend API key (`API_KEY` must match
   `GLANCE_API_KEY` on the server) and the backend address. `config.py`
   is gitignored — never commit it with real credentials.
2. Flash the MicroPython firmware for your board (see the references
   above).
3. Upload the ESP32 code with `mpremote`, e.g. `esp32/main.py`,
   `esp32/tft_config.py`, `esp32/config.py`, the panel modules in
   `esp32/panels/`, `esp32/api.py`, the weather icons in `esp32/icons/`,
   and — on C3-Zero builds — the `esp32/fonts/` package (required there;
   see the migration doc). For C3-Zero units upload
   `esp32/tft_config_c3.py` to the device as `tft_config.py`.
4. `mpremote reset` and watch the device boot and join WiFi.

## Backend

The backend (Go + Postgres via Docker Compose) serves the panel data.
Follow the root README Quick Start: copy `.env.example` to `.env`, set
`GLANCE_API_KEY`, `ADMIN_PASSWORD` and `DB_PASSWORD`, then run `docker compose up -d`.
The admin UI is then at `http://<your-host>:8080/admin/` (sign in with
the admin password configured on the server).

## Configuring panels

Panels are enabled, ordered and timed in the admin UI:

- **All panels:** `http://<your-host>:8080/admin/panels` — one row per
  panel type with **Order** (display order), **Interval (seconds)**
  (how long it stays on screen), **Enabled**, and **Extend on Active**
  (leave the panel up longer while it is active, e.g. now playing).
  Press **Save Changes**; what you see in the form is what is saved.
  Panel types in this build: `clock`, `weather`, `photo`, `nowplaying`,
  `calendar`, `rail`, `status`, `kilocode`.
- **Per-panel settings** (left-hand admin navigation):
  - Weather — location name, latitude/longitude (`/admin/weather`)
  - Rail departures — station code/name and your rail account
    (`/admin/rail`)
  - Calendar — ICS/iCal feed URL and display name (`/admin/calendar`)
  - Kilocode balance — API key (`/admin/kilocode`)
  - Now playing (Sonos) — player/zone, discovery method, IP range and
    timeout (`/admin/sonos`, labelled "Now Playing")
  - Photos — upload, enable/disable and delete photos (`/admin/photos`)

### Secrets

Set credentials through the admin UI forms above or through server
environment variables (see `.env.example` for the backend and
`esp32/config.example.py` for the device) — for example the rail
username/password, the Kilocode API key, a calendar ICS URL, the
backend `GLANCE_API_KEY`, and the admin password. These belong in your
local `.env` / `esp32/config.py` (both gitignored) or in the backend
database via the admin UI. **Never commit them to git**, and do not paste
them into issues or logs.

## Day-to-day use

- The display rotates through the enabled panels in the order and at the
  intervals you set at `/admin/panels`; "Extend on Active" panels stay
  longer while active.
- Add or remove photos from `/admin/photos`; photos are converted by the
  backend for the display.
- Change panels, weather location, rail station or Sonos player in the
  admin UI — no reflash is needed for those.
- Help: open a GitHub issue in this repository (please do not include
  passwords, API keys or ICS URLs in the report), or check the
  [MakerWorld model page](https://makerworld.com/en/models/3192511-glance)
  for enclosure-specific questions.
