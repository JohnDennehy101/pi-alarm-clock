CREATE TABLE calendar_settings (
    id INTEGER PRIMARY KEY CHECK (id = 0),
    active_calendar_id TEXT REFERENCES calendars(id) ON DELETE RESTRICT
);

ALTER TABLE calendars DROP COLUMN type;
ALTER TABLE alarms DROP COLUMN chromecast_calendar_id;