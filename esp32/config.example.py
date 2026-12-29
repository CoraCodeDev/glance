# WiFi + API configuration
# Copy this to config.py and fill in your settings

SSID = "your_wifi_ssid"
PASSWORD = "your_wifi_password"

# Backend API key (must match GLANCE_API_KEY on the server)
API_KEY = "changeme"

# Backend server IP + port
API_HOST = "http://192.168.1.100:8080"

# Timezone: "UK" = automatic BST/GMT daylight saving (UTC+1 from 01:00 UTC
# last Sunday of March to 01:00 UTC last Sunday of October, else UTC).
# Or use a fixed numeric offset in hours from UTC (0=GMT, 1=BST, 5.5, -5...).
TZ_OFFSET = "UK"
