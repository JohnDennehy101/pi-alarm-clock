ALTER TABLE calendars
    ADD COLUMN type TEXT NOT NULL DEFAULT 'standard'
    CHECK (type IN ('advent', 'standard'));

-- The import creates the calendar named "Advent"; it is the one
-- calendar this migration types advent. A renamed imported calendar
-- keeps the default and is re-typed from the calendar builder.
UPDATE calendars SET type = 'advent' WHERE name = 'Advent';

-- The firing alarm's board cast renders this calendar; ON DELETE
-- RESTRICT makes the database refuse deleting a referenced calendar.
ALTER TABLE alarms
    ADD COLUMN chromecast_calendar_id TEXT
    REFERENCES calendars(id) ON DELETE RESTRICT;

-- The global active-calendar pointer has no owner anymore: each alarm
-- carries its own calendar reference.
DROP TABLE calendar_settings;