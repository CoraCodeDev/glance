# Glance by CoraCode

![Glance in its 3D-printed enclosure](https://makerworld.bblmw.com/makerworld/model/US61f7339a8f7d75/design/c2d52ee4ba3eba14.jpg)

A home dashboard on a 2.0" ST7789 IPS display powered by an ESP32, backed by a Go API server with Postgres.

The 3D-printed enclosure and desk stand are on MakerWorld:
[Glance model 3192511](https://makerworld.com/en/models/3192511-glance).
See [`hardware/README.md`](hardware/README.md) for the bill of materials,
print settings and assembly guide.

## Hardware

| Component | Detail |
|-----------|--------|
| ESP32 | ESP32-WROOM-32 (DevKitC V4), 4MB flash — or a Waveshare ESP32-C3-Zero for the printed-enclosure build (see below) |
| Display | KMR-2.0-TFT, 2.0" IPS 240×320, ST7789V |
| Enclosure | 3D-printed case + desk stand — [MakerWorld model](https://makerworld.com/en/models/3192511-glance), making guide in [`hardware/`](hardware/README.md) |

### Downloads

- Enclosure model: [MakerWorld — Glance (design 3192511)](https://makerworld.com/en/models/3192511-glance) (the `.3mf` will also land in `hardware/` in this repo — see `hardware/README.md` for its status)
- Making instructions, BOM and print settings: [`hardware/README.md`](hardware/README.md)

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

> Building the printed enclosure with a Waveshare ESP32-C3-Zero instead?
> Follow the C3-Zero wiring and firmware notes in
> [`docs/esp32-c3-migration.md`](docs/esp32-c3-migration.md) and
> `esp32/tft_config_c3.py` — that document is authoritative for C3-Zero
> pin mapping. See also [`hardware/README.md`](hardware/README.md).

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
nano .env  # set GLANCE_API_KEY and DB_PASSWORD (and ADMIN_PASSWORD on the server)
```

Then either:

**Option A — Prebuilt image (recommended for users):** the production
compose file pulls `ghcr.io/coracodedev/glance` for you — no local build.

```bash
docker compose -f docker-compose.prod.yml up -d
```

For reproducible deploys, pin a version tag (`:vX.Y.Z`) instead of
`:latest` in the `image:` line in `docker-compose.prod.yml`, and update
with `docker compose -f docker-compose.prod.yml pull` (then `up -d` again).

> While this repo is still private (testing), run `docker login ghcr.io`
> with a read:packages token first; once public, no login is needed.

**Option B — Build from source (developers):**

```bash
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

## Configuring Panels

Once the backend is running, open the admin UI at
`http://<your-host>:8080/admin/`:

- **Panels** (`/admin/panels`): enable/disable panels, set their display
  order and on-screen interval, and "extend on active" behaviour.
- **Per-panel settings**: weather location, rail station, calendar feed,
  Kilocode API key, Sonos/now-playing player, and photo upload/toggle —
  see [`hardware/README.md`](hardware/README.md#configuring-panels) for
  the full list.

Secrets (rail credentials, API keys, calendar feed URLs) are entered in
the admin UI or via environment variables — never commit them.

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

## Links

- [MakerWorld — Glance enclosure (design 3192511)](https://makerworld.com/en/models/3192511-glance)
- [Hardware and making guide](hardware/README.md)
- [CoraCode](https://coracode.co.uk)
- See `plans/` for the full implementation plan, and `docs/` for ESP32-C3 migration and WiFi notes.

## Licence

Code in this repository is MIT-licensed — see [`LICENSE`](LICENSE). The
3D enclosure model is licensed separately (CC BY-NC-SA as published);
see [`hardware/README.md`](hardware/README.md#licence-for-the-enclosure).
