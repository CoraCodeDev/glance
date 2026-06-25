CREATE TABLE panel_config (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    type TEXT NOT NULL UNIQUE,
    display_order INT NOT NULL DEFAULT 0,
    interval_seconds INT NOT NULL DEFAULT 10,
    enabled BOOLEAN NOT NULL DEFAULT true,
    extend_on_active BOOLEAN NOT NULL DEFAULT false
);

INSERT INTO panel_config (type, display_order, interval_seconds, enabled, extend_on_active) VALUES
    ('weather', 1, 10, true, false),
    ('photo', 2, 10, true, false),
    ('nowplaying', 3, 10, true, true),
    ('clock', 4, 10, true, false),
    ('status', 5, 10, true, false);
