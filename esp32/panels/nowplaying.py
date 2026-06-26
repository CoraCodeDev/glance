# Now Playing panel renderer — stub for GLA-27
# Full album art + progress bar + polling in GLA-30

import st7789
from panels import Panel, TEXT_X
import time


class NowPlayingPanel(Panel):
    def __init__(self, tft):
        super().__init__(tft)
        self._last_poll = 0

    def render(self):
        self.tft.fill(st7789.BLACK)

        font = st7789.fonts.vga1_8x16
        try:
            from api import get_sonos
            s = get_sonos()
            if s and s.get("playing"):
                title = s.get("title", "---")
                artist = s.get("artist", "---")
                album = s.get("album", "")

                self.tft.text(font, "Now Playing", TEXT_X, 20, st7789.WHITE, st7789.BLACK)

                self.tft.text(st7789.fonts.vga1_8x16, title[:22], TEXT_X, 80, st7789.WHITE, st7789.BLACK)

                self.tft.text(st7789.fonts.vga1_8x16, artist[:22], TEXT_X, 100, st7789.color565(160, 160, 160), st7789.BLACK)

                if album:
                    self.tft.text(st7789.fonts.vga1_8x16, album[:22], TEXT_X, 120, st7789.color565(140, 140, 140), st7789.BLACK)

                progress = s.get("progress", 0)
                duration = s.get("duration", 1)
                if duration > 0:
                    bar_width = int(200 * progress / duration)
                    self.tft.fill_rect(10, 180, 200, 8, st7789.color565(80, 80, 80))
                    self.tft.fill_rect(10, 180, bar_width, 8, st7789.color565(108, 92, 231))

                self._last_poll = time.ticks_ms()

            else:
                self.tft.text(font, "Nothing playing", TEXT_X, 100, st7789.color565(160, 160, 160), st7789.BLACK)

        except Exception:
            self.tft.text(font, "Sonos unavailable", TEXT_X, 100, st7789.color565(160, 160, 160), st7789.BLACK)
