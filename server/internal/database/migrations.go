package database

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// migrationPaths names the file-state locations the migration-time
// imports read. Each import runs after every migration and is a no-op
// once its table holds rows.
type migrationPaths struct {
	boardTimeline     string
	calendarConfig    string
	calendarLedgerDir string
	mediaDir          string
}

func applyMigrations(db *sql.DB, paths migrationPaths) error {
	source, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("creating migration source: %w", err)
	}
	defer source.Close()

	driver, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		return fmt.Errorf("creating migration driver: %w", err)
	}

	m, err := migrate.NewWithInstance(
		"iofs",
		source,
		"sqlite",
		driver,
	)
	if err != nil {
		return fmt.Errorf("creating migration instance: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("applying migrations: %w", err)
	}

	if err := importBoardPresets(db, paths.boardTimeline); err != nil {
		return err
	}

	if err := importMediaAndCalendars(db, paths); err != nil {
		return err
	}

	return nil
}
