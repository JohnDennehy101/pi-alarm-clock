package app

import (
	"context"
	"log"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// calendarPhase is the stills-side decoration clock: themed decorations
// (twinkle, snowfall) advance once per rendered board.
func calendarPhase(now time.Time) float64 {
	return float64(now.Unix() % 3600)
}

func (s *CalendarService) GridView(calendarID string, now time.Time) *display.CalendarView {
	grid := s.gridData(calendarID, now)

	return &display.CalendarView{
		Grid:  grid,
		Phase: calendarPhase(now),
		Theme: s.themeFor(now),
	}
}

func (s *CalendarService) gridData(calendarID string, now time.Time) *display.CalendarGrid {
	grid := &display.CalendarGrid{
		Year:  now.Year(),
		Month: now.Month(),
		Today: now.Day(),
		Style: display.CalendarGridMonth,
	}

	if resolved, err := s.resolve(); err == nil {
		grid.Style = resolved.GridStyle
	}

	if s.adventActive(calendarID, now) && grid.Style != display.CalendarGridMonth {
		grid.Style = display.CalendarGridDoors
	} else if !s.adventActive(calendarID, now) && grid.Style == display.CalendarGridDoors {
		grid.Style = display.CalendarGridMonth
	}

	return grid
}

func (s *CalendarService) CountdownView(
	calendarID string,
	now time.Time,
	remaining time.Duration,
) *display.CalendarView {
	grid := s.gridData(calendarID, now)

	return &display.CalendarView{
		Countdown: &display.CalendarCountdown{
			Grid:    *grid,
			Seconds: int(remaining.Seconds()),
		},
		Phase: calendarPhase(now),
		Theme: s.themeFor(now),
	}
}

func (s *CalendarService) RevealView(
	ctx context.Context,
	calendarID string,
	now time.Time,
	stage int,
) *display.CalendarView {
	grid := s.gridData(calendarID, now)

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

func (s *CalendarService) ContentView(
	ctx context.Context,
	calendarID string,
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
