# Rail departures panel renderer
# Shows next train departures for a configured UK rail station

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x8, vga1_8x16
import time
import gc


class RailPanel(Panel):
    def __init__(self, tft):
        super().__init__(tft)
        self._cached = None

    def render(self):
        self.skip = False

        try:
            from api import get_rail
            data = get_rail()
            if data and data.get("configured", False):
                self._cached = {
                    "station_name": data.get("station_name", "Unknown"),
                    "departures": data.get("departures", []),
                }
                self._draw()
                return
        except Exception:
            pass

        self.skip = True

    def update(self):
        self._draw()

    def _draw(self):
        self.tft.fill(st7789.BLACK)

        if self._cached is None:
            return

        data = self._cached
        station = data.get("station_name", "")
        deps = data.get("departures", [])

        purple = st7789.color565(108, 92, 231)
        dim = st7789.color565(160, 160, 160)
        muted = st7789.color565(130, 130, 130)
        white = st7789.WHITE

        font_h = vga1_8x16
        font_s = vga1_8x8

        self.tft.fill_rect(0, 0, 240, 28, purple)
        self.tft.text(font_h, station[:28], TEXT_X, 6, white, purple)

        if len(deps) == 0:
            self.tft.text(font_h, "No departures", TEXT_X, 60, dim, st7789.BLACK)
            return

        max_show = 6
        y = 38
        shown = 0

        for dep in deps:
            if shown >= max_show:
                break

            dest = dep.get("destination", "???")
            scheduled = dep.get("scheduled", "--:--")
            expected = dep.get("expected", scheduled)
            platform = dep.get("platform", "-")
            status = dep.get("status", "On time")

            color = white
            if status == "Cancelled":
                color = st7789.color565(225, 112, 85)
            elif status == "Delayed":
                color = st7789.color565(255, 150, 0)

            time_str = scheduled
            if expected != scheduled and status != "On time":
                time_str = expected

            self.tft.text(font_s, time_str, TEXT_X, y, color, st7789.BLACK)

            plat_color = muted
            if platform != "-":
                plat_color = white
            self.tft.text(font_s, "P" + platform, TEXT_X + 42, y, plat_color, st7789.BLACK)

            self.tft.text(font_s, dest[:22], TEXT_X + 80, y, dim, st7789.BLACK)

            if status != "On time":
                y += 12
                self.tft.text(font_s, status, TEXT_X, y, color, st7789.BLACK)
                y += 22
            else:
                y += 24

            shown += 1
