package database

import (
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrBoardPresetNotFound = errors.New("board preset not found")
	ErrBoardPresetExists   = errors.New("board preset already exists")
	ErrBoardPresetBuiltin  = errors.New("built-in board preset cannot be modified")
)

// BoardPreset is a stored preset row. Composition is the timeline
// expression text: comma-joined view[:duration[:refresh]] entries.
type BoardPreset struct {
	Name        string
	Composition string
	BuiltIn     bool
}

// BoardPresetRepository CRUDs the board_presets table. Methods are
// synchronous because the board service's preset surface carries no
// request context. Built-in protection lives here so every caller gets
// the same guarantee; the create existence check is safe because the
// board service serializes preset writes.
type BoardPresetRepository struct {
	db *sql.DB
}

func NewBoardPresetRepository(db *sql.DB) *BoardPresetRepository {
	return &BoardPresetRepository{db: db}
}

func (r *BoardPresetRepository) List() ([]BoardPreset, error) {
	rows, err := r.db.Query(
		`SELECT name, composition, built_in FROM board_presets ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing board presets: %w", err)
	}
	defer rows.Close()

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

func (r *BoardPresetRepository) Get(name string) (BoardPreset, error) {
	var preset BoardPreset

	err := r.db.QueryRow(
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

func (r *BoardPresetRepository) Create(name, composition string) error {
	if _, err := r.Get(name); err == nil {
		return ErrBoardPresetExists
	} else if !errors.Is(err, ErrBoardPresetNotFound) {
		return err
	}

	if _, err := r.db.Exec(
		`INSERT INTO board_presets (name, composition, built_in) VALUES (?, ?, 0)`,
		name,
		composition,
	); err != nil {
		return fmt.Errorf("creating board preset: %w", err)
	}

	return nil
}

func (r *BoardPresetRepository) Update(name, composition string) error {
	preset, err := r.Get(name)
	if err != nil {
		return err
	}

	if preset.BuiltIn {
		return ErrBoardPresetBuiltin
	}

	result, err := r.db.Exec(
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

func (r *BoardPresetRepository) Delete(name string) error {
	preset, err := r.Get(name)
	if err != nil {
		return err
	}

	if preset.BuiltIn {
		return ErrBoardPresetBuiltin
	}

	result, err := r.db.Exec(
		`DELETE FROM board_presets WHERE name = ?`,
		name,
	)
	if err != nil {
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
