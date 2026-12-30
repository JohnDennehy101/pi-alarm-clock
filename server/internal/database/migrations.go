package database

import (
	"context"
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

// migrationPaths names the file-state locations the data-seed imports
// read. Each import is a no-op once its table holds rows.
type migrationPaths struct {
	boardTimeline     string
	calendarConfig    string
	calendarLedgerDir string
	mediaDir          string
}

// applyMigrations runs the SQL schema migrations only. Data-seed imports
// are separate — see seedDatabase.
func applyMigrations(db *sql.DB) error {
	source, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("creating migration source: %w", err)
	}
	defer func() { _ = source.Close() }()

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

	return nil
}

// seedDatabase runs the data-seed imports after the schema migrations.
// Each import is a no-op once its table holds rows, so a failed import
// leaves the tables empty and retries on the next start.
func seedDatabase(ctx context.Context, db *sql.DB, paths migrationPaths) error {
	if err := importBoardPresets(ctx, db, paths.boardTimeline); err != nil {
		return err
	}

	if err := importMediaAndCalendars(ctx, db, paths); err != nil {
		return err
	}

	return nil
}
