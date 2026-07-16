# Photo panel renderer — downloads JPG from API, caches last photo for offline fallback

import st7789
from panels import Panel
from fonts import vga1_8x8, vga1_8x16
import gc


class PhotoPanel(Panel):
    def __init__(self, tft):
        super().__init__(tft)
        self._cached = None

    def render(self):
        try:
            from api import get_photo
            gc.collect()
            data = get_photo()
            if data:
                self._cached = data
            if data or self._cached:
                gc.collect()
                try:
                    self.tft.jpg(data if data else self._cached, 0, 0, st7789.SLOW)
                except Exception:
                    gc.collect()
                    if data and self._cached:
                        self._cached = data
                    self._show_empty()
            else:
                self._show_empty()
        except Exception:
            gc.collect()
            if self._cached:
                try:
                    self.tft.jpg(self._cached, 0, 0, st7789.SLOW)
                except Exception:
                    gc.collect()
                    self._show_empty()
            else:
                self._show_empty()

    def _show_empty(self):
        self.tft.fill(st7789.BLACK)
        muted = st7789.color565(160, 160, 160)

        self.tft.text(vga1_8x16, "No photos", 10, 120, muted, st7789.BLACK)
        self.tft.text(vga1_8x8, "Upload in admin web UI", 10, 145, st7789.color565(140, 140, 140), st7789.BLACK)
