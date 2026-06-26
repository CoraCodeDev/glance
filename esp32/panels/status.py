# Status panel renderer
# WiFi SSID, IP, RSSI, uptime, free memory. No API calls.

import st7789
from panels import Panel, TEXT_X
import time
import gc
import network


class StatusPanel(Panel):
    def __init__(self, tft, wlan):
        super().__init__(tft)
        self.wlan = wlan
        self._boot_time = time.ticks_ms()

    def render(self):
        self._draw()

    def update(self):
        self._draw()

    def _draw(self):
        self.tft.fill(st7789.BLACK)

        font = st7789.fonts.vga1_8x16
        small = st7789.fonts.vga1_8x8
        accent = st7789.color565(108, 92, 231)
        muted = st7789.color565(160, 160, 160)
        y = 20

        try:
            ssid = config.SSID
        except Exception:
            ssid = "Unknown"

        self.tft.text(font, ssid, TEXT_X, y, st7789.WHITE, st7789.BLACK)
        y += 25

        ip = self.wlan.ifconfig()[0] if self.wlan else "---"
        self.tft.text(font, "IP  " + ip, TEXT_X, y, muted, st7789.BLACK)
        y += 25

        rssi = self.wlan.status("rssi") if self.wlan else 0
        bars = self._rssi_bars(rssi)
        self.tft.text(font, "Sig " + bars + " " + str(rssi) + "dBm", TEXT_X, y, muted, st7789.BLACK)
        y += 25

        uptime = time.ticks_diff(time.ticks_ms(), self._boot_time) // 1000
        h = uptime // 3600
        m = (uptime % 3600) // 60
        s = uptime % 60
        self.tft.text(font, "Up  {:d}:{:02d}:{:02d}".format(h, m, s), TEXT_X, y, muted, st7789.BLACK)
        y += 25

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
