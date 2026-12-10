ALTER TABLE alarms
    ADD COLUMN kasa_enabled INTEGER NOT NULL DEFAULT 0
        CHECK (kasa_enabled IN (0, 1));

ALTER TABLE alarms
    ADD COLUMN kasa_plug_ids TEXT NOT NULL DEFAULT '[]';