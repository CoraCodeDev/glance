INSERT INTO panel_config (type, display_order, interval_seconds, enabled, extend_on_active) VALUES
    ('kilocode', 8, 15, true, false);

INSERT INTO app_config (key, value) VALUES
    ('kilocode_api_key', '')
ON CONFLICT (key) DO NOTHING;
