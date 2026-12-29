# Photo panel renderer — downloads JPG from API, caches last photo for offline fallback

import st7789
from panels import Panel
from fonts import vga1_8x8, vga1_8x16
import gc


class PhotoPanel(Panel):
    def __init__(self, tft):
        super().__init__(tft)

    def render(self):
        try:
            from api import get_photo
            gc.collect()
            jpg_data = get_photo()
            if jpg_data:
                try:
                    self.tft.jpg(jpg_data, 0, 0, st7789.SLOW)
                except Exception:
                    gc.collect()
                    self._show_empty(jpg_data is not None)
                # Free the raw JPEG bytes now the screen is drawn — holding them
                # (plus the next prefetch) on a heap-constrained ESP32 caused OOMs.
                del jpg_data
                gc.collect()
            else:
                self._show_empty(False)
        except Exception:
            gc.collect()
            self._show_empty(False)

    def _show_empty(self, _=False):
        bg = st7789.color565(15, 23, 42)
        self.tft.fill(bg)
        primary = st7789.color565(248, 250, 252)
        secondary = st7789.color565(148, 163, 184)

        self.tft.text(vga1_8x16, "No photos", 10, 120, primary, bg)
        self.tft.text(vga1_8x8, "Upload in admin web UI", 10, 145, secondary, bg)
