"""Bitmap font modules used by Glance panels.

Source: fonts/bitmap/ in russhughes/st7789_mpy (MIT licence, Copyright
(c) 2020, 2021, 2022 Russ Hughes) - https://github.com/russhughes/st7789_mpy

The GENERIC-7789 firmware freezes these modules, but GENERIC_C3 does not,
so on ESP32-C3 boards this package must be uploaded to the device
(/fonts/) alongside main.py. Only the four modules Glance imports are
vendored here.
"""
