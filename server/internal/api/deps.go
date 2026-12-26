package api

import (
	"context"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// Narrow handler dependencies for the calendar video and calendar day
// paths, defined at the consumer side so tests inject small fakes
// instead of constructing concrete app.Services literals. When the
// field is nil the handler falls back to a.services.Board or
// a.services.Calendar, so production wiring through NewRouter is
// unchanged. Subsequent tasks extend this pattern to the remaining
// handler groups.

// calendarVideoBoard is the portion of app.BoardService the calendar
// video handlers call.
type calendarVideoBoard interface {
	StartPreviewVideoRender(ctx context.Context, calendarID string, panel display.Panel, at time.Time) (app.VideoClipStatus, error)
	VideoPreviewStatus(calendarID string, panel display.Panel, at time.Time) (app.VideoClipStatus, error)
}

// calendarDayService is the portion of app.CalendarService the calendar
// day handler calls.
type calendarDayService interface {
	DayView(calendarID, date string) (*app.CalendarDayResult, error)
}
