# Weather panel renderer — stub for GLA-27
# Full geometric icon rendering in GLA-28

import st7789
from panels import Panel, TEXT_X


class WeatherPanel(Panel):
    def render(self):
        self.tft.fill(st7789.BLACK)

        font = st7789.fonts.vga1_8x16
        self.tft.text(font, "Weather", TEXT_X, 20, st7789.WHITE, st7789.BLACK)

        try:
            from api import get_weather
            w = get_weather()
            if w:
                temp = str(w.get("temp", "--"))
                cond = w.get("condition", "---")
                loc = w.get("location", "")

                self.tft.text(st7789.fonts.vga2_16x32, temp, TEXT_X, 80, st7789.WHITE, st7789.BLACK)

                self.tft.text(st7789.fonts.vga1_8x16, cond, TEXT_X, 120, st7789.WHITE, st7789.BLACK)

                if loc:
                    self.tft.text(st7789.fonts.vga1_8x16, loc, TEXT_X, 170, st7789.color565(160, 160, 160), st7789.BLACK)
            else:
                self.tft.text(font, "No data", TEXT_X, 120, st7789.color565(160, 160, 160), st7789.BLACK)

        except Exception:
            self.tft.text(font, "Error", TEXT_X, 120, st7789.color565(225, 112, 85), st7789.BLACK)
