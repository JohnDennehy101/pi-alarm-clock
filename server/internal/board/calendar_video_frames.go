package board

import (
	"context"
	"fmt"
	"image"
	"log"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// storyboardRender builds per-frame CalendarViews from cached day data and
// renders them as PNGs. The step start is the clip's clock base: frame N
// renders at stepStart + N seconds so the board clock ticks inside the
// video and prewarmed clips show the times the step will actually play.
func (b *BoardService) storyboardRender(
	ctx context.Context,
	plan *videoEncodePlan,
) (func(FrameSpec) ([]byte, error), error) {
	frames := &storyboardFrames{
		renderer:  plan.renderer,
		panel:     plan.slot.Panel,
		stepStart: plan.stepStart,
		grid:      b.calendar.GridData(ctx, plan.calendarID, plan.stepStart),
		theme:     b.calendar.ThemeFor(plan.stepStart),
		day:       b.loadStoryboardDay(ctx, plan),
	}

	return func(spec FrameSpec) ([]byte, error) {
		return frames.render(ctx, spec)
	}, nil
}

// storyboardDay is the day content a storyboard's frames show: the
// day's image, title, and message.
type storyboardDay struct {
	image   image.Image
	title   string
	message string
}

// loadStoryboardDay resolves the day content the frames show. A preview
// resolves transiently and records nothing; a failure is logged and the
// frames render without day content.
func (b *BoardService) loadStoryboardDay(
	ctx context.Context,
	plan *videoEncodePlan,
) storyboardDay {
	var (
		content *calendar.DayContent
		err     error
	)

	if plan.preview {
		content, err = b.calendar.DayContentTransient(ctx, plan.calendarID, plan.stepStart)
	} else {
		content, err = b.calendar.DayContent(ctx, plan.calendarID, plan.stepStart)
	}

	if err != nil {
		log.Printf("Calendar: loading storyboard day content: %v", err)

		return storyboardDay{}
	}

	if content == nil {
		return storyboardDay{}
	}

	return storyboardDay{
		image:   content.Image,
		title:   content.Title,
		message: content.Message,
	}
}

// storyboardFrames renders one clip's frames from cached day data.
type storyboardFrames struct {
	renderer  BoardRenderer
	panel     display.Panel
	stepStart time.Time
	grid      *display.CalendarGrid
	theme     *display.CalendarTheme
	day       storyboardDay
}

// view builds the calendar view for one frame spec.
func (f *storyboardFrames) view(spec FrameSpec) (*display.CalendarView, error) {
	view := &display.CalendarView{Theme: f.theme, Phase: spec.Phase}

	switch spec.Scene {
	case display.CalendarSceneCountdownTick:
		view.Scene = spec.Scene
		view.Countdown = &display.CalendarCountdown{
			Grid:    *f.grid,
			Seconds: spec.Seconds,
		}
	case display.CalendarSceneFinalCount:
		view.Scene = spec.Scene
		view.Progress = spec.Progress
		view.Countdown = &display.CalendarCountdown{Seconds: spec.Seconds}
	case display.CalendarSceneDoorsFocus, display.CalendarSceneDoorsOpen:
		view.Scene = spec.Scene
		view.Progress = spec.Progress
		view.Reveal = &display.CalendarReveal{
			Grid:    *f.grid,
			Image:   f.day.image,
			Title:   f.day.title,
			Message: f.day.message,
		}
	case display.CalendarSceneSettle:
		view.Scene = spec.Scene
		view.Content = &display.CalendarContent{
			Image:   f.day.image,
			Title:   f.day.title,
			Message: f.day.message,
		}
	default:
		return nil, fmt.Errorf("unknown storyboard scene %d", spec.Scene)
	}

	return view, nil
}

// render draws one frame at its clip-elapsed clock.
func (f *storyboardFrames) render(
	ctx context.Context,
	spec FrameSpec,
) ([]byte, error) {
	view, err := f.view(spec)
	if err != nil {
		return nil, err
	}

	frameNow := f.stepStart.Add(time.Duration(spec.Phase * float64(time.Second)))

	return f.renderer.RenderBoard(ctx, frameNow, display.BoardView{
		Panel:    f.panel,
		Calendar: view,
	})
}
