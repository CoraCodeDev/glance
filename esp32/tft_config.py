"""ESP32 DevKitC V4 with KMR-2.0-TFT ST7789 240x320 display"""

from machine import Pin, SPI
import st7789

TFA = 0
BFA = 0

def config(rotation=0, buffer_size=0, options=0):
    return st7789.ST7789(
        SPI(1, baudrate=20000000, polarity=1, phase=1, sck=Pin(18), mosi=Pin(23)),
        240,
        320,
        reset=Pin(4, Pin.OUT),
        cs=Pin(5, Pin.OUT),
        dc=Pin(2, Pin.OUT),
        rotation=2,
        color_order=st7789.RGB,
        inversion=True,
        options=options,
        buffer_size=buffer_size)
