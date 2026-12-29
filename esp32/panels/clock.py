# Clock panel renderer — dark background, large time + date + today's events

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x16, vga2_16x32, vga1_8x8
import time
import config


class ClockPanel(Panel):
    BG = st7789.color565(15, 23, 42)

    def __init__(self, tft):
        super().__init__(tft)
        self._calendar_events = None

    def set_calendar_events(self, events):
        self._calendar_events = events

    def render(self):
        self._draw()

    def update(self):
        self._draw()

    def _draw(self):
        accent = st7789.color565(6, 182, 212)
        primary = st7789.color565(248, 250, 252)
        muted = st7789.color565(148, 163, 184)

        self.tft.fill(self.BG)

        now = time.time() + (config.TZ_OFFSET * 3600)
        lt = time.localtime(now)

        hh = "{:02d}".format(lt[3])
        mm = "{:02d}".format(lt[4])
        time_str = "{}:{}".format(hh, mm)

        self.tft.text(vga2_16x32, time_str, 80, 60, primary, self.BG)

        days = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]
        dow = days[lt[6]]
        month = "{:02d}".format(lt[1])
        day = "{:02d}".format(lt[2])
        date_str = "{} {}/{}".format(dow, day, month)

        date_x = (240 - len(date_str) * 8) // 2
        self.tft.text(vga1_8x16, date_str, date_x, 108, muted, self.BG)

        self.tft.fill_rect(30, 155, 180, 2, accent)

        self.tft.text(vga1_8x16, "Today", 92, 170, accent, self.BG)

        today_str = "{:04d}{:02d}{:02d}".format(lt[0], lt[1], lt[2])
        today_events = []
        if self._calendar_events:
            for ev in self._calendar_events:
                start = ev.get("start", "")
                if start and start[:8] == today_str:
                    today_events.append(ev)

        if len(today_events) == 0:
            self.tft.text(vga1_8x8, "No events today", 60, 200, muted, self.BG)
            return

        y = 195
        max_show = 4
        for ev in today_events[:max_show]:
            title = ev.get("title", "???")
            start = ev.get("start", "")
            all_day = ev.get("all_day", False)

            if all_day:
                time_str = ""
                prefix = "  "
            else:
                time_str = self._format_time(start)
                prefix = time_str + "  "

            line = prefix + title
            if len(line) > 27:
                line = line[:24] + "..."

            self.tft.text(vga1_8x8, line, TEXT_X, y, primary, self.BG)
            y += 14

    def _format_time(self, raw):
        try:
            raw = str(raw).strip()
            if 'T' in raw:
                tp = raw.split('T')[1]
                if tp.endswith('Z'):
                    tp = tp[:-1]
                if len(tp) >= 4:
                    return tp[:2] + ":" + tp[2:4]
        except Exception:
            pass
        return ""
