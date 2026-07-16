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
# SCK=10, MOSI=11, RST=3, CS=4, DC=0
SPI(1, baudrate=20000000, polarity=1, phase=1, sck=Pin(10), mosi=Pin(11)),
reset=Pin(3, Pin.OUT),
cs=Pin(4, Pin.OUT),
dc=Pin(0, Pin.OUT),
```

All proposed pins avoid the flash SPI bus (12-17), USB-JTAG (18-19), and strapping conflicts.

### 2. Firmware

Use `st7789_mpy` firmware for C3: `GENERIC_C3/firmware.bin`

Flash command differs: `esptool.py --chip esp32c3 write_flash 0x0 firmware.bin`
(ESP32 uses `-z 0x1000`, C3 uses `0x0`)

### 3. WiFi Power Cycling

The C3 has a newer WiFi stack. The aggressive 8-second power cycling between retries
may not be needed. Consider reducing `time.sleep()` values on retry or skipping the
power cycle entirely — test on hardware first.

## Should Test

| Concern | Risk |
|---------|------|
| `wlan.connect(..., bssid=target_bssid)` — C3 firmware may not support `bssid=` kwarg | Low — code has fallback without bssid |
| Memory — C3 has ~18% less heap (400KB vs 520KB SRAM) | Medium — test with large photos, add `gc.collect()` before JPG decode |
| WiFi reconnection stability | Low — C3 WiFi is generally more reliable |

## No Changes Needed (Fully Portable)

- `network.WLAN` API — identical
- `wlan.scan()`, `wlan.status()`, `wlan.status('rssi')` — identical
- `ntptime.settime()` — pure Python, portable
- `time.ticks_ms()`, `time.ticks_diff()` — portable
- `urequests`, `socket`, `ujson` — portable
- `gc.collect()`, `gc.mem_free()` — identical API
- `st7789` driver / fonts / JPG decode — same API, C3 firmware exists
- `/icons/` filesystem path — identical
- All panel files — no chip-specific code
- `main.py` WiFi/NTP/pre-fetch logic — fully portable
