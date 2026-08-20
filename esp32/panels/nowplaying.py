# Now Playing panel renderer
# Album art, track info, progress bar, polling every 2-3s

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x8, vga1_8x16
import time
import gc


class NowPlayingPanel(Panel):
    ALBUM_ART_Y = 30
    TRACK_Y = ALBUM_ART_Y + 130
    BAR_Y = 280
    BAR_HEIGHT = 6

    def __init__(self, tft):
        super().__init__(tft)
        self._last_poll = 0
        self._last_art_uri = None
        self._art_data = None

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

        self._draw()

    def update(self):
        if time.ticks_diff(time.ticks_ms(), self._last_poll) >= 2000:
            self._draw()

    def _draw(self):
        self.tft.fill(st7789.BLACK)
        self._last_poll = time.ticks_ms()

        try:
            from api import get_sonos, download_album_art
            s = get_sonos()

            title = s.get("title", "---")
            artist = s.get("artist", "---")
            album = s.get("album", "")
            progress = s.get("progress", 0)
            duration = s.get("duration", 1)
            art_changed = s.get("album_art_changed", False)
            art_url = s.get("album_art_url", "")

            if art_url and art_changed:
                # Free the previous art buffer before downloading the new one
                # to keep peak memory low.
                if self._art_data:
                    self._art_data = None
                    gc.collect()
                art = download_album_art(art_url)
                if art:
                    self._art_data = art
                    gc.collect()

            if self._art_data:
                try:
                    self.tft.jpg(self._art_data, 10, self.ALBUM_ART_Y, st7789.SLOW)
                except Exception:
                    self._art_data = None

            if not self._art_data:
                self._draw_placeholder_art()

            font = vga1_8x16
            small = vga1_8x8

            self.tft.text(font, title[:24], TEXT_X, self.TRACK_Y,
                          st7789.WHITE, st7789.BLACK)

            self.tft.text(small, artist[:30], TEXT_X, self.TRACK_Y + 20,
                          st7789.color565(160, 160, 160), st7789.BLACK)

            if album:
                self.tft.text(small, album[:30], TEXT_X, self.TRACK_Y + 35,
                              st7789.color565(130, 130, 130), st7789.BLACK)

            self._draw_progress(progress, duration)

        except Exception:
            self.skip = True

    def _draw_placeholder_art(self):
        x, y = 10, self.ALBUM_ART_Y
        w, h = 120, 120
        dark = st7789.color565(40, 40, 40)

        self.tft.fill_rect(x, y, w, h, dark)
        self.tft.rect(x, y, w, h, st7789.color565(80, 80, 80))

    def _draw_progress(self, progress, duration):
        if duration <= 0:
            return

        bar_x = 10
        bar_w = 220
        bar_y = self.BAR_Y

        self.tft.fill_rect(bar_x, bar_y, bar_w, self.BAR_HEIGHT,
                           st7789.color565(60, 60, 60))

        filled = int(bar_w * progress / duration)
        if filled > bar_w:
            filled = bar_w

        self.tft.fill_rect(bar_x, bar_y, filled, self.BAR_HEIGHT,
                           st7789.color565(108, 92, 231))

        font = vga1_8x8
        time_str = "{:d}:{:02d} / {:d}:{:02d}".format(
            progress // 60, progress % 60,
            duration // 60, duration % 60,
        )

        self.tft.text(font, time_str, bar_x, bar_y + 10,
                      st7789.color565(180, 180, 180), st7789.BLACK)
