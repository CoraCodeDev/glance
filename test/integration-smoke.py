#!/usr/bin/env python3
"""Glance backend integration smoke test.

Validates that all panel API endpoints return correct responses.
Run against a running Glance backend:

    GLANCE_API_KEY=test-key-123 ./test/integration-smoke.py

Requires: python3, requests library
"""

import os
import sys
import json
import time


API_HOST = os.getenv("API_HOST", "http://localhost:8080")
API_KEY = os.getenv("GLANCE_API_KEY", "test-key-123")

HEADERS = {"X-API-Key": API_KEY}

PASS = 0
FAIL = 0


def check(name, condition, detail=""):
    global PASS, FAIL
    if condition:
        PASS += 1
        print(f"  ✓ {name}")
    else:
        FAIL += 1
        print(f"  ✗ {name} {'- ' + detail if detail else ''}")


def check_status(name, resp, expected):
    check(f"{name} returns {expected}", resp.status_code == expected,
          f"got {resp.status_code}")


def check_json(name, resp):
    check(f"{name} is JSON", "application/json" in resp.headers.get("Content-Type", ""))


def check_field(name, data, field, expected_type=None):
    val = data.get(field)
    if val is None:
        check(f"{name}.{field} present", False, "missing")
        return
    check(f"{name}.{field} present", True)
    if expected_type:
        type_name = getattr(expected_type, "__name__", str(expected_type))
        check(f"{name}.{field} is matching type", isinstance(val, expected_type),
              f"got {type(val).__name__}")


try:
    import requests
except ImportError:
    print("python3-requests required: pip install requests")
    sys.exit(1)


def main():
    global PASS, FAIL
    resp = requests

    print("Glance Backend — Integration Smoke Test")
    print(f"API: {API_HOST}\n")

    print("=== /health ===")
    r = resp.get(f"{API_HOST}/health", timeout=5)
    check_status("health", r, 200)
    data = r.json()
    check("health.status is ok", data.get("status") == "ok")

    print("\n=== /api/version (unauth) ===")
    r = resp.get(f"{API_HOST}/api/version", timeout=5)
    check_status("version unauth", r, 401)

    print("\n=== /api/version (auth) ===")
    r = resp.get(f"{API_HOST}/api/version", headers=HEADERS, timeout=5)
    check_status("version auth", r, 200)
    check_json("version", r)
    data = r.json()
    check_field("version", data, "server_version", str)

    print("\n=== /api/panels ===")
    r = resp.get(f"{API_HOST}/api/panels", headers=HEADERS, timeout=5)
    check_status("panels", r, 200)
    data = r.json()
    check("panels is list", isinstance(data, list), f"got {type(data).__name__}")
    if isinstance(data, list):
        check("panels non-empty", len(data) > 0, "empty panel list")
        for p in data:
            check_field(f"panel.{p.get('type','?')}", p, "type", str)
            check_field(f"panel.{p.get('type','?')}", p, "interval", int)
            check(f"panel.{p['type']}.order", "extend_on_active" in p, "missing")

    print("\n=== /api/panel/weather ===")
    r = resp.get(f"{API_HOST}/api/panel/weather", headers=HEADERS, timeout=10)
    check_status("weather", r, 200)
    data = r.json()
    check_field("weather", data, "temp", (int, float))
    check_field("weather", data, "condition", str)
    check_field("weather", data, "icon_code", str)
    check_field("weather", data, "location", str)
    check("weather.icon_code valid", data.get("icon_code") in
          ("sun", "cloud", "rain", "snow", "partly-cloudy", "thunderstorm", "unavailable"),
          f"unexpected icon: {data.get('icon_code')}")

    print("\n=== /api/panel/photo ===")
    r = resp.get(f"{API_HOST}/api/panel/photo", headers=HEADERS, timeout=10)
    if r.status_code == 204:
        check("photo (no photos)", True, "204 no content — expected when no photos uploaded")
    elif r.status_code == 200:
        ct = r.headers.get("Content-Type", "")
        check("photo is JPEG", "image/jpeg" in ct, f"got {ct}")
        check("photo has data", len(r.content) > 0)
    else:
        check_status("photo", r, 204)

    print("\n=== /api/panel/sonos ===")
    r = resp.get(f"{API_HOST}/api/panel/sonos", headers=HEADERS, timeout=10)
    check_status("sonos", r, 200)
    data = r.json()
    check_field("sonos", data, "playing", bool)
    check_field("sonos", data, "title", str)
    check_field("sonos", data, "progress", int)
    check_field("sonos", data, "duration", int)
    check_field("sonos", data, "album_art_changed", bool)

    print("\n=== /admin (web UI) ===")
    r = resp.get(f"{API_HOST}/admin/", headers=HEADERS, timeout=5)
    check_status("admin dashboard", r, 200)
    check("admin is HTML", "text/html" in r.headers.get("Content-Type", ""))

    r = resp.get(f"{API_HOST}/admin/photos", headers=HEADERS, timeout=5)
    check_status("admin photos", r, 200)

    r = resp.get(f"{API_HOST}/admin/panels", headers=HEADERS, timeout=5)
    check_status("admin panels", r, 200)

    r = resp.get(f"{API_HOST}/admin/weather", headers=HEADERS, timeout=5)
    check_status("admin weather", r, 200)

    print(f"\n{'='*40}")
    print(f"Results: {PASS} passed, {FAIL} failed")
    if FAIL > 0:
        sys.exit(1)


if __name__ == "__main__":
    main()
