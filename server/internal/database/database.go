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
}

func New(ctx context.Context, dataDir string) (*Database, error) {
	db, err := OpenSQLite(
		ctx,
		filepath.Join(dataDir, "alarms.db"),
	)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if err := applyMigrations(db, boardTimelinePath(dataDir)); err != nil {
		db.Close()
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	return &Database{
		DB:                    db,
		AlarmRepository:       NewAlarmRepository(db),
		BoardPresetRepository: NewBoardPresetRepository(db),
	}, nil
}

// boardTimelinePath mirrors the timeline file location the app services
// use (internal/app/services.go); the board preset import reads it once.
func boardTimelinePath(dataDir string) string {
	return filepath.Join(dataDir, "board-timeline.yml")
}

func (d *Database) Close() error {
	return d.DB.Close()
}
