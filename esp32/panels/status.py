# Status panel renderer
# Branding, WiFi, IP, RSSI, uptime, free memory, firmware version

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x8, vga1_8x16, vga2_16x32
import time
import gc
import network
import config


class StatusPanel(Panel):
    def __init__(self, tft, wlan, version="0.1.0"):
        super().__init__(tft)
        self.wlan = wlan
        self.version = version
        self._boot_time = time.ticks_ms()

    def render(self):
        self._draw()

    def update(self):
        self._draw()

    def _draw(self):
        self.tft.fill(st7789.BLACK)

        purple = st7789.color565(108, 92, 231)
        muted = st7789.color565(160, 160, 160)
        dim = st7789.color565(130, 130, 130)
        green = st7789.color565(0, 184, 148)
        orange = st7789.color565(255, 150, 0)
        red = st7789.color565(225, 112, 85)
        white = st7789.WHITE

        self.tft.text(vga2_16x32, "GLANCE", 30, 30, purple, st7789.BLACK)
        self.tft.text(vga1_8x16, "by CoraCode", 90, 70, dim, st7789.BLACK)
        self.tft.text(vga1_8x8, "v" + self.version, 140, 90, st7789.color565(100, 100, 100), st7789.BLACK)

        y = 120
        font = vga1_8x16

        try:
            ssid = config.SSID
        except Exception:
            ssid = "Unknown"

        connected = self.wlan.isconnected() if self.wlan else False
        if connected:
            ip = self.wlan.ifconfig()[0]
            rssi = self.wlan.status("rssi")
            bars = self._rssi_bars(rssi)

            self.tft.text(font, ssid, TEXT_X, y, white, st7789.BLACK)
            y += 22
            self.tft.text(font, "WiFi " + bars, TEXT_X, y, green, st7789.BLACK)
            y += 22
            self.tft.text(font, "IP  " + ip, TEXT_X, y, muted, st7789.BLACK)
            y += 22
            self.tft.text(font, "Sig " + str(rssi) + "dBm", TEXT_X, y, muted, st7789.BLACK)
        else:
            self.tft.text(font, ssid, TEXT_X, y, white, st7789.BLACK)
            y += 22
            self.tft.text(font, "WiFi disconnected", TEXT_X, y, red, st7789.BLACK)
            y += 22
            self.tft.text(font, "Retrying 30s...", TEXT_X, y, orange, st7789.BLACK)

        y += 30

        uptime = time.ticks_diff(time.ticks_ms(), self._boot_time) // 1000
        h = uptime // 3600
        m = (uptime % 3600) // 60
        s = uptime % 60
        self.tft.text(font, "Up  {:d}:{:02d}:{:02d}".format(h, m, s), TEXT_X, y, muted, st7789.BLACK)
        y += 22

        free = gc.mem_free()
        self.tft.text(font, "Mem " + str(free // 1024) + "K free", TEXT_X, y, muted, st7789.BLACK)

    def _rssi_bars(self, rssi):
        if rssi > -50:
            return "[****]"
        elif rssi > -60:
            return "[*** ]"
        elif rssi > -70:
            return "[**  ]"
        elif rssi > -80:
            return "[*   ]"
        else:
            return "[    ]"
