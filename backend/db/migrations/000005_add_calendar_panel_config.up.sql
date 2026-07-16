INSERT INTO panel_config (type, display_order, interval_seconds, enabled, extend_on_active) VALUES
    ('calendar', 7, 15, true, false);

INSERT INTO app_config (key, value) VALUES
    ('calendar_ics_url', ''),
    ('calendar_name', 'Calendar')
ON CONFLICT (key) DO NOTHING;
