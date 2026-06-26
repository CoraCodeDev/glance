TEXT_X = const(12)

class Panel:
    def __init__(self, tft):
        self.tft = tft
        self.skip = False

    def type_name(self):
        return self.__class__.__name__.replace("Panel", "").lower()

    def render(self):
        raise NotImplementedError

    def update(self):
        pass
