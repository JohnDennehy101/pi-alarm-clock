-- Rows backfilled by the up migration hold the preset name in the
-- reference column with the expression cleared; restore the expression
-- shape before dropping the column and the table.
UPDATE alarms
   SET board_timeline = board_timeline_preset
 WHERE board_timeline_preset IS NOT NULL;

ALTER TABLE alarms DROP COLUMN board_timeline_preset;

DROP TABLE board_presets;