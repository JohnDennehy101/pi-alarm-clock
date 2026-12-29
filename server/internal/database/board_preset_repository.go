package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrBoardPresetNotFound = errors.New("board preset not found")
	ErrBoardPresetExists   = errors.New("board preset already exists")
	ErrBoardPresetBuiltin  = errors.New("built-in board preset cannot be modified")
	ErrBoardPresetInUse    = errors.New("board preset is referenced by alarms")
)

// foreignKeyViolation marks the modernc sqlite error text for a failed
// foreign key constraint; the driver exports no typed constraint errors.
const foreignKeyViolation = "FOREIGN KEY constraint failed"

// BoardPreset is a stored preset row. Composition is the timeline
// expression text: comma-joined view[:duration[:refresh]] entries.
type BoardPreset struct {
	Name        string
	Composition string
	BuiltIn     bool
}

// BoardPresetRepository CRUDs the board_presets table. Methods take the
// caller's context so cancellation propagates to the SQLite calls.
// Built-in protection lives here so every caller gets the same
// guarantee; the create existence check is safe because the board
// service serializes preset writes.
type BoardPresetRepository struct {
	db *sql.DB
}

func NewBoardPresetRepository(db *sql.DB) *BoardPresetRepository {
	return &BoardPresetRepository{db: db}
}

func (r *BoardPresetRepository) List(ctx context.Context) ([]BoardPreset, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT name, composition, built_in FROM board_presets ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing board presets: %w", err)
	}
	defer func() { _ = rows.Close() }()

	presets := make([]BoardPreset, 0)

	for rows.Next() {
		var preset BoardPreset

		if err := rows.Scan(&preset.Name, &preset.Composition, &preset.BuiltIn); err != nil {
			return nil, fmt.Errorf("scanning board preset: %w", err)
		}

		presets = append(presets, preset)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating board presets: %w", err)
	}

	return presets, nil
}

func (r *BoardPresetRepository) Get(ctx context.Context, name string) (BoardPreset, error) {
	var preset BoardPreset

	err := r.db.QueryRowContext(ctx,
		`SELECT name, composition, built_in FROM board_presets WHERE name = ?`,
		name,
	).Scan(&preset.Name, &preset.Composition, &preset.BuiltIn)
	if errors.Is(err, sql.ErrNoRows) {
		return BoardPreset{}, ErrBoardPresetNotFound
	}
	if err != nil {
		return BoardPreset{}, fmt.Errorf("getting board preset: %w", err)
	}

	return preset, nil
}

func (r *BoardPresetRepository) Create(ctx context.Context, name, composition string) error {
	if _, err := r.Get(ctx, name); err == nil {
		return ErrBoardPresetExists
	} else if !errors.Is(err, ErrBoardPresetNotFound) {
		return err
	}

	if _, err := r.db.ExecContext(ctx,
		`INSERT INTO board_presets (name, composition, built_in) VALUES (?, ?, 0)`,
		name,
		composition,
	); err != nil {
		return fmt.Errorf("creating board preset: %w", err)
	}

	return nil
}

func (r *BoardPresetRepository) Update(ctx context.Context, name, composition string) error {
	preset, err := r.Get(ctx, name)
	if err != nil {
		return err
	}

	if preset.BuiltIn {
		return ErrBoardPresetBuiltin
	}

	result, err := r.db.ExecContext(ctx,
		`UPDATE board_presets SET composition = ? WHERE name = ?`,
		composition,
		name,
	)
	if err != nil {
		return fmt.Errorf("updating board preset: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking updated board preset: %w", err)
	}

	if affected == 0 {
		return ErrBoardPresetNotFound
	}

	return nil
}

func (r *BoardPresetRepository) Delete(ctx context.Context, name string) error {
	preset, err := r.Get(ctx, name)
	if err != nil {
		return err
	}

	if preset.BuiltIn {
		return ErrBoardPresetBuiltin
	}

	result, err := r.db.ExecContext(ctx,
		`DELETE FROM board_presets WHERE name = ?`,
		name,
	)
	if err != nil {
		// The ON DELETE RESTRICT reference on alarms.board_timeline_preset
		// refuses deleting a referenced preset; surface that as a typed
		// error instead of an opaque constraint failure.
		if strings.Contains(err.Error(), foreignKeyViolation) {
			return ErrBoardPresetInUse
		}

		return fmt.Errorf("deleting board preset: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted board preset: %w", err)
	}

	if affected == 0 {
		return ErrBoardPresetNotFound
	}

	return nil
}

// NamesReferencingPreset returns the names of the alarms whose
// board_timeline_preset reference names the preset, ordered by name.
// It explains a delete the RESTRICT reference refused.
func (r *BoardPresetRepository) NamesReferencingPreset(ctx context.Context, name string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT name FROM alarms WHERE board_timeline_preset = ? ORDER BY name`,
		name,
	)
	if err != nil {
		return nil, fmt.Errorf("listing alarms referencing preset %q: %w", name, err)
	}
	defer func() { _ = rows.Close() }()

	names := make([]string, 0)

	for rows.Next() {
		var alarmName string

		if err := rows.Scan(&alarmName); err != nil {
			return nil, fmt.Errorf("scanning alarm referencing preset %q: %w", name, err)
		}

		names = append(names, alarmName)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating alarms referencing preset %q: %w", name, err)
	}

	return names, nil
}
