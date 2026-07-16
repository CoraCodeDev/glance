CREATE TABLE app_config (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL DEFAULT ''
);

INSERT INTO app_config (key, value) VALUES
    ('weather_latitude', '53.4830'),
    ('weather_longitude', '-2.2931'),
    ('weather_location', 'Salford'),
    ('rail_station_crs', 'MAN'),
    ('rail_station_name', 'Manchester Piccadilly'),
    ('rail_username', ''),
    ('rail_password', '');
