# Calendar panel renderer
# Shows upcoming events from Google Calendar ICS feed
# Groups events by date with day headers

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x8, vga1_8x16
import time
import gc


class CalendarPanel(Panel):
    def __init__(self, tft):
        super().__init__(tft)
        self._cached = None

    def render(self):
        self.skip = False
        try:
            from api import get_calendar
            data = get_calendar()
            if data and data.get("configured", False):
                self._cached = {
                    "name": data.get("name", "Calendar"),
                    "events": data.get("events", []),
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
        name = data.get("name", "Calendar")
        events = data.get("events", [])

        purple = st7789.color565(108, 92, 231)
        dim = st7789.color565(160, 160, 160)
        muted = st7789.color565(130, 130, 130)
        white = st7789.WHITE
        accent = st7789.color565(0, 184, 148)

        font_h = vga1_8x16
        font_s = vga1_8x8

        self.tft.fill_rect(0, 0, 240, 28, purple)
        self.tft.text(font_h, name[:28], TEXT_X, 6, white, purple)

        if len(events) == 0:
            self.tft.text(font_h, "No upcoming events", TEXT_X, 60, dim, st7789.BLACK)
            return

        grouped = self._group_by_date(events)
        y = 38
        max_show = 7
        shown = 0

        for date_label, day_events in grouped:
            if shown >= max_show:
                break

            self.tft.text(font_s, date_label, TEXT_X, y, accent, st7789.BLACK)
            y += 12

            for ev in day_events:
                if shown >= max_show:
                    break

                title = ev.get("title", "???")
                start = ev.get("start", "")
                all_day = ev.get("all_day", False)
                location = ev.get("location", "")

                if all_day:
                    time_str = ""
                else:
                    time_str = self._format_time(start)

                if time_str:
                    title_disp = title[:17] + "..." if len(title) > 18 else title
                    self.tft.text(font_s, time_str, TEXT_X + 4, y, accent, st7789.BLACK)
                    self.tft.text(font_s, title_disp, TEXT_X + 52, y, white, st7789.BLACK)
                else:
                    title_disp = title[:23] + "..." if len(title) > 24 else title
                    self.tft.text(font_s, title_disp, TEXT_X + 4, y, white, st7789.BLACK)

                y += 12

                if location:
                    self.tft.text(font_s, location[:28], TEXT_X + 8, y, muted, st7789.BLACK)
                    y += 12

                shown += 1

            y += 4
            if shown < max_show:
                self.tft.hline(TEXT_X, y, 220, st7789.color565(40, 40, 40))
                y += 8

    def _group_by_date(self, events):
        days = []
        seen = set()
        for ev in events:
            start = ev.get("start", "")
            if len(start) < 8:
                continue
            day_key = start[:8]
            if day_key in seen:
                continue
            seen.add(day_key)
            day_events = []
            for ev2 in events:
                if ev2.get("start", "")[:8] == day_key:
                    day_events.append(ev2)
            days.append(day_events)
        return [(self._date_label(d[0].get("start", "")), d) for d in days if d]

    def _date_label(self, raw):
        try:
            raw = str(raw).strip()
            if len(raw) < 8:
                return raw
            yr = int(raw[0:4])
            mo = int(raw[4:6])
            dy = int(raw[6:8])
            months = ["", "Jan","Feb","Mar","Apr","May","Jun",
                      "Jul","Aug","Sep","Oct","Nov","Dec"]
            mname = months[mo] if 1 <= mo <= 12 else "?"
            return "{0} {1} {2:02d}".format(dy, mname, yr % 100)
        except Exception:
            return raw[:10]

    def _format_time(self, raw):
        try:
            raw = str(raw).strip()
            if 'T' in raw:
                time_part = raw.split('T')[1]
                if time_part.endswith('Z'):
                    time_part = time_part[:-1]
                if len(time_part) >= 4:
                    return time_part[:2] + ":" + time_part[2:4]
        except Exception:
            pass
        return ""
