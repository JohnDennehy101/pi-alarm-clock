CREATE TABLE board_presets (
    name TEXT PRIMARY KEY,
    composition TEXT NOT NULL,
    built_in INTEGER NOT NULL DEFAULT 0 CHECK (built_in IN (0, 1))
);

-- Built-in seeding, the timeline YAML import, and the alarm backfill run
-- as Go code right after this migration (board_presets.go): the import
-- must read the timeline file before the backfill can match names.

ALTER TABLE alarms
    ADD COLUMN board_timeline_preset TEXT
        REFERENCES board_presets(name) ON DELETE RESTRICT;
