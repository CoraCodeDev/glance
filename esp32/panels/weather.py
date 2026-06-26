# Weather panel renderer — geometric weather icons
# Draws sun, cloud, rain, snow, partly-cloudy, thunderstorm using st7789 primitives

import st7789
from panels import Panel, TEXT_X


class WeatherPanel(Panel):
    AC_YELLOW = st7789.color565(255, 200, 0)
    AC_GREY = st7789.color565(180, 180, 180)
    AC_DARK = st7789.color565(100, 100, 100)
    AC_BLUE = st7789.color565(50, 150, 255)
    AC_WHITE = st7789.WHITE

    ICON_CENTER_X = 200
    ICON_CENTER_Y = 80

    def render(self):
        self.tft.fill(st7789.BLACK)

        try:
            from api import get_weather
            w = get_weather()
            if w:
                temp = str(round(w.get("temp", 0), 1))
                icon = w.get("icon_code", "cloud")
                cond = w.get("condition", "")
                loc = w.get("location", "")
                high = w.get("high", 0)
                low = w.get("low", 0)

                self.tft.text(
                    st7789.fonts.vga2_16x32, temp + "\xb0C",
                    TEXT_X, 40, st7789.WHITE, st7789.BLACK,
                )

                if high and low:
                    self.tft.text(
                        st7789.fonts.vga1_8x16,
                        "H:{:.0f}\xb0  L:{:.0f}\xb0".format(high, low),
                        TEXT_X, 80, self.AC_GREY, st7789.BLACK,
                    )

                self.tft.text(
                    st7789.fonts.vga1_8x16, cond,
                    TEXT_X, 110, st7789.WHITE, st7789.BLACK,
                )

                if loc:
                    self.tft.text(
                        st7789.fonts.vga1_8x16, loc,
                        TEXT_X, 150, st7789.color565(140, 140, 140), st7789.BLACK,
                    )

                self._draw_icon(icon)
            else:
                self.tft.text(
                    st7789.fonts.vga1_8x16, "No weather data",
                    TEXT_X, 100, self.AC_GREY, st7789.BLACK,
                )

        except Exception:
            self.tft.text(
                st7789.fonts.vga1_8x16, "Weather unavailable",
                TEXT_X, 100, st7789.color565(225, 112, 85), st7789.BLACK,
            )

    def _draw_icon(self, icon_code):
        if icon_code == "sun":
            self._draw_sun()
        elif icon_code == "cloud":
            self._draw_cloud()
        elif icon_code == "rain":
            self._draw_rain()
        elif icon_code == "snow":
            self._draw_snow()
        elif icon_code == "partly-cloudy":
            self._draw_partly_cloudy()
        elif icon_code == "thunderstorm":
            self._draw_thunderstorm()
        else:
            self._draw_cloud()

    def _draw_sun(self):
        cx, cy = self.ICON_CENTER_X, self.ICON_CENTER_Y
        yel, blk = self.AC_YELLOW, st7789.BLACK

        self.tft.fill_circle(cx, cy, 18, yel)
        self.tft.fill_circle(cx, cy, 14, blk)
        self.tft.fill_circle(cx, cy, 12, yel)

        for angle in range(0, 360, 45):
            ex = cx + int(28 * (self._icos(angle)) // 1000)
            ey = cy + int(28 * (self._isin(angle)) // 1000)
            sx = cx + int(18 * (self._icos(angle)) // 1000)
            sy = cy + int(18 * (self._isin(angle)) // 1000)
            self.tft.line(sx, sy, ex, ey, yel)

    def _draw_cloud(self):
        cx, cy = self.ICON_CENTER_X, self.ICON_CENTER_Y
        grey = self.AC_GREY

        self.tft.fill_circle(cx - 12, cy + 5, 10, grey)
        self.tft.fill_circle(cx + 8, cy + 5, 12, grey)
        self.tft.fill_circle(cx - 2, cy - 5, 10, grey)
        self.tft.fill_circle(cx + 10, cy - 2, 8, grey)
        self.tft.fill_rect(cx - 12, cy, 24, 16, grey)

    def _draw_rain(self):
        cx, cy = self.ICON_CENTER_X, self.ICON_CENTER_Y
        grey = self.AC_GREY
        blue = self.AC_BLUE

        self.tft.fill_circle(cx - 8, cy - 15, 8, grey)
        self.tft.fill_circle(cx + 4, cy - 15, 9, grey)
        self.tft.fill_circle(cx - 2, cy - 22, 7, grey)
        self.tft.fill_rect(cx - 10, cy - 15, 18, 10, grey)

        for dx in [-8, 0, 8]:
            self.tft.vline(cx + dx, cy + 8, 14, blue)
            self.tft.vline(cx + dx + 2, cy + 10, 10, blue)

    def _draw_snow(self):
        cx, cy = self.ICON_CENTER_X, self.ICON_CENTER_Y
        grey = self.AC_GREY
        white = self.AC_WHITE

        self.tft.fill_circle(cx - 8, cy - 15, 8, grey)
        self.tft.fill_circle(cx + 4, cy - 15, 9, grey)
        self.tft.fill_circle(cx - 2, cy - 22, 7, grey)
        self.tft.fill_rect(cx - 10, cy - 15, 18, 10, grey)

        for dx in [-10, 0, 10]:
            for dy in [8, 20]:
                self._draw_snowflake(cx + dx, cy + dy, white)

    def _draw_snowflake(self, x, y, color):
        self.tft.hline(x - 3, y, 6, color)
        self.tft.vline(x, y - 3, 6, color)
        self.tft.pixel(x - 2, y - 2, color)
        self.tft.pixel(x + 2, y - 2, color)
        self.tft.pixel(x - 2, y + 2, color)
        self.tft.pixel(x + 2, y + 2, color)

    def _draw_partly_cloudy(self):
        cx, cy = self.ICON_CENTER_X, self.ICON_CENTER_Y
        yel = self.AC_YELLOW
        grey = self.AC_GREY
        blk = st7789.BLACK

        self.tft.fill_circle(cx - 10, cy - 18, 8, yel)
        self.tft.fill_circle(cx - 10, cy - 18, 5, blk)
        self.tft.fill_circle(cx - 10, cy - 18, 4, yel)

        self.tft.fill_circle(cx - 8, cy - 2, 8, grey)
        self.tft.fill_circle(cx + 4, cy - 2, 9, grey)
        self.tft.fill_circle(cx + 12, cy - 5, 6, grey)
        self.tft.fill_rect(cx - 10, cy - 2, 18, 10, grey)

    def _draw_thunderstorm(self):
        cx, cy = self.ICON_CENTER_X, self.ICON_CENTER_Y
        grey = self.AC_GREY
        yel = self.AC_YELLOW

        self.tft.fill_circle(cx - 10, cy - 20, 8, grey)
        self.tft.fill_circle(cx + 4, cy - 20, 10, grey)
        self.tft.fill_circle(cx + 14, cy - 16, 6, grey)
        self.tft.fill_rect(cx - 12, cy - 20, 20, 12, grey)

        self.tft.line(cx, cy - 2, cx + 16, cy + 10, yel)
        self.tft.line(cx + 16, cy + 10, cx + 4, cy + 10, yel)
        self.tft.line(cx + 4, cy + 10, cx - 6, cy + 22, yel)
        self.tft.line(cx - 6, cy + 22, cx - 16, cy + 22, yel)

    def _icos(self, degrees):
        import math
        return int(math.cos(math.radians(degrees)) * 1000)

    def _isin(self, degrees):
        import math
        return int(math.sin(math.radians(degrees)) * 1000)
