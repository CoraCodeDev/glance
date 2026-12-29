# ESP32-C3 Migration Notes

## Overview

Moving from ESP32 DevKitC V4 (ESP32-WROOM-32) to an ESP32-C3 board (XIAO ESP32C3, C3 Zero, etc.)
requires changes in 3 areas. Most Python code is portable — the main work is pin mapping.

## Required Changes

### 1. tft_config.py — SPI Pin Mapping

The display uses SPI(1) with ESP32-specific pins (18=SCK, 23=MOSI, 4=RST, 5=CS, 2=DC).
GPIO 23 doesn't exist on C3 (max is GPIO 21). Create `tft_config_c3.py`:

```python
# ESP32-C3: SPI(1) with C3-safe pins
# SCK=4, MOSI=6, RST=3, CS=7, DC=0
SPI(1, baudrate=20000000, polarity=1, phase=1, sck=Pin(4), mosi=Pin(6)),
reset=Pin(3, Pin.OUT),
cs=Pin(7, Pin.OUT),
dc=Pin(0, Pin.OUT),
```

All proposed pins avoid the flash SPI bus (12-17), USB-JTAG (18-19), and strapping conflicts.

#### Waveshare ESP32-C3-Zero wiring

Wire by the silkscreen number printed on the board (Waveshare labels pads with the GPIO number directly). Solder in physical pad order, top to bottom along pads 2-11, skipping the unused pads:

| Done | C3-Zero silkscreen | GPIO | LCD pin |
|------|--------------------|------|---------|
| ☐ | 5V | — | Do not connect |
| ☐ | GND | — | GND |
| ☐ | 3V3 | — | VCC |
| ☐ | 0 | GPIO0 | DC |
| — | 1 | GPIO1 | skip |
| — | 2 | GPIO2 | skip (strapping pin) |
| ☐ | 3 | GPIO3 | RST |
| ☐ | 4 | GPIO4 | SCL |
| — | 5 | GPIO5 | skip |
| ☐ | 6 | GPIO6 | SDA |
| ☐ | 7 | GPIO7 | CS |

7 wires total. Everything from pad 8 (GPIO8) upward stays empty. If the LCD module has an extra BLK/LED pin, connect that one to 3V3 as an 8th wire; otherwise leave it unconnected.

> **Do not use SCK=10 / MOSI=11** as in earlier drafts of this note: on the Waveshare C3-Zero, GPIO11 has no exposed pad, and GPIO10 drives the onboard WS2812 RGB LED.

### 2. Firmware

Use `st7789_mpy` firmware for C3: `GENERIC_C3/firmware.bin`

Flash command differs: `esptool.py --chip esp32c3 write_flash 0x0 firmware.bin`
(ESP32 uses `-z 0x1000`, C3 uses `0x0`)

> **Fonts must be uploaded on C3:** `GENERIC-7789` freezes the `fonts` package into
> firmware, but `GENERIC_C3` only freezes `st7789` — booting without them fails with
> `ImportError: no module named 'fonts'` at `main.py:20`. Upload `esp32/fonts/`
> (the four modules Glance imports, vendored from `russhughes/st7789_mpy`
> `fonts/bitmap/`, MIT) to the device `/fonts/` directory. Verified on Waveshare
> ESP32-C3-Zero with MicroPython 1.29.0 (`ESP32_GENERIC_C3`): with fonts uploaded,
> the device boots, connects WiFi, and runs the full carousel.

### 3. WiFi Power Cycling

The C3 has a newer WiFi stack. The aggressive 8-second power cycling between retries
may not be needed. Consider reducing `time.sleep()` values on retry or skipping the
power cycle entirely — test on hardware first.

## Should Test

| Concern | Risk |
|---------|------|
| `wlan.connect(..., bssid=target_bssid)` — C3 firmware may not support `bssid=` kwarg | **Verified working** on `GENERIC_C3` MicroPython 1.29.0 — connected on attempt 1 (no power-cycle needed) |
| Memory — C3 has ~18% less heap (400KB vs 520KB SRAM) | Medium — test with large photos, add `gc.collect()` before JPG decode |
| WiFi reconnection stability | Low — C3 WiFi is generally more reliable |

## No Changes Needed (Fully Portable)

- `network.WLAN` API — identical
- `wlan.scan()`, `wlan.status()`, `wlan.status('rssi')` — identical
- `ntptime.settime()` — pure Python, portable
- `time.ticks_ms()`, `time.ticks_diff()` — portable
- `urequests`, `socket`, `ujson` — portable
- `gc.collect()`, `gc.mem_free()` — identical API
- `st7789` driver / JPG decode — same API, C3 firmware exists (fonts package itself must be uploaded — see Firmware above)
- `/icons/` filesystem path — identical
- All panel files — no chip-specific code
- `main.py` WiFi/NTP/pre-fetch logic — fully portable
