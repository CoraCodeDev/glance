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
        self.tft.fill(st7789.BLACK)

        if not hasattr(self, '_cached') or self._cached is None:
            return

        data = self._cached
        purple = st7789.color565(108, 92, 231)
        dim = st7789.color565(160, 160, 160)
        muted = st7789.color565(130, 130, 130)
        white = st7789.WHITE
        accent = st7789.color565(0, 184, 148)

        name = data.get("name", "")
        email = data.get("email", "")
        plan = data.get("plan", "free")
        balance = data.get("balance_usd", 0)

        self.tft.fill_rect(0, 0, 240, 36, purple)
        self.tft.text(vga1_8x16, "Kilocode", TEXT_X + 4, 10, white, purple)

        self.tft.text(vga1_8x8, "User", TEXT_X + 4, 46, dim, st7789.BLACK)
        self.tft.text(vga1_8x8, (name if name else "Unknown")[:26], TEXT_X + 48, 46, white, st7789.BLACK)
        self.tft.text(vga1_8x8, "Acct", TEXT_X + 4, 60, dim, st7789.BLACK)
        self.tft.text(vga1_8x8, email[:26], TEXT_X + 48, 60, white, st7789.BLACK)

        dollars = int(balance)
        cents = int(round((balance - dollars) * 100))
        bal_str = "$" + str(dollars) + "." + "{:02d}".format(cents)

        if balance <= 0:
            bal_color = muted
        elif balance < 5:
            bal_color = st7789.color565(255, 150, 0)
        else:
            bal_color = accent

        bal_width = len(bal_str) * 20
        bal_x = (240 - bal_width) // 2
        self.tft.text(vga2_16x32, bal_str, bal_x, 100, bal_color, st7789.BLACK)

        if plan:
            plan_label = "Plan: " + (plan[0].upper() + plan[1:] if len(plan) > 1 else plan.upper())
        else:
            plan_label = "Plan: Free"
        self.tft.text(vga1_8x16, plan_label, TEXT_X, 160, muted, st7789.BLACK)

        self.tft.fill_rect(TEXT_X, 190, 220, 2, purple)
        self.tft.text(vga1_8x8, "Account", TEXT_X, 200, dim, st7789.BLACK)
        self.tft.text(vga1_8x8, "app.kilo.ai", TEXT_X + 80, 200, st7789.color565(100, 100, 100), st7789.BLACK)
