# Glance by CoraCode — ESP32 Core Firmware
# Splash screen, WiFi connect, NTP sync, API client, carousel loop
#
# HARDWARE: ESP32 DevKitC V4 + KMR-2.0-TFT ST7789 240x320
# FIRMWARE: st7789_mpy

VERSION = "0.1.0"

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
from panels.weather import WeatherPanel
from panels.photo import PhotoPanel
from panels.nowplaying import NowPlayingPanel
from panels.clock import ClockPanel
from panels.status import StatusPanel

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
    tft.text(vga1_8x8, "Connecting...", 10, 240, dim, st7789.BLACK)
    


def connect_wifi():
    wlan = network.WLAN(network.STA_IF)
    
    if wlan.isconnected():
        return wlan

    for attempt in range(2):
        wlan.active(False)
        time.sleep(2)
        wlan.active(True)
        time.sleep(4)

        wlan.connect(config.SSID, config.PASSWORD)

        t = time.ticks_ms()
        while not wlan.isconnected():
            if time.ticks_diff(time.ticks_ms(), t) > 10000:
                break
            time.sleep(0.5)

        if wlan.isconnected():
            tft.text(vga1_8x8, "WiFi connected", 10, 220,
                     st7789.color565(0, 184, 148), st7789.BLACK)
            tft.text(vga1_8x8, wlan.ifconfig()[0], 10, 235,
                     st7789.WHITE, st7789.BLACK)
            return wlan

    tft.text(vga1_8x8, "WiFi unavailable", 10, 220,
             st7789.color565(255, 150, 0), st7789.BLACK)
    time.sleep(2)
    return wlan


def reconnect_wifi(wlan):
    wlan.connect(config.SSID, config.PASSWORD)
    t = time.ticks_ms()
    while not wlan.isconnected():
        if time.ticks_diff(time.ticks_ms(), t) > 10000:
            return False
        time.sleep(0.5)
    return True


def sync_time():
    try:
        ntptime.settime()
        tft.text(vga1_8x8, "NTP synced", 10, 250,
                 st7789.color565(0, 184, 148), st7789.BLACK)
        
    except Exception as e:
        tft.text(vga1_8x8, "NTP failed", 10, 250,
                 st7789.color565(225, 112, 85), st7789.BLACK)
        
        time.sleep(1)


def main():
    draw_splash()
    wlan = connect_wifi()
    sync_time()

    time.sleep(1)
    tft.fill(st7789.BLACK)
    tft.text(vga2_8x16, "Loading...", 10, 100, st7789.color565(160, 160, 160), st7789.BLACK)

    panels = [
        ClockPanel(tft),
        StatusPanel(tft, wlan, VERSION),
        WeatherPanel(tft),
        PhotoPanel(tft),
        NowPlayingPanel(tft),
    ]

    panel_list = get_panels()
    panel_order = [p["type"] for p in panel_list] if panel_list else []
    panel_intervals = {p["type"]: p["interval"] for p in panel_list} if panel_list else {}
    extend_on_active = {p["type"]: p.get("extend_on_active", False) for p in panel_list} if panel_list else {}

    panel_map = {p.type_name(): p for p in panels}

    current_index = 0
    rotation_count = 0
    default_interval = 10

    offline = not wlan.isconnected()
    while True:
        gc.collect()

        if not wlan.isconnected() and not offline:
            reconnect_wifi(wlan)

        if len(panel_order) > 0:
            panel = panel_map.get(panel_order[current_index])
        else:
            panel = panels[current_index % len(panels)]

        interval = panel_intervals.get(panel.type_name(), default_interval)

        if panel is not None:
            panel.render()
            if panel.skip:
                current_index += 1
                if current_index >= len(panel_order) or current_index >= len(panels):
                    current_index = 0
                continue
            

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
                new_panels = get_panels()
                if new_panels:
                    panel_order = [p["type"] for p in new_panels]
                    panel_intervals = {p["type"]: p["interval"] for p in new_panels}
                    extend_on_active = {p["type"]: p.get("extend_on_active", False) for p in new_panels}
            gc.collect()


main()
