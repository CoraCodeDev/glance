# API client for Glance backend
# Wraps urequests with X-API-Key header and JSON parsing

import urequests
import ujson
import gc
import socket

import config

try:
    socket.setdefaulttimeout(3)
except Exception:
    pass

_prefetch_cache = {}

# Keep only the single most recent prefetch. The carousel prefetches one panel
# ahead, and any leftover entry (e.g. a panel that got skipped) would otherwise
# keep holding data (sometimes a full photo JPG or sonos JSON) in the heap.
def _prefetch_put(panel_type, data):
    if data is None:
        return
    # Drop whatever was cached before to free its bytes.
    if _prefetch_cache:
        _prefetch_cache.clear()
        gc.collect()
    _prefetch_cache[panel_type] = data


def prefetch_panel(panel_type):
    """Fetch panel data in advance and cache it for the next render."""
    if panel_type in ("clock", "status"):
        return

    try:
        if panel_type == "weather":
            data = _request("GET", "/api/panel/weather")
        elif panel_type == "photo":
            data = _photo_raw()
        elif panel_type in ("sonos", "nowplaying"):
            data = _request("GET", "/api/panel/sonos")
        elif panel_type == "rail":
            data = _request("GET", "/api/panel/rail")
        elif panel_type == "calendar":
            data = _request("GET", "/api/panel/calendar")
        elif panel_type == "kilocode":
            data = _request("GET", "/api/panel/kilocode")
        else:
            return

        _prefetch_put(panel_type, data)
    except Exception:
        pass


def _pop_prefetch(panel_type):
    """Return cached data for a panel type and clear the cache, freeing the
    held bytes immediately regardless of which panel it was stored under."""
    data = _prefetch_cache.get(panel_type)
    if data is None:
        # get_sonos feeds from either 'sonos' or 'nowplaying' depending on the
        # carousel type name.
        data = _prefetch_cache.get("nowplaying")
    _prefetch_cache.clear()
    gc.collect()
    return data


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
    cached = _pop_prefetch("weather")
    if cached is not None:
        return cached
    return _request("GET", "/api/panel/weather")


def get_photo():
    cached = _pop_prefetch("photo")
    if cached is not None:
        return cached
    return _photo_raw()


def _photo_raw():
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
    cached = _pop_prefetch("sonos")
    if cached is not None:
        return cached
    return _request("GET", "/api/panel/sonos")


def get_rail():
    cached = _pop_prefetch("rail")
    if cached is not None:
        return cached
    return _request("GET", "/api/panel/rail")


def get_calendar():
    cached = _pop_prefetch("calendar")
    if cached is not None:
        return cached
    return _request("GET", "/api/panel/calendar")


def get_kilocode():
    cached = _pop_prefetch("kilocode")
    if cached is not None:
        return cached
    return _request("GET", "/api/panel/kilocode")


# Maximum album art payload in bytes. Protects the ESP32's limited heap from a
# huge/malicious art response during download.
MAX_ALBUM_ART_BYTES = 60 * 1024


def download_album_art(art_url):
    url = config.API_HOST + art_url
    headers = {"X-API-Key": config.API_KEY}

    try:
        resp = urequests.get(url, headers=headers)
        if resp.status_code != 200:
            resp.close()
            return None

        # Reject oversized responses up-front from the Content-Length header
        # (when present) so we don't buffer a huge body into the heap first.
        # The post-read check below is the fallback for chunked/no-length.
        content_length = 0
        try:
            content_length = int(resp.headers.get("Content-Length", 0))
        except (AttributeError, ValueError, TypeError):
            pass
        if content_length and content_length > MAX_ALBUM_ART_BYTES:
            print("Album art Content-Length out of bounds:", content_length)
            resp.close()
            return None

        data = resp.content
        resp.close()
        gc.collect()

        if len(data) == 0 or len(data) > MAX_ALBUM_ART_BYTES:
            print("Album art size out of bounds:", len(data))
            return None
        return data
    except Exception as e:
        print("Album art error:", e)
        gc.collect()
        return None
