# Security

Glance is designed to run on a trusted home LAN: the ESP32 polls the
backend over HTTP, and the admin UI is protected by a single admin
password plus an API key. Set strong values for `ADMIN_PASSWORD` and
`GLANCE_API_KEY` (see `.env.example`), and do not expose the admin UI
directly to the internet without putting authentication in front of it.

## Reporting a vulnerability

Please do not post exploit details, credentials, private URLs (such as
calendar ICS feeds) or unredacted logs in a public issue.

This repository does not currently advertise a private vulnerability
reporting channel, so please use this fallback instead:

1. Open a GitHub issue whose title only says you have a security concern
   and would like a private way to contact the maintainer.
2. Include **no** technical details, secrets or proof-of-concept in that
   issue.
3. Wait for a maintainer to reply with a secure contact route, then share
   details there.

If that route never arrives, the details are still safer unreported than
posted publicly. Thank you for reporting responsibly.

## Secrets

Never commit `.env` or `esp32/config.py`, and never paste API keys,
passwords or feed URLs into issues, pull requests or logs. Example
configs in this repo contain placeholders only.
