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
        bg = st7789.color565(15, 23, 42)
        self.tft.fill(bg)

        if self._cached is None:
            return

        data = self._cached
        station = data.get("station_name", "")
        deps = data.get("departures", [])

        header_bg = st7789.color565(30, 41, 59)
        accent = st7789.color565(6, 182, 212)
        secondary = st7789.color565(148, 163, 184)
        white = st7789.color565(248, 250, 252)
        amber = st7789.color565(251, 191, 36)
        red = st7789.color565(248, 113, 113)
        success = st7789.color565(52, 211, 153)

        font_h = vga1_8x16
        font_s = vga1_8x8

        if len(station) > 27:
            station = station[:24] + "..."
        self.tft.fill_rect(0, 0, 240, 28, header_bg)
        self.tft.fill_rect(0, 26, 240, 2, accent)
        self.tft.text(font_h, station, TEXT_X, 6, accent, header_bg)

        if len(deps) == 0:
            self.tft.text(font_h, "No departures", TEXT_X, 60, secondary, bg)
            return

        max_show = 5
        y = 36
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
            status_color = white
            if status == "Cancelled":
                color = red
                status_color = red
            elif status == "Delayed":
                color = amber

            plat_str = ""
            if platform != "-":
                plat_str = "  Pl." + platform

            time_str = scheduled
            is_delayed = expected != scheduled and status != "On time" and status != "Cancelled"

            if len(dest) > 20:
                dest = dest[:17] + "..."
            self.tft.text(font_h, time_str + "  " + dest, TEXT_X, y, color, bg)

            if status == "On time":
                self.tft.text(font_s, "On time" + plat_str, TEXT_X, y + 18, success, bg)
            elif is_delayed:
                self.tft.text(font_s, "Exp. " + expected + plat_str, TEXT_X, y + 18, amber, bg)
            elif status == "Cancelled":
                self.tft.text(font_s, "Cancelled" + plat_str, TEXT_X, y + 18, red, bg)
            else:
                self.tft.text(font_s, status + plat_str, TEXT_X, y + 18, amber, bg)

            if shown < max_show - 1:
                y += 17
                self.tft.hline(TEXT_X, y, 220, st7789.color565(51, 65, 85))
                y += 3

            y += 17
            shown += 1