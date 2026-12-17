CREATE TABLE media_items (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    file_path TEXT NOT NULL,
    thumb_path TEXT,
    byte_size INTEGER NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE calendars (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    start_date TEXT NOT NULL,
    end_date TEXT NOT NULL
);

CREATE TABLE calendar_pool (
    calendar_id TEXT NOT NULL REFERENCES calendars(id) ON DELETE CASCADE,
    media_id TEXT NOT NULL REFERENCES media_items(id) ON DELETE RESTRICT,
    position INTEGER NOT NULL,
    PRIMARY KEY (calendar_id, position)
);

CREATE TABLE calendar_entries (
    calendar_id TEXT NOT NULL REFERENCES calendars(id) ON DELETE CASCADE,
    date TEXT NOT NULL,
    media_id TEXT REFERENCES media_items(id) ON DELETE RESTRICT,
    message TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (calendar_id, date)
);

CREATE TABLE calendar_assignments (
    calendar_id TEXT NOT NULL REFERENCES calendars(id) ON DELETE CASCADE,
    date TEXT NOT NULL,
    media_id TEXT NOT NULL REFERENCES media_items(id) ON DELETE RESTRICT,
    PRIMARY KEY (calendar_id, date)
);

CREATE TABLE calendar_settings (
    id INTEGER PRIMARY KEY CHECK (id = 0),
    active_calendar_id TEXT REFERENCES calendars(id) ON DELETE RESTRICT
);

-- The advent state import (media rows, the Advent calendar, its pool,
-- entries, assignments, and the active pointer) runs as Go code right
-- after this migration (media_calendars.go): the import reads the
-- calendar YAML, the advent image directory, and the season ledger
-- before the rows can be written.
