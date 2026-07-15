# API client for Glance backend
# Wraps urequests with X-API-Key header and JSON parsing

import urequests
import ujson
import gc
import socket

import config

try:
    socket.setdefaulttimeout(5)
except Exception:
    pass


def _request(method, path):
    url = config.API_HOST + path
    headers = {"X-API-Key": config.API_KEY, "Accept": "application/json"}

    try:
        resp = urequests.request(method, url, headers=headers)
        body = resp.text
        resp.close()
        gc.collect()

        if not body:
            return None

        return ujson.loads(body)

    except Exception as e:
        print("API error:", path, e)
        gc.collect()
        return None


def get_panels():
    result = _request("GET", "/api/panels")
    if isinstance(result, list):
        return result
    print("get_panels: unexpected response:", result)
    return None


def get_weather():
    return _request("GET", "/api/panel/weather")


def get_photo():
    url = config.API_HOST + "/api/panel/photo"
    headers = {"X-API-Key": config.API_KEY}

    try:
        resp = urequests.get(url, headers=headers)
        if resp.status_code == 204:
            resp.close()
            return None
        data = resp.content
        resp.close()
        gc.collect()
        return data
    except Exception as e:
        print("Photo API error:", e)
        gc.collect()
        return None


def get_sonos():
    return _request("GET", "/api/panel/sonos")


def get_rail():
    return _request("GET", "/api/panel/rail")


def download_album_art(art_url):
    url = config.API_HOST + art_url
    headers = {"X-API-Key": config.API_KEY}

    try:
        resp = urequests.get(url, headers=headers)
        if resp.status_code != 200:
            resp.close()
            return None
        data = resp.content
        resp.close()
        gc.collect()
        return data
    except Exception as e:
        print("Album art error:", e)
        gc.collect()
        return None
