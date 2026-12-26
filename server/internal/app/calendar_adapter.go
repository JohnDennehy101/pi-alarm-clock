package app

import (
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// NewCalendarRepositoryPort adapts a concrete database.CalendarRepository
// to the calendar.Repository port. Delegates to the calendar package.
func NewCalendarRepositoryPort(repo *database.CalendarRepository) calendar.Repository {
	return calendar.NewRepositoryPort(repo)
}

// NewCalendarContentPort adapts a concrete database.MediaRepository to
// the calendar.ContentStore port. Delegates to the calendar package.
func NewCalendarContentPort(repo *database.MediaRepository) calendar.ContentStore {
	return calendar.NewContentPort(repo)
}
