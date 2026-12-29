"""Waveshare ESP32-C3-Zero with KMR-2.0-TFT ST7789 240x320 display

Upload this file to the device as tft_config.py (main.py imports tft_config).
Pin mapping (see docs/esp32-c3-migration.md):
SCK=4, MOSI=6, RST=3, CS=7, DC=0
"""

from machine import Pin, SPI
import st7789

TFA = 0
BFA = 0

def config(rotation=0, buffer_size=0, options=0):
    return st7789.ST7789(
        SPI(1, baudrate=20000000, polarity=1, phase=1, sck=Pin(4), mosi=Pin(6)),
        240,
        320,
        reset=Pin(3, Pin.OUT),
        cs=Pin(7, Pin.OUT),
        dc=Pin(0, Pin.OUT),
        rotation=2,
        color_order=st7789.RGB,
        inversion=True,
        options=options,
        buffer_size=buffer_size)
