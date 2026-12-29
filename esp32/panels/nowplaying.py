# Now Playing panel renderer
# Album art, track info, progress bar, polling every 2-3s

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x8, vga1_8x16
import time
import gc


class NowPlayingPanel(Panel):
    ALBUM_ART_Y = 18
    ART_SIZE = 160
    ART_X = (240 - ART_SIZE) // 2  # centred horizontally
    TRACK_Y = ALBUM_ART_Y + ART_SIZE + 10
    BAR_X = 10
    BAR_W = 220
    BAR_Y = 298
    BAR_HEIGHT = 6
    BG = st7789.color565(15, 23, 42)
    BAR_TRACK = st7789.color565(51, 65, 85)
    BAR_FILL = st7789.color565(6, 182, 212)
    TIME_Y = 0  # set in __init__ from BAR_Y + BAR_HEIGHT
    TIME_COLOUR = st7789.color565(148, 163, 184)

    def __init__(self, tft):
        super().__init__(tft)
        self._last_poll = 0
        self._last_draw = 0
        self._rendered = False
        self.TIME_Y = self.BAR_Y + self.BAR_HEIGHT + 8

    def render(self):
        self.skip = False

        try:
            from api import get_sonos
            s = get_sonos()
            if not s or not s.get("playing"):
                self.skip = True
                return
        except Exception:
            self.skip = True
            return

        self._draw(s)
        self._rendered = True

    def update(self):
        # Only refresh the progress region once the panel has been rendered,
        # and throttle to 1s so the bar/time advances smoothly without
        # redrawing the whole screen. The art/track info are not touched here.
        if not self._rendered:
            return
        now = time.ticks_ms()
        if time.ticks_diff(now, self._last_poll) >= 1000:
            self._last_poll = now
            self._update_progress()

    def _draw(self, s):
        self.tft.fill(self.BG)
        self._last_poll = time.ticks_ms()

        try:
            from api import download_album_art

            title = s.get("title", "---")
            artist = s.get("artist", "---")
            album = s.get("album", "")
            progress = s.get("progress", 0)
            duration = s.get("duration", 1)
            art_url = s.get("album_art_url", "")

            # Fetch art freshly on each draw. It is held in a local only and
            # freed as soon as this function returns, keeping memory low (the
            # device is heap-constrained; persisting the bytes caused OOMs).
            art = None
            if art_url:
                gc.collect()
                art = download_album_art(art_url)

            if art:
                gc.collect()
                try:
                    self.tft.jpg(art, self.ART_X, self.ALBUM_ART_Y, st7789.SLOW)
                except Exception:
                    art = None
                # the art bytes are released when `art` goes out of scope

            if not art:
                self._draw_placeholder_art()

            font = vga1_8x16
            small = vga1_8x8
            secondary = st7789.color565(148, 163, 184)

            if len(title) > 27:
                title = title[:24] + "..."
            self.tft.text(font, title, TEXT_X, self.TRACK_Y,
                          st7789.color565(248, 250, 252), self.BG)

            if len(artist) > 27:
                artist = artist[:24] + "..."
            self.tft.text(small, artist, TEXT_X, self.TRACK_Y + 20,
                          secondary, self.BG)

            if album:
                if len(album) > 27:
                    album = album[:24] + "..."
                self.tft.text(small, album, TEXT_X, self.TRACK_Y + 35,
                              secondary, self.BG)

            self._draw_progress(progress, duration)

        except Exception:
            self.skip = True

    def _update_progress(self):
        # Fast path: refresh only the progress bar + time text, leaving art
        # and track info untouched. Clear the previous bar + time region first.
        try:
            from api import get_sonos
            s = get_sonos()
            if not s:
                return
            if s.get("album_art_changed", False):
                # Art changed while we were showing it — do a full redraw.
                self.render()
                return

            progress = s.get("progress", 0)
            duration = s.get("duration", 1)
            self._clear_progress()
            self._draw_progress(progress, duration)
        except Exception:
            pass

    def _clear_progress(self):
        # The region we draw: the bar plus the time text line below it.
        self.tft.fill_rect(self.BAR_X, self.BAR_Y,
                           self.BAR_W, self.BAR_HEIGHT, self.BG)
        self.tft.fill_rect(self.BAR_X, self.TIME_Y,
                           self.BAR_W, 8, self.BG)

    def _draw_progress(self, progress, duration):
        if duration <= 0:
            return

        bar_x = self.BAR_X
        bar_w = self.BAR_W
        bar_y = self.BAR_Y

        self.tft.fill_rect(bar_x, bar_y, bar_w, self.BAR_HEIGHT,
                           self.BAR_TRACK)

        filled = int(bar_w * progress / duration)
        if filled > bar_w:
            filled = bar_w

        self.tft.fill_rect(bar_x, bar_y, filled, self.BAR_HEIGHT,
                           self.BAR_FILL)

        time_str = "{:d}:{:02d} / {:d}:{:02d}".format(
            progress // 60, progress % 60,
            duration // 60, duration % 60,
        )

        self.tft.text(vga1_8x8, time_str, bar_x, self.TIME_Y,
                      self.TIME_COLOUR, self.BG)

    def _draw_placeholder_art(self):
        x, y = self.ART_X, self.ALBUM_ART_Y
        w, h = self.ART_SIZE, self.ART_SIZE
        dark = st7789.color565(30, 41, 59)

        self.tft.fill_rect(x, y, w, h, dark)
        self.tft.rect(x, y, w, h, st7789.color565(51, 65, 85))
