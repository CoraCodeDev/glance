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
        bg = st7789.color565(15, 23, 42)
        self.tft.fill(bg)
        if self._cached is None:
            return

        data = self._cached
        name = data.get("name", "Calendar")
        events = data.get("events", [])

        header_bg = st7789.color565(30, 41, 59)
        accent = st7789.color565(6, 182, 212)
        secondary = st7789.color565(148, 163, 184)
        white = st7789.color565(248, 250, 252)

        font_h = vga1_8x16
        font_s = vga1_8x8

        if len(name) > 27:
            name = name[:24] + "..."
        self.tft.fill_rect(0, 0, 240, 28, header_bg)
        self.tft.fill_rect(0, 26, 240, 2, accent)
        self.tft.text(font_h, name, TEXT_X, 6, accent, header_bg)

        if len(events) == 0:
            self.tft.text(font_h, "No upcoming events", TEXT_X, 60, secondary, bg)
            return

        grouped = self._group_by_date(events)
        y = 38
        max_show = 7
        shown = 0

        for date_label, day_events in grouped:
            if shown >= max_show:
                break

            self.tft.text(font_s, date_label, TEXT_X, y, white, bg)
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
                    title_disp = title[:18] + "..." if len(title) > 21 else title
                    self.tft.text(font_s, time_str, TEXT_X + 4, y, secondary, bg)
                    self.tft.text(font_s, title_disp, TEXT_X + 52, y, white, bg)
                else:
                    title_disp = title[:24] + "..." if len(title) > 27 else title
                    self.tft.text(font_s, title_disp, TEXT_X + 4, y, white, bg)

                y += 12

                if location:
                    if len(location) > 26:
                        location = location[:23] + "..."
                    self.tft.text(font_s, location, TEXT_X + 8, y, secondary, bg)
                    y += 12

                shown += 1

            y += 4
            if shown < max_show:
                self.tft.hline(TEXT_X, y, 220, st7789.color565(51, 65, 85))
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
