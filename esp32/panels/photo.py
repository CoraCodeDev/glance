# Photo panel renderer — stub for GLA-27
# Full JPG display with SLOW decode in GLA-29

import st7789
from panels import Panel


class PhotoPanel(Panel):
    def render(self):
        self.tft.fill(st7789.BLACK)

        font = st7789.fonts.vga1_8x16
        try:
            from api import get_photo
            data = get_photo()
            if data:
                self.tft.jpg(data, 0, 0, st7789.SLOW)
            else:
                self.tft.text(font, "No photos", 10, 100, st7789.color565(160, 160, 160), st7789.BLACK)
                self.tft.text(st7789.fonts.vga1_8x8, "Upload in admin UI", 10, 120, st7789.color565(140, 140, 140), st7789.BLACK)
        except Exception:
            pass
