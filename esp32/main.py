# Glance by CoraCode — ESP32 Core Firmware
# Splash screen, WiFi connect, NTP sync, API client, carousel loop
#
# HARDWARE: ESP32 DevKitC V4 + KMR-2.0-TFT ST7789 240x320
# FIRMWARE: st7789_mpy

VERSION = "0.2.0"

import time
import network
import ntptime
import gc
import sys
from machine import Pin
import machine
import st7789

import config
import tft_config
from fonts import vga1_8x8, vga2_8x16
from api import get_panels
from api import prefetch_panel
from panels.weather import WeatherPanel
from panels.photo import PhotoPanel
from panels.nowplaying import NowPlayingPanel
from panels.clock import ClockPanel
from panels.status import StatusPanel
from panels.rail import RailPanel
from panels.calendar import CalendarPanel
from panels.kilocode import KilocodePanel

_LOGFILE = "glance.log"
_log_start_ms = None


def _log(msg, level="INFO"):
    global _log_start_ms
    if _log_start_ms is None:
        _log_start_ms = time.ticks_ms()
    
    elapsed = time.ticks_diff(time.ticks_ms(), _log_start_ms)
    secs = elapsed // 1000
    mins = secs // 60
    buf = "+{:d}m{:02d}s".format(mins, secs % 60)
    
    line = "[{} {}] {}".format(buf, level, msg)
    print(line)

# Freeing memory before a memory-heavy render (photo, nowplaying) prevents the
# occasional 'memory allocation failed' OOMs. Emit a throttled free-mem report.
_mem_last_log = 0

def monitor_memory(force=False):
    global _mem_last_log
    now = time.ticks_ms()
    if not force and time.ticks_diff(now, _mem_last_log) < 60000:
        gc.collect()
        return
    _mem_last_log = now
    gc.collect()
    _log("heap free: {} bytes".format(gc.mem_free()))

tft = tft_config.config(rotation=0)
tft.init()
tft.fill(st7789.BLACK)

BORDER = const(0)
HEADER_HEIGHT = const(0)
FOOTER_HEIGHT = const(0)
TEXT_X = const(10)


def draw_splash():
    from fonts import vga2_16x32, vga1_8x16, vga1_8x8
    tft.fill(st7789.BLACK)
    purple = st7789.color565(108, 92, 231)
    grey = st7789.color565(140, 140, 140)
    dim = st7789.color565(160, 160, 160)

    tft.text(vga2_16x32, "GLANCE", 40, 80, purple, st7789.BLACK)

    tft.text(vga1_8x16, "by CoraCode", 90, 120, grey, st7789.BLACK)

    tft.text(vga1_8x16, "ESP32  v" + VERSION, 10, 200, dim, st7789.BLACK)
    tft.text(vga1_8x8, "WiFi: Scanning...", 10, 220, dim, st7789.BLACK)
    


def clear_status_area():
    tft.fill_rect(10, 220, 230, 100, st7789.BLACK)


