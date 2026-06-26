# Clock panel renderer
# Time from RTC, date from time.localtime(). No API calls.

import st7789
from panels import Panel, TEXT_X
import time


class ClockPanel(Panel):
    def render(self):
        self._draw()

    def update(self):
        self._draw()

    def _draw(self):
        from config import TZ_OFFSET

        now = time.time() + (TZ_OFFSET * 3600)
        lt = time.localtime(now)

        self.tft.fill(st7789.BLACK)

        hh = "{:02d}".format(lt[3])
        mm = "{:02d}".format(lt[4])

        self.tft.text(
            st7789.fonts.vga2_16x32,
            "{}:{}".format(hh, mm),
            30, 100,
            st7789.WHITE, st7789.BLACK,
        )

        month = "{:02d}".format(lt[1])
        day = "{:02d}".format(lt[2])

        self.tft.text(
            st7789.fonts.vga1_8x16,
            "{}/{}/{}".format(day, month, lt[0]),
            50, 180,
            st7789.color565(160, 160, 160), st7789.BLACK,
        )
