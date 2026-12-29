package board

import (
	"context"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// Compile-time assertions that infrastructure adapters satisfy the
// consumer-owned ports.
var (
	_ BoardRenderer     = (*display.BoardRenderer)(nil)
	_ BoardTimetable    = (*bus.Timetable)(nil)
	_ BoardRealtime     = (*bus.RealtimeService)(nil)
	_ BoardCalendarView = (*calendar.Service)(nil)
	_ BoardPresetStore  = (*database.BoardPresetRepository)(nil)
)

// BoardRenderer is the consumer-owned port for rendering board frames.
// The display.BoardRenderer infrastructure adapter implements this.
type BoardRenderer interface {
	RenderBoard(ctx context.Context, at time.Time, view display.BoardView) ([]byte, error)
}

// BoardTimetable is the consumer-owned port for bus timetable data.
// The bus.Timetable infrastructure adapter implements this.
type BoardTimetable interface {
	MapTrips(stopNumber bus.StopNumber, now time.Time, windowMinutes int, updates map[string]map[string]time.Time) ([]bus.MapTrip, error)
	StopPosition(stopNumber bus.StopNumber) (bus.MapCoordinate, error)
	GetDepartures(stopNumber bus.StopNumber, now time.Time, limit int) ([]bus.Departure, error)
}

// BoardRealtime is the consumer-owned port for realtime bus updates.
// The bus.RealtimeService infrastructure adapter implements this.
type BoardRealtime interface {
	Updates() map[string]map[string]time.Time
	Refresh(ctx context.Context, stopNumber bus.StopNumber) error
	Enrich(scheduled []bus.Departure) []bus.Departure
}

// BoardCalendarView is the consumer-owned port for calendar view
// construction. The calendar.Service application service implements this.
type BoardCalendarView interface {
	GridView(ctx context.Context, calendarID calendar.CalendarID, now time.Time) *display.CalendarView
	CountdownView(ctx context.Context, calendarID calendar.CalendarID, now time.Time, remaining time.Duration) *display.CalendarView
	RevealView(ctx context.Context, calendarID calendar.CalendarID, now time.Time, stage int) *display.CalendarView
	ContentView(ctx context.Context, calendarID calendar.CalendarID, now time.Time) *display.CalendarView
	GridData(ctx context.Context, calendarID calendar.CalendarID, now time.Time) *display.CalendarGrid
	ThemeFor(now time.Time) *display.CalendarTheme
	DayContent(ctx context.Context, calendarID calendar.CalendarID, now time.Time) (*calendar.DayContent, error)
	DayContentTransient(ctx context.Context, calendarID calendar.CalendarID, now time.Time) (*calendar.DayContent, error)
	ContentKeyFor(ctx context.Context, calendarID calendar.CalendarID, date calendar.CalendarDate) string
	ContentKeyTransientFor(ctx context.Context, calendarID calendar.CalendarID, date calendar.CalendarDate) string
	FestiveLightingFor(now time.Time) ([]string, int, bool)
}

// BoardPresetStore is the consumer-owned port for board preset
// persistence. The database.BoardPresetRepository infrastructure adapter
// implements this. The database.BoardPreset type is accepted as a
// type-only DTO — the board package maps it to its own BoardPreset
// for API responses and maps database sentinel errors to board errors.
type BoardPresetStore interface {
	List(ctx context.Context) ([]database.BoardPreset, error)
	Get(ctx context.Context, name string) (database.BoardPreset, error)
	Create(ctx context.Context, name, composition string) error
	Update(ctx context.Context, name, composition string) error
	Delete(ctx context.Context, name string) error
	NamesReferencingPreset(ctx context.Context, name string) ([]string, error)
}