def connect_wifi():
    _log("WiFi startup begin")
    wlan = network.WLAN(network.STA_IF)
    dim = st7789.color565(160, 160, 160)
    green = st7789.color565(0, 184, 148)
    orange = st7789.color565(255, 150, 0)
    
    clear_status_area()
    
    if wlan.isconnected():
        _log("WiFi already connected: {}".format(wlan.ifconfig()[0]))
        tft.text(vga1_8x8, "Already connected", 10, 220, green, st7789.BLACK)
        tft.text(vga1_8x8, wlan.ifconfig()[0], 10, 235, st7789.WHITE, st7789.BLACK)
        return wlan

    _log("Scanning for {}".format(config.SSID))
    tft.text(vga1_8x8, "Scanning " + config.SSID + "...", 10, 220, dim, st7789.BLACK)
    
    if not wlan.active():
        wlan.active(True)
        time.sleep(2)
    
    nets = wlan.scan()
    n = len(nets)
    _log("Scan found {} networks".format(n))
    found = False
    target_bssid = None
    target_channel = 0
    for n in nets:
        if n[0].decode() == config.SSID:
            found = True
            rssi = n[3]
            target_bssid = n[1]
            target_channel = n[2]
            _log("Found {} ch{} RSSI:{}".format(config.SSID, target_channel, rssi))
            clear_status_area()
            tft.text(vga1_8x8, "Found " + config.SSID, 10, 220, green, st7789.BLACK)
            tft.text(vga1_8x8, "Ch" + str(target_channel) + " RSSI:" + str(rssi), 10, 235, dim, st7789.BLACK)
            break
    
    if not found:
        _log("{} WARN SSID not found".format(config.SSID))
        clear_status_area()
        tft.text(vga1_8x8, config.SSID + " not found", 10, 220, orange, st7789.BLACK)
        y = 240
        for n in nets[:3]:
            tft.text(vga1_8x8, n[0].decode(), 10, y, dim, st7789.BLACK)
            y += 14
        return wlan

    for attempt in range(4):
        _log("WiFi attempt {}/4".format(attempt + 1))
        clear_status_area()
        tft.text(vga1_8x8, "Found " + config.SSID, 10, 220, green, st7789.BLACK)
        tft.text(vga1_8x8, "Ch" + str(target_channel) + " RSSI:" + str(rssi), 10, 235, dim, st7789.BLACK)
        tft.text(vga1_8x8, "Attempt {}/4...".format(attempt + 1), 10, 250, dim, st7789.BLACK)

        if attempt > 0:
            _log("Power cycling WiFi radio")
            wlan.active(False)
            time.sleep(3)
            wlan.active(True)
            time.sleep(5)

        wlan.disconnect()
        time.sleep(0.5)
        if target_bssid:
            wlan.connect(config.SSID, config.PASSWORD, bssid=target_bssid)
        else:
            wlan.connect(config.SSID, config.PASSWORD)

        t = time.ticks_ms()
        while not wlan.isconnected():
            if time.ticks_diff(time.ticks_ms(), t) > 15000:
                break
            time.sleep(0.5)

        clear_status_area()
        if wlan.isconnected():
            _log("WiFi connected: {}".format(wlan.ifconfig()[0]))
            tft.text(vga1_8x8, config.SSID, 10, 220, green, st7789.BLACK)
            tft.text(vga1_8x8, "Connected!", 10, 235, green, st7789.BLACK)
            tft.text(vga1_8x8, wlan.ifconfig()[0], 10, 250, st7789.WHITE, st7789.BLACK)
            time.sleep(0.5)
            return wlan

        status = wlan.status()
        _log("Attempt failed: status={}".format(status))
        tft.text(vga1_8x8, config.SSID, 10, 220, dim, st7789.BLACK)
        if status == 2:
            tft.text(vga1_8x8, "Wrong password?", 10, 235, orange, st7789.BLACK)
        elif status == 1001:
            tft.text(vga1_8x8, "No response", 10, 235, orange, st7789.BLACK)
        else:
            tft.text(vga1_8x8, "Status: " + str(status), 10, 235, orange, st7789.BLACK)

    clear_status_area()
    _log("WARN All WiFi attempts failed")
    tft.text(vga1_8x8, config.SSID, 10, 220, orange, st7789.BLACK)
    tft.text(vga1_8x8, "WiFi unavailable", 10, 235, orange, st7789.BLACK)
    time.sleep(2)
    return wlan


_reconnect_failures = 0

def reconnect_wifi(wlan):
    global _reconnect_failures
    _log("WARN WiFi offline — attempting reconnect", "WARN")
    
    wlan.disconnect()
    time.sleep(0.5)
    wlan.connect(config.SSID, config.PASSWORD)
    t = time.ticks_ms()
    while not wlan.isconnected():
        if time.ticks_diff(time.ticks_ms(), t) > 10000:
            break
        time.sleep(0.5)
    
    if wlan.isconnected():
        _log("WiFi reconnected: {}".format(wlan.ifconfig()[0]), "OK")
        _reconnect_failures = 0
        time.sleep(2)
        sync_time()
        return True

    _reconnect_failures += 1
    if _reconnect_failures >= 2:
        _log("Quick reconnect failed twice — full power cycle", "WARN")
        _reconnect_failures = 0
        wlan.active(False)
        time.sleep(3)
        wlan.active(True)
        time.sleep(5)
        wlan.connect(config.SSID, config.PASSWORD)
        t = time.ticks_ms()
        while not wlan.isconnected():
            if time.ticks_diff(time.ticks_ms(), t) > 15000:
                break
            time.sleep(0.5)
        if wlan.isconnected():
            _log("WiFi reconnected after power cycle: {}".format(wlan.ifconfig()[0]), "OK")
            time.sleep(2)
            sync_time()
            return True

    _log("ERR Reconnect failed", "ERR")
    return False


def sync_time():
    green = st7789.color565(0, 184, 148)
    orange = st7789.color565(255, 150, 0)

    for attempt in range(3):
        tft.fill_rect(10, 250, 230, 20, st7789.BLACK)
        tft.text(vga1_8x8, "NTP {}/3...".format(attempt + 1), 10, 250, st7789.color565(160, 160, 160), st7789.BLACK)

        try:
            ntptime.settime()
            _log("NTP synced")
            tft.fill_rect(10, 250, 230, 20, st7789.BLACK)
            tft.text(vga1_8x8, "NTP synced", 10, 250, green, st7789.BLACK)
            return True
        except Exception:
            _log("NTP attempt {} failed".format(attempt + 1), "WARN")
            time.sleep(1)

    _log("ERR NTP all attempts failed", "ERR")
    tft.fill_rect(10, 250, 230, 20, st7789.BLACK)
    tft.text(vga1_8x8, "NTP failed", 10, 250, orange, st7789.BLACK)
    return False


