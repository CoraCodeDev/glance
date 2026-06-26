# Photo panel renderer
# Downloads JPG from API, displays full-screen using SLOW decode

import st7789
from panels import Panel
import gc


class PhotoPanel(Panel):
    def render(self):
        self.tft.fill(st7789.BLACK)

        try:
            from api import get_photo
            gc.collect()
            data = get_photo()
            if data:
                self.tft.jpg(data, 0, 0, st7789.SLOW)
            else:
                self._show_empty()
        except Exception:
            self._show_empty()
            gc.collect()

    def _show_empty(self):
        font = st7789.fonts.vga1_8x16
        small = st7789.fonts.vga1_8x8
        muted = st7789.color565(160, 160, 160)

        self.tft.text(font, "No photos", 10, 120, muted, st7789.BLACK)
        self.tft.text(small, "Upload in admin web UI", 10, 145, st7789.color565(140, 140, 140), st7789.BLACK)
