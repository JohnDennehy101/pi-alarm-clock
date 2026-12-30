package alarmapp

import (
	"context"
	"errors"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// boardPresetStoreAdapter bridges *database.BoardPresetRepository to the
// BoardPresetStore port.
type boardPresetStoreAdapter struct {
	repo *database.BoardPresetRepository
}

// NewBoardPresetStorePort adapts a concrete BoardPresetRepository to the
// BoardPresetStore port. Returns nil for a nil repository.
func NewBoardPresetStorePort(repo *database.BoardPresetRepository) BoardPresetStore {
	if repo == nil {
		return nil
	}

	return &boardPresetStoreAdapter{repo: repo}
}

func (a *boardPresetStoreAdapter) Get(ctx context.Context, name string) (BoardPreset, error) {
	preset, err := a.repo.Get(ctx, name)
	if err != nil {
		if errors.Is(err, database.ErrBoardPresetNotFound) {
			return BoardPreset{}, ErrBoardPresetNotFound
		}

		return BoardPreset{}, err
	}

	return BoardPreset{Name: preset.Name}, nil
}

// calendarStoreAdapter bridges *database.CalendarRepository to the
// CalendarStore port.
type calendarStoreAdapter struct {
	repo *database.CalendarRepository
}

// NewCalendarStorePort adapts a concrete CalendarRepository to the
// CalendarStore port. Returns nil for a nil repository.
func NewCalendarStorePort(repo *database.CalendarRepository) CalendarStore {
	if repo == nil {
		return nil
	}

	return &calendarStoreAdapter{repo: repo}
}

func (a *calendarStoreAdapter) Get(ctx context.Context, id string) (Calendar, error) {
	cal, err := a.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrCalendarNotFound) {
			return Calendar{}, ErrCalendarNotFound
		}

		return Calendar{}, err
	}

	return Calendar{ID: cal.ID}, nil
}
