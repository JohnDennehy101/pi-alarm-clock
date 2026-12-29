package calendar

import (
	"context"
	"log"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// --- View construction ---

// calendarPhase is the stills-side decoration clock: themed decorations
// (twinkle, snowfall) advance once per rendered board.
func calendarPhase(now time.Time) float64 {
	return float64(now.Unix() % 3600)
}

// GridView builds the calendar grid view for the addressed calendar.
func (s *Service) GridView(ctx context.Context, calendarID CalendarID, now time.Time) *display.CalendarView {
	grid := s.gridData(ctx, calendarID, now)

	return &display.CalendarView{
		Grid:  grid,
		Phase: calendarPhase(now),
		Theme: s.themeFor(now),
	}
}

// GridData builds the calendar grid data for the addressed calendar.
// Exported for the board video pipeline.
func (s *Service) GridData(ctx context.Context, calendarID CalendarID, now time.Time) *display.CalendarGrid {
	return s.gridData(ctx, calendarID, now)
}

func (s *Service) gridData(ctx context.Context, calendarID CalendarID, now time.Time) *display.CalendarGrid {
	grid := &display.CalendarGrid{
		Year:  now.Year(),
		Month: now.Month(),
		Today: now.Day(),
		Style: display.CalendarGridMonth,
	}

	if resolved, err := s.resolve(); err == nil {
		grid.Style = resolved.GridStyle
	}

	if s.adventActive(ctx, calendarID, now) && grid.Style != display.CalendarGridMonth {
		grid.Style = display.CalendarGridDoors
	} else if !s.adventActive(ctx, calendarID, now) && grid.Style == display.CalendarGridDoors {
		grid.Style = display.CalendarGridMonth
	}

	return grid
}

// CountdownView builds the calendar countdown view.
func (s *Service) CountdownView(
	ctx context.Context,
	calendarID CalendarID,
	now time.Time,
	remaining time.Duration,
) *display.CalendarView {
	grid := s.gridData(ctx, calendarID, now)

	return &display.CalendarView{
		Countdown: &display.CalendarCountdown{
			Grid:    *grid,
			Seconds: int(remaining.Seconds()),
		},
		Phase: calendarPhase(now),
		Theme: s.themeFor(now),
	}
}

// RevealView builds the calendar reveal view at the given stage.
func (s *Service) RevealView(
	ctx context.Context,
	calendarID CalendarID,
	now time.Time,
	stage int,
) *display.CalendarView {
	grid := s.gridData(ctx, calendarID, now)

	reveal := &display.CalendarReveal{
		Grid:  *grid,
		Stage: stage,
	}

	if content, err := s.DayContent(ctx, calendarID, now); err != nil {
		log.Printf("Calendar: loading reveal content: %v", err)
	} else if content != nil {
		reveal.Image = content.Image
		reveal.Title = content.Title
		reveal.Message = content.Message
	}

	return &display.CalendarView{
		Reveal: reveal,
		Phase:  calendarPhase(now),
		Theme:  s.themeFor(now),
	}
}

// ContentView builds the calendar content view.
func (s *Service) ContentView(
	ctx context.Context,
	calendarID CalendarID,
	now time.Time,
) *display.CalendarView {
	content, err := s.DayContent(ctx, calendarID, now)
	if err != nil {
		log.Printf("Calendar: loading day content: %v", err)
		content = nil
	}

	view := &display.CalendarView{Phase: calendarPhase(now), Theme: s.themeFor(now)}

	if content != nil {
		view.Content = &display.CalendarContent{
			Image:   content.Image,
			Title:   content.Title,
			Message: content.Message,
		}
	} else {
		view.Content = &display.CalendarContent{}
	}

	return view
}

// ThemeFor returns the active calendar theme for the given time.
// Exported for the board video pipeline.
func (s *Service) ThemeFor(now time.Time) *display.CalendarTheme {
	return s.themeFor(now)
}
