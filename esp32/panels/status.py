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
        bg = st7789.color565(15, 23, 42)
        self.tft.fill(bg)

        accent = st7789.color565(6, 182, 212)
        secondary = st7789.color565(148, 163, 184)
        green = st7789.color565(52, 211, 153)
        orange = st7789.color565(251, 191, 36)
        red = st7789.color565(248, 113, 113)
        white = st7789.color565(248, 250, 252)

        self.tft.text(vga2_16x32, "GLANCE", 30, 30, accent, bg)
        self.tft.text(vga1_8x16, "by CoraCode", 90, 70, secondary, bg)
        ver = "v" + self.version
        if len(ver) > 11:
            ver = ver[:8] + "..."
        self.tft.text(vga1_8x8, ver, 140, 90, secondary, bg)

        y = 120
        font = vga1_8x16

        try:
            ssid = config.SSID
        except Exception:
            ssid = "Unknown"
        if len(ssid) > 27:
            ssid = ssid[:24] + "..."

        connected = self.wlan.isconnected() if self.wlan else False
        if connected:
            ip = self.wlan.ifconfig()[0]
            rssi = self.wlan.status("rssi")
            bars = self._rssi_bars(rssi)

            self.tft.text(font, ssid, TEXT_X, y, white, bg)
            y += 22
            self.tft.text(font, "WiFi " + bars, TEXT_X, y, green, bg)
            y += 22
            self.tft.text(font, "IP  " + ip, TEXT_X, y, secondary, bg)
            y += 22
            self.tft.text(font, "Sig " + str(rssi) + "dBm", TEXT_X, y, secondary, bg)
        else:
            self.tft.text(font, ssid, TEXT_X, y, white, bg)
            y += 22
            self.tft.text(font, "WiFi disconnected", TEXT_X, y, red, bg)
            y += 22
            self.tft.text(font, "Retrying 15s...", TEXT_X, y, orange, bg)

        y += 30

        uptime = time.ticks_diff(time.ticks_ms(), self._boot_time) // 1000
        h = uptime // 3600
        m = (uptime % 3600) // 60
        s = uptime % 60
        self.tft.text(font, "Up  {:d}:{:02d}:{:02d}".format(h, m, s), TEXT_X, y, secondary, bg)
        y += 22

        free = gc.mem_free()
        self.tft.text(font, "Mem " + str(free // 1024) + "K free", TEXT_X, y, secondary, bg)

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
