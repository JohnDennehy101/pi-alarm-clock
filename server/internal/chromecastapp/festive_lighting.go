package chromecastapp

import (
	"context"
	"log"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
)

// SetFestiveLighting wires the optional Hue ceremony lighting: when a board
// session starts whose intro includes calendar steps, the active theme's
// configured lights glow for the intro duration.
func (s *ChromecastService) SetFestiveLighting(
	hue *hueapp.HueService,
	resolver func(time.Time) ([]string, int, bool),
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.hue = hue
	s.festiveLights = resolver
}

// startFestiveLighting glows the theme's Hue lights while the calendar
// ceremony (the board intro) plays, in the colour picked for that day. The
// board session context ends when the session does, so an early end still
// restores the lights. The ceremony takes ownership of the lights through
// the Hue service's arbiter, so a wake-up ramp writing the same lights
// pauses until the ceremony ends and then resumes.
func (s *ChromecastService) startFestiveLighting(
	ctx context.Context,
	start time.Time,
	timeline *board.Timeline,
) {
	s.mu.Lock()
	hue := s.hue
	resolver := s.festiveLights
	s.mu.Unlock()

	if !festiveLightingArmed(hue, resolver, timeline) {
		return
	}

	lights, brightness, ok := resolver(start)
	if !ok {
		return
	}

	go func() {
		defer recoverCastPanic("festive lighting")

		if err := hue.RunFestiveLighting(
			ctx,
			hueapp.FestiveLightingParams{
				LightIDs:   lights,
				Brightness: brightness,
				Duration:   timeline.IntroTotal(),
				Day:        start,
			},
		); err != nil {
			log.Printf("Chromecast: festive lighting during board intro: %v", err)
		}
	}()
}

// festiveLightingArmed reports whether the ceremony can start: the Hue
// service and the light resolver are both configured, and the timeline
// carries a calendar intro to light.
func festiveLightingArmed(
	hue *hueapp.HueService,
	resolver func(time.Time) ([]string, int, bool),
	timeline *board.Timeline,
) bool {
	return hue != nil && resolver != nil && TimelineHasCalendarIntro(timeline)
}

func TimelineHasCalendarIntro(timeline *board.Timeline) bool {
	if timeline == nil {
		return false
	}

	for _, step := range timeline.Intro {
		if isCalendarPanel(step.Panel) {
			return true
		}
	}

	return false
}

// isCalendarPanel reports whether a panel renders from a calendar
// payload. It lives in the chromecastapp package so the application
// layer owns this classification rather than depending on the display
// infrastructure package's behavioral helper.
func isCalendarPanel(panel display.Panel) bool {
	switch panel {
	case display.PanelCalendarCountdown,
		display.PanelCalendarGrid,
		display.PanelCalendarReveal,
		display.PanelCalendarContent:
		return true
	default:
		return false
	}
}
