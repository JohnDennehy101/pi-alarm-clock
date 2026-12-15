ALTER TABLE alarms
    ADD COLUMN sonos_enabled INTEGER NOT NULL DEFAULT 1
        CHECK (sonos_enabled IN (0, 1));