def main():
    draw_splash()
    wlan = connect_wifi()
    if wlan.isconnected():
        time.sleep(2)
    sync_time()

    time.sleep(1)
    tft.fill(st7789.BLACK)

    dim = st7789.color565(160, 160, 160)
    green = st7789.color565(0, 184, 148)

    tft.text(vga2_8x16, "Loading...", 10, 80, dim, st7789.BLACK)
    tft.text(vga1_8x8, "Initialising panels", 10, 110, dim, st7789.BLACK)

    panels = [
        ClockPanel(tft),
        StatusPanel(tft, wlan, VERSION),
        WeatherPanel(tft),
        PhotoPanel(tft),
        NowPlayingPanel(tft),
        RailPanel(tft),
        CalendarPanel(tft),
        KilocodePanel(tft),
    ]

    tft.text(vga1_8x8, str(len(panels)) + " panels loaded", 10, 125, green, st7789.BLACK)
    tft.text(vga1_8x8, "Fetching config...", 10, 145, dim, st7789.BLACK)

    panel_list = get_panels()
    panel_order = [p["type"] for p in panel_list] if panel_list else []
    panel_intervals = {p["type"]: p["interval"] for p in panel_list} if panel_list else {}
    extend_on_active = {p["type"]: p.get("extend_on_active", False) for p in panel_list} if panel_list else {}

    if panel_list:
        enabled = [p["type"] for p in panel_list if p.get("enabled", True)]
        tft.text(vga1_8x8, str(len(panel_list)) + " panels from server", 10, 160, green, st7789.BLACK)
        tft.text(vga1_8x8, "Starting carousel...", 10, 180, dim, st7789.BLACK)
    else:
        tft.text(vga1_8x8, "Using local defaults", 10, 160, st7789.color565(255, 150, 0), st7789.BLACK)

    time.sleep(0.5)

    panel_map = {p.type_name(): p for p in panels}

    current_index = 0
    rotation_count = 0
    default_interval = 10

    _log("Carousel starting with {} panels".format(len(panel_order) if panel_order else len(panels)))
    offline = not wlan.isconnected()
    reconnect_interval = 15000
    last_reconnect_attempt = 0
    last_heartbeat = time.ticks_ms()
    while True:
        gc.collect()

        if time.ticks_diff(time.ticks_ms(), last_heartbeat) > 60000:
            last_heartbeat = time.ticks_ms()
            _log("Heartbeat: wifi={} mem={}K".format(wlan.isconnected(), gc.mem_free() // 1024))

        if not wlan.isconnected():
            remaining = reconnect_interval - time.ticks_diff(time.ticks_ms(), last_reconnect_attempt)
            if remaining <= 0:
                last_reconnect_attempt = time.ticks_ms()
                if reconnect_wifi(wlan):
                    offline = False
                else:
                    offline = True
            elif remaining < reconnect_interval - 2000:
                pass

        if len(panel_order) > 0:
            panel = panel_map.get(panel_order[current_index])
        else:
            panel = panels[current_index % len(panels)]

        interval = panel_intervals.get(panel.type_name(), default_interval)

        if panel is not None:
            _log("Panel {}/{}: {}".format(current_index + 1, len(panel_order) if panel_order else len(panels), panel.type_name()))
            monitor_memory()
            panel.render()
            if panel.skip:
                _log("  -> skipped")
                current_index += 1
                if current_index >= len(panel_order) or current_index >= len(panels):
                    current_index = 0
                continue
            

        next_index = current_index + 1
        if next_index >= len(panel_order) or next_index >= len(panels):
            next_index = 0
        next_type = panel_order[next_index] if len(panel_order) > 0 else panels[next_index % len(panels)].type_name()

        prefetch_panel(next_type)

        start = time.ticks_ms()
        while time.ticks_diff(time.ticks_ms(), start) < interval * 1000:
            if panel is not None and extend_on_active.get(panel.type_name(), False):
                panel.update()

            if time.ticks_diff(time.ticks_ms(), start) >= interval * 1000:
                break
            time.sleep(0.1)

        current_index += 1
        if current_index >= len(panel_order) or current_index >= len(panels):
            current_index = 0

        rotation_count += 1
        if rotation_count >= max(len(panel_order), 5) or rotation_count >= len(panels):
            rotation_count = 0
            if wlan.isconnected():
                _log("Refreshing panel config")
                new_panels = get_panels()
                if new_panels:
                    panel_order = [p["type"] for p in new_panels]
                    panel_intervals = {p["type"]: p["interval"] for p in new_panels}
                    extend_on_active = {p["type"]: p.get("extend_on_active", False) for p in new_panels}
                    _log("Panel config refreshed: {} panels".format(len(new_panels)))
            gc.collect()


main()
