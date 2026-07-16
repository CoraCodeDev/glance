DELETE FROM panel_config WHERE type = 'calendar';
DELETE FROM app_config WHERE key IN ('calendar_ics_url', 'calendar_name');
