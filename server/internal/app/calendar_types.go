package app

import (
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// Type aliases preserving the old app-package names during the migration
// to the internal/calendar package. These will be removed in task 6.1
// when the facade is retired.

// CalendarService is the calendar application service.
type CalendarService = calendar.Service

// DayContent is the resolved content for one calendar day.
type DayContent = calendar.DayContent

// CalendarDayResult is the application-layer answer for one calendar day.
type CalendarDayResult = calendar.DayResult

// CalendarDayEntry is a pinned entry on a calendar day.
type CalendarDayEntry = calendar.DayEntry

// CalendarDayAssignment maps a date to a media item.
type CalendarDayAssignment = calendar.DayAssignment

// NewCalendarService builds the styling-only calendar service.
func NewCalendarService(dataDir string) *CalendarService {
	return calendar.NewService(dataDir)
}

// NewCalendarServiceWithContent builds the calendar service against the
// calendar and media repositories.
func NewCalendarServiceWithContent(
	dataDir string,
	calendars *database.CalendarRepository,
	media *database.MediaRepository,
) *CalendarService {
	return calendar.NewServiceWithContent(
		dataDir,
		NewCalendarRepositoryPort(calendars),
		NewCalendarContentPort(media),
	)
}
