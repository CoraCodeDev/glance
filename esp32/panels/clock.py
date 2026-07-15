# Clock panel renderer — dark background, centered large time + date + calendar

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x16, vga2_16x32, vga1_8x8
import time
import config


class ClockPanel(Panel):
    NAVY = st7789.color565(15, 15, 22)

    def render(self):
        self._draw()

    def update(self):
        self._draw()

    def _draw(self):
        accent = st7789.color565(108, 92, 231)
        muted = st7789.color565(160, 160, 160)

        self.tft.fill(self.NAVY)

        now = time.time() + (config.TZ_OFFSET * 3600)
        lt = time.localtime(now)

        hh = "{:02d}".format(lt[3])
        mm = "{:02d}".format(lt[4])
        time_str = "{}:{}".format(hh, mm)

        self.tft.text(vga2_16x32, time_str, 80, 65, st7789.WHITE, self.NAVY)

        days = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]
        dow = days[lt[6]]
        month = "{:02d}".format(lt[1])
        day = "{:02d}".format(lt[2])
        date_str = "{} {}/{}".format(dow, day, month)

        self.tft.text(vga1_8x16, date_str, 76, 115, muted, self.NAVY)

        self.tft.fill_rect(30, 170, 180, 2, accent)

        self.tft.text(vga1_8x16, "Calendar", 88, 200, accent, self.NAVY)
        self.tft.text(vga1_8x8, "No events today", 60, 225, muted, self.NAVY)
