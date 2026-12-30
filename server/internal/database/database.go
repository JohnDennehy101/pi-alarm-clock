package database

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
)

type Database struct {
	DB                    *sql.DB
	AlarmRepository       *AlarmRepository
	BoardPresetRepository *BoardPresetRepository
	MediaRepository       *MediaRepository
	CalendarRepository    *CalendarRepository
}

func New(ctx context.Context, dataDir string) (*Database, error) {
	db, err := OpenSQLite(
		ctx,
		filepath.Join(dataDir, "alarms.db"),
	)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	paths := migrationPaths{
		boardTimeline:     boardTimelinePath(dataDir),
		calendarConfig:    calendarConfigPath(dataDir),
		calendarLedgerDir: calendarLedgerDir(dataDir),
		mediaDir:          mediaDataDir(dataDir),
	}

	if err := applyMigrations(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	if err := seedDatabase(ctx, db, paths); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("seeding database: %w", err)
	}

	return &Database{
		DB:                    db,
		AlarmRepository:       NewAlarmRepository(db),
		BoardPresetRepository: NewBoardPresetRepository(db),
		MediaRepository:       NewMediaRepository(db, mediaDataDir(dataDir)),
		CalendarRepository:    NewCalendarRepository(db),
	}, nil
}

// boardTimelinePath mirrors the timeline file location the app services
// use (internal/app/services.go); the board preset import reads it once.
func boardTimelinePath(dataDir string) string {
	return filepath.Join(dataDir, "board-timeline.yml")
}

// calendarConfigPath, calendarLedgerDir, and mediaDataDir mirror the
// calendar file locations the app services use
// (internal/app/calendar_config.go); the media and calendar import
// reads them once.
func calendarConfigPath(dataDir string) string {
	return filepath.Join(dataDir, "calendar", "calendar.yml")
}

func calendarLedgerDir(dataDir string) string {
	return filepath.Join(dataDir, "calendar", "advent")
}

func mediaDataDir(dataDir string) string {
	return filepath.Join(dataDir, "media")
}

func (d *Database) Close() error {
	return d.DB.Close()
}
