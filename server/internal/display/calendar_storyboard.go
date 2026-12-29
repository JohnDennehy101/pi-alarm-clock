package display

import (
	"fmt"
	"image/color"
	"time"

	"github.com/fogleman/gg"
)

// CalendarScene identifies a storyboard beat of a calendar video clip. The
// same scenes drive both the fallback stills and the frame rendering path.
type CalendarScene int

const (
	// CalendarSceneCountdown ticks per second over the door grid backdrop.
	CalendarSceneCountdownTick CalendarScene = iota
	// CalendarSceneFinalCount shows the full-bleed 10-to-1 numerals.
	CalendarSceneFinalCount
	// CalendarSceneDoorsFocus dims the grid around today's door.
	CalendarSceneDoorsFocus
	// CalendarSceneDoorsOpen swings today's door open over the image.
	CalendarSceneDoorsOpen
	// CalendarSceneSettle lands on the content frame.
	CalendarSceneSettle
)

func (s CalendarScene) String() string {
	switch s {
	case CalendarSceneFinalCount:
		return "final-count"
	case CalendarSceneDoorsFocus:
		return "doors-focus"
	case CalendarSceneDoorsOpen:
		return "doors-open"
	case CalendarSceneSettle:
		return "settle"
	default:
		return "countdown"
	}
}

// calendarDoorRect returns the cell a door occupies in the advent grid.
func calendarDoorRect(day int) (x, y, w, h float64) {
	cellW := (calendarRegionRight - calendarRegionLeft) / calendarDoorsColumns
	cellH := (calendarRegionBottom - calendarRegionTop) / calendarDoorsRows

	x = calendarRegionLeft + float64((day-1)%calendarDoorsColumns)*cellW + 5
	y = calendarRegionTop + float64((day-1)/calendarDoorsColumns)*cellH + 5

	return x, y, cellW - 10, cellH - 10
}

func (r *BoardRenderer) drawCalendarScene(
	dc *gg.Context,
	now time.Time,
	view *CalendarView,
) {
	theme := view.theme()
	r.drawCalendarBackdrop(dc, theme)

	switch view.Scene {
	case CalendarSceneFinalCount:
		r.drawCalendarFinalCount(dc, theme, view)
	case CalendarSceneDoorsFocus:
		r.drawCalendarDoorsFocus(dc, theme, view)
	case CalendarSceneDoorsOpen:
		r.drawCalendarDoorsOpen(dc, theme, view)
	case CalendarSceneSettle:
		r.drawCalendarSettle(dc, theme, view)
	default:
		if view.Reveal != nil {
			r.drawCalendarReveal(dc, theme, view.Reveal)

			return
		}

		r.drawCalendarCountdown(dc, theme, view.Countdown)
	}
}

func (r *BoardRenderer) drawCalendarFinalCount(
	dc *gg.Context,
	theme *CalendarTheme,
	view *CalendarView,
) {
	numeral := 10
	if view.Countdown != nil {
		numeral = view.Countdown.Seconds
	}

	progress := view.Progress
	if progress < 0 {
		progress = 0
	}

	scale := 1.15 - 0.15*easeOutProgress(progress)
	numeralY := (calendarRegionTop+calendarRegionBottom)/2 - 60

	dc.Push()
	dc.ScaleAbout(scale, scale, BoardWidth/2, numeralY)

	dc.SetFontFace(r.face(340))
	dc.SetColor(theme.Accent)
	dc.DrawStringAnchored(
		fmt.Sprintf("%d", numeral),
		BoardWidth/2,
		numeralY,
		0.5,
		0.5,
	)
	dc.Pop()
}

// easeOutProgress eases a scene beat into its resting position.
func easeOutProgress(progress float64) float64 {
	if progress <= 0 {
		return 0
	}

	if progress >= 1 {
		return 1
	}

	return 1 - (1-progress)*(1-progress)
}

func (r *BoardRenderer) drawCalendarDoorsFocus(
	dc *gg.Context,
	theme *CalendarTheme,
	view *CalendarView,
) {
	reveal := view.Reveal
	if reveal == nil {
		return
	}

	r.drawCalendarGrid(dc, theme, &reveal.Grid)

	today := reveal.Grid.Today
	if today <= 0 {
		return
	}

	alpha := 0.15 + 0.5*view.Progress
	drawScrim(dc, alpha)

	x, y, w, h := calendarDoorRect(today)

	glowWidth := w + 12 + 8*view.Progress
	glowHeight := h + 12 + 8*view.Progress

	dc.DrawRoundedRectangle(
		x-(glowWidth-w)/2,
		y-(glowHeight-h)/2,
		glowWidth,
		glowHeight,
		12,
	)
	dc.SetColor(color.RGBA{R: theme.Accent.R, G: theme.Accent.G, B: theme.Accent.B, A: 70})
	dc.Fill()

	dc.DrawRoundedRectangle(x, y, w, h, 10)
	dc.SetLineWidth(3)
	dc.SetColor(theme.Accent)
	dc.Stroke()

	dc.SetFontFace(r.face(44))
	dc.SetColor(theme.Accent)
	dc.DrawStringAnchored(
		fmt.Sprintf("%d", today),
		x+w/2,
		y+h/2,
		0.5,
		0.5,
	)
}

func (r *BoardRenderer) drawCalendarDoorsOpen(
	dc *gg.Context,
	theme *CalendarTheme,
	view *CalendarView,
) {
	reveal := view.Reveal
	if reveal == nil {
		return
	}

	r.drawCalendarGrid(dc, theme, &reveal.Grid)
	drawScrim(dc, 0.45)

	today := reveal.Grid.Today
	if today <= 0 || reveal.Image == nil {
		return
	}

	x, y, w, h := calendarDoorRect(today)
	progress := easeOutProgress(view.Progress)

	drawCoverImage(dc, reveal.Image, drawRect{x, y, w, h})

	edge := x + w*(1-progress)

	dc.DrawRectangle(edge, y, w*progress, h)
	dc.SetColor(color.RGBA{R: 22, G: 25, B: 33, A: 255})
	dc.Fill()

	if progress < 1 {
		dc.DrawRectangle(edge-3, y, 3, h)
		dc.SetColor(color.RGBA{R: theme.Accent.R, G: theme.Accent.G, B: theme.Accent.B, A: 220})
		dc.Fill()
	}

	dc.DrawRoundedRectangle(x, y, w, h, 10)
	dc.SetLineWidth(3)
	dc.SetColor(theme.Accent)
	dc.Stroke()
}

func (r *BoardRenderer) drawCalendarSettle(
	dc *gg.Context,
	theme *CalendarTheme,
	view *CalendarView,
) {
	content := view.Content
	if content == nil && view.Reveal != nil {
		content = &CalendarContent{
			Image:   view.Reveal.Image,
			Title:   view.Reveal.Title,
			Message: view.Reveal.Message,
		}
	}

	if content == nil {
		content = &CalendarContent{}
	}

	r.drawCalendarContentFrame(dc, theme, content)
}
