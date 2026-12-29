# Kilocode balance panel renderer
# Shows profile details and current credit balance

import st7789
from panels import Panel, TEXT_X
from fonts import vga1_8x8, vga1_8x16, vga2_16x32
import gc


class KilocodePanel(Panel):
    def __init__(self, tft):
        super().__init__(tft)
        self._cached = None

    def render(self):
        self.skip = False

        try:
            from api import get_kilocode
            data = get_kilocode()
            if data and data.get("configured", False):
                self._cached = data
                self._draw()
                return
        except Exception:
            pass

        self.skip = True

    def update(self):
        self._draw()

    def _draw(self):
        bg = st7789.color565(15, 23, 42)
        self.tft.fill(bg)

        if not hasattr(self, '_cached') or self._cached is None:
            return

        data = self._cached
        header_bg = st7789.color565(30, 41, 59)
        accent = st7789.color565(6, 182, 212)
        secondary = st7789.color565(148, 163, 184)
        white = st7789.color565(248, 250, 252)
        success = st7789.color565(52, 211, 153)

        name = data.get("name", "")
        email = data.get("email", "")
        plan = data.get("plan", "free")
        balance = data.get("balance_usd", 0)

        self.tft.fill_rect(0, 0, 240, 36, header_bg)
        self.tft.fill_rect(0, 34, 240, 2, accent)
        self.tft.text(vga1_8x16, "Kilocode", TEXT_X + 4, 10, accent, header_bg)

        if not name:
            name = "Unknown"
        if len(name) > 21:
            name = name[:18] + "..."
        if len(email) > 21:
            email = email[:18] + "..."
        self.tft.text(vga1_8x8, "User", TEXT_X + 4, 46, secondary, bg)
        self.tft.text(vga1_8x8, name, TEXT_X + 48, 46, white, bg)
        self.tft.text(vga1_8x8, "Acct", TEXT_X + 4, 60, secondary, bg)
        self.tft.text(vga1_8x8, email, TEXT_X + 48, 60, white, bg)

        dollars = int(balance)
        cents = int(round((balance - dollars) * 100))
        bal_str = "$" + str(dollars) + "." + "{:02d}".format(cents)

        if balance <= 0:
            bal_color = secondary
        elif balance < 5:
            bal_color = st7789.color565(251, 191, 36)
        else:
            bal_color = success

        bal_width = len(bal_str) * 20
        bal_x = (240 - bal_width) // 2
        if bal_x < 0:
            bal_x = 0
        self.tft.text(vga2_16x32, bal_str, bal_x, 100, bal_color, bg)

        if plan:
            plan_label = "Plan: " + (plan[0].upper() + plan[1:] if len(plan) > 1 else plan.upper())
        else:
            plan_label = "Plan: Free"
        self.tft.text(vga1_8x16, plan_label, TEXT_X, 160, secondary, bg)

        self.tft.fill_rect(TEXT_X, 190, 220, 2, accent)
        self.tft.text(vga1_8x8, "Account", TEXT_X, 200, secondary, bg)
        self.tft.text(vga1_8x8, "app.kilo.ai", TEXT_X + 80, 200, secondary, bg)
