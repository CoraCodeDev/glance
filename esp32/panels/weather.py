# Weather panel renderer — JPG icon with drawn fallback

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x16, vga2_16x32


class WeatherPanel(Panel):
    YELLOW = st7789.color565(255, 200, 0)
    ORANGE = st7789.color565(255, 150, 0)
    GREY = st7789.color565(180, 180, 180)
    DARK_GREY = st7789.color565(130, 130, 130)
    BLUE = st7789.color565(50, 150, 255)
    WHITE = st7789.color565(255, 255, 255)

    GREY_TEXT = st7789.color565(160, 160, 160)

    ICON_X = 160
    ICON_Y = 20

    def __init__(self, tft):
        super().__init__(tft)
        self._cached = None

    def render(self):
        self.tft.fill(st7789.BLACK)

        try:
            from api import get_weather
            w = get_weather()
            if w:
                self._cached = {
                    'temp': round(w.get('temp', 0), 1),
                    'icon': w.get('icon_code', 'cloud'),
                    'cond': w.get('condition', ''),
                    'loc': w.get('location', ''),
                    'high': w.get('high', 0),
                    'low': w.get('low', 0),
                    'forecast': w.get('forecast', []),
                }

            self._draw()
        except Exception:
            if self._cached:
                self._draw()

    def _draw(self):
        if not self._cached:
            self.tft.text(vga1_8x16, "No weather data", TEXT_X, 100, self.GREY_TEXT, st7789.BLACK)
            return

        c = self._cached

        self.tft.text(vga2_16x32, "{:.0f}C".format(c['temp']), TEXT_X, 15, st7789.WHITE, st7789.BLACK)

        self.tft.text(vga1_8x16, c['cond'], TEXT_X, 60, self.GREY_TEXT, st7789.BLACK)

        self.tft.text(vga1_8x16, c['loc'], TEXT_X, 85, st7789.color565(108, 92, 231), st7789.BLACK)

        if c['high'] and c['low']:
            self.tft.text(
                vga1_8x16,
                "H:{:.0f}  L:{:.0f}".format(c['high'], c['low']),
                TEXT_X, 115, st7789.WHITE, st7789.BLACK,
            )

        if not self._try_jpg_icon(c['icon']):
            self._draw_icon(c['icon'])

        self._draw_forecast(c['forecast'])

    def _try_jpg_icon(self, icon_code):
        try:
            filename = "/icons/{}.jpg".format(icon_code)
            with open(filename, "rb") as f:
                data = f.read()
            self.tft.jpg(data, self.ICON_X, self.ICON_Y, st7789.SLOW)
            return True
        except Exception:
            return False

    def _draw_icon(self, icon_code):
        x, y = self.ICON_X, self.ICON_Y
        if icon_code == "sun":
            self.tft.fill_circle(x + 20, y + 20, 18, self.YELLOW)
            self.tft.fill_circle(x + 20, y + 20, 14, self.ORANGE)
            self.tft.fill_circle(x + 20, y + 20, 12, self.YELLOW)
        elif icon_code == "partly-cloudy":
            self.tft.fill_circle(x + 10, y + 10, 10, self.YELLOW)
            self.tft.fill_circle(x + 10, y + 10, 7, self.ORANGE)
            self.tft.fill_circle(x + 8, y + 22, 10, self.GREY)
            self.tft.fill_circle(x + 24, y + 20, 12, self.GREY)
            self.tft.fill_rect(x + 2, y + 20, 40, 16, self.GREY)
        elif icon_code == "rain":
            self._draw_cloud_at(x, y)
            for dx in [8, 20, 32]:
                for dy in [50, 60]:
                    self.tft.vline(x + dx, y + dy, 10, self.BLUE)
        elif icon_code == "drizzle":
            self._draw_cloud_at(x, y)
            for dx in [12, 28]:
                self.tft.vline(x + dx, y + 48, 8, self.BLUE)
                self.tft.vline(x + dx, y + 58, 6, self.BLUE)
        elif icon_code == "snow":
            self._draw_cloud_at(x, y)
            for dy in [50, 62]:
                for dx in [8, 20, 32]:
                    self.tft.hline(x + dx - 2, y + dy, 5, self.WHITE)
        elif icon_code == "thunderstorm":
            self._draw_cloud_at(x, y)
            self.tft.line(x + 20, y + 48, x + 30, y + 58, self.YELLOW)
            self.tft.line(x + 30, y + 58, x + 18, y + 58, self.YELLOW)
            self.tft.line(x + 18, y + 58, x + 26, y + 68, self.YELLOW)
        else:
            self._draw_cloud_at(x, y)

    def _draw_cloud_at(self, x, y):
        self.tft.fill_circle(x + 10, y + 25, 12, self.GREY)
        self.tft.fill_circle(x + 28, y + 22, 15, self.GREY)
        self.tft.fill_circle(x + 40, y + 28, 10, self.DARK_GREY)
        self.tft.fill_rect(x, y + 22, 48, 20, self.GREY)

    def _draw_forecast(self, forecast):
        if not forecast or len(forecast) < 2:
            return

        from fonts import vga1_8x8, vga1_8x16

        y_top = 155
        self.tft.fill_rect(0, 313, 240, 7, st7789.BLACK)
        self.tft.fill_rect(0, 155, 240, 2, st7789.color565(50, 50, 50))

        blocks = [
            {'x': 8,  'day': forecast[1] if len(forecast) > 1 else None},
            {'x': 128, 'day': forecast[2] if len(forecast) > 2 else None},
        ]

        muted = st7789.color565(130, 130, 130)
        grey = st7789.color565(160, 160, 160)

        for b in blocks:
            if b['day'] is None:
                continue
            d = b['day']
            x = b['x']

            label = d.get('label', '')
            high = d.get('high', 0)
            low = d.get('low', 0)
            icon = d.get('icon', 'cloud')

            self.tft.text(vga1_8x16, label, x + 30, y_top + 20, muted, st7789.BLACK)

            hl = "{:.0f} / {:.0f}".format(high, low)
            self.tft.text(vga1_8x8, hl, x + 22, y_top + 45, grey, st7789.BLACK)

            self._draw_forecast_icon(x + 28, y_top + 60, icon)

    def _draw_forecast_icon(self, x, y, icon_code):
        if icon_code == "sun":
            self.tft.fill_circle(x + 16, y + 16, 14, st7789.color565(255, 200, 0))
            self.tft.fill_circle(x + 16, y + 16, 10, st7789.color565(255, 160, 0))
        elif icon_code == "cloud" or icon_code == "partly-cloudy":
            self.tft.fill_circle(x + 8, y + 20, 10, self.GREY)
            self.tft.fill_circle(x + 22, y + 18, 12, self.GREY)
            self.tft.fill_rect(x, y + 18, 34, 16, self.GREY)
        elif icon_code == "rain" or icon_code == "drizzle":
            self.tft.fill_circle(x + 8, y + 14, 8, self.GREY)
            self.tft.fill_circle(x + 20, y + 12, 10, self.GREY)
            self.tft.fill_rect(x, y + 12, 28, 12, self.GREY)
            for dx in [6, 14, 22]:
                for dy in [28, 34]:
                    self.tft.vline(x + dx, y + dy, 8, self.BLUE)
        elif icon_code == "snow":
            self.tft.fill_circle(x + 8, y + 14, 8, self.GREY)
            self.tft.fill_circle(x + 20, y + 12, 10, self.GREY)
            self.tft.fill_rect(x, y + 12, 28, 12, self.GREY)
            for dy in [28, 36]:
                for dx in [6, 14, 22]:
                    self.tft.hline(x + dx - 2, y + dy, 4, self.WHITE)
        elif icon_code == "thunderstorm":
            self.tft.fill_circle(x + 8, y + 14, 8, self.GREY)
            self.tft.fill_circle(x + 20, y + 12, 10, self.GREY)
            self.tft.fill_rect(x, y + 12, 28, 12, self.GREY)
            self.tft.line(x + 16, y + 26, x + 22, y + 34, self.YELLOW)
            self.tft.line(x + 22, y + 34, x + 12, y + 34, self.YELLOW)
            self.tft.line(x + 12, y + 34, x + 18, y + 42, self.YELLOW)
