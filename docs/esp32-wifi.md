# ESP32 WiFi Connection Troubleshooting

## Problem

ESP32 DevKitC V4 with `st7789_mpy` firmware (MicroPython 1.20.0) intermittently fails to 
connect to WiFi. Symptom: SSID appears in scan results but `wlan.connect()` returns status 
1001 (`STAT_NO_AP_FOUND` — "No response from AP").

## Root Cause

The ESP32 WiFi stack can enter a stale state after repeated failed connection attempts, 
particularly on the older ESP32 (non-C3) chips. The radio can see beacons from the AP but 
the association/authentication handshake fails silently.

## Fix (applied in `esp32/main.py` `connect_wifi()`)

### 1. Scan-first approach with BSSID targeting

Scan for available networks before attempting to connect. Cache the target AP's BSSID 
(MAC address) and use it explicitly in the connect call:

```python
nets = wlan.scan()
for n in nets:
    if n[0].decode() == config.SSID:
        target_bssid = n[1]  # MAC address
        break

wlan.connect(config.SSID, config.PASSWORD, bssid=target_bssid)
```

BSSID-based connection is more reliable than SSID-only because it avoids any ambiguity if 
multiple APs share the same SSID, and forces the radio to target a specific access point.

### 2. Power cycle between retries

On attempts 2-4, fully power-cycle the WiFi radio:

```python
wlan.active(False)
time.sleep(3)
wlan.active(True)
time.sleep(5)
```

This clears the WiFi stack to a fresh state. Without this, the radio can remain in a 
partially-initialized state where it can hear beacons but cannot complete associations.

### 3. On-screen status feedback

The display shows the current WiFi state at each step:

| Screen text | Meaning |
|---|---|
| `Scanning NSW...` | Active scan in progress |
| `Found NSW` + `Ch1 RSSI:-63` | AP found with channel and signal strength |
| `Attempt 1/4...` | Connection attempt in progress |
| `Connected!` + IP | Success |
| `No response` | Status 1001 — AP not responding to association |
| `Wrong password?` | Status 2 — authentication failure |
| `WiFi unavailable` | All 4 attempts failed |

### 4. DHCP settle delay

After WiFi connects, wait 2 seconds before NTP sync to allow DHCP to finalize the IP 
lease:

```python
if wlan.isconnected():
    time.sleep(2)
```

### 5. NTP retry with visual feedback

NTP sync has 3 attempts with on-screen progress:

```python
for attempt in range(3):
    tft.text("NTP {}/3...".format(attempt + 1))
    try:
        ntptime.settime()
        tft.text("NTP synced")  # green
        return True
    except Exception:
        time.sleep(1)
tft.text("NTP failed")  # orange
```

## Hardware Notes

- This fix targets the ESP32 DevKitC V4 (ESP32-WROOM-32, non-C3)
- ESP32-C3 boards (XIAO ESP32C3, C3 Zero) have a newer WiFi stack and may not need the 
  power-cycling approach
- If using an ESP32-C3, the `bssid=` parameter in `wlan.connect()` may not be supported 
  in all MicroPython builds — test first

## Future Improvements

- Consider migrating to ESP32-C3 hardware for better WiFi reliability
- Add watchdog timer reset if WiFi stays disconnected for >5 minutes
- Add `wlan.config(reconnects=5)` if supported by firmware
