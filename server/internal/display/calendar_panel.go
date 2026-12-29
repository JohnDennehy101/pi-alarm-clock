package display

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/fogleman/gg"
	xdraw "golang.org/x/image/draw"
)

const (
	calendarRegionTop    = 356.0
	calendarRegionBottom = 706.0
	calendarRegionLeft   = 60.0
	calendarRegionRight  = 1220.0
	calendarDoorsColumns = 6
	calendarDoorsRows    = 4
	calendarMonthColumns = 7

	calendarRevealStages = 4
)

type CalendarGridStyle int

const (
	CalendarGridDoors CalendarGridStyle = iota
	CalendarGridMonth
)

// CalendarThemeStyle selects optional seasonal decoration for calendar
// panels. Plain is the default so non-advent calendars stay neutral.
type CalendarThemeStyle int

const (
	CalendarStylePlain CalendarThemeStyle = iota
	CalendarStyleChristmas
)

func (s CalendarThemeStyle) String() string {
	if s == CalendarStyleChristmas {
		return "christmas"
	}

	return "plain"
}

func ParseCalendarThemeStyle(value string) (CalendarThemeStyle, error) {
	switch value {
	case "", "plain":
		return CalendarStylePlain, nil
	case "christmas":
		return CalendarStyleChristmas, nil
	default:
		return CalendarStylePlain, fmt.Errorf(
			"unknown calendar theme style %q (expected plain or christmas)",
			value,
		)
	}
}

func (s CalendarGridStyle) String() string {
	if s == CalendarGridMonth {
		return "month"
	}

	return "doors"
}

func ParseCalendarGridStyle(value string) (CalendarGridStyle, error) {
	switch value {
	case "", "doors":
		return CalendarGridDoors, nil
	case "month":
		return CalendarGridMonth, nil
	default:
		return CalendarGridDoors, fmt.Errorf(
			"unknown calendar grid style %q (expected doors or month)",
			value,
		)
	}
}

type CalendarTheme struct {
	Accent     color.RGBA
	Background image.Image
	Style      CalendarThemeStyle
}

type CalendarGrid struct {
	Year  int
	Month time.Month
	Today int
	Style CalendarGridStyle
}

type CalendarCountdown struct {
	Grid    CalendarGrid
	Seconds int
}

type CalendarReveal struct {
	Grid    CalendarGrid
	Stage   int
	Image   image.Image
	Title   string
	Message string
}

type CalendarContent struct {
	Image   image.Image
	Title   string
	Message string
}

type CalendarView struct {
	// Scene and Progress drive storyboard rendering; the frames fallback
	// path leaves them zero.
	Scene    CalendarScene
	Progress float64

	// Phase is the decoration clock in seconds: storyboard frames advance
	// it per frame, stills views derive it from the wall clock. It only
	// matters for themed styles (e.g. twinkling christmas lights).
	Phase float64

	Grid      *CalendarGrid
	Countdown *CalendarCountdown
	Reveal    *CalendarReveal
	Content   *CalendarContent
	Theme     *CalendarTheme
}

var calendarDefaultTheme = CalendarTheme{
	Accent: color.RGBA{R: 230, G: 185, B: 60, A: 255},
}

// DefaultCalendarAccent is the gold used by calendar panels when no theme
// resolves for the current date.
func DefaultCalendarAccent() color.RGBA {
	return color.RGBA{R: 230, G: 185, B: 60, A: 255}
}

func (v *CalendarView) theme() *CalendarTheme {
	if v == nil || v.Theme == nil {
		return &calendarDefaultTheme
	}

	return v.Theme
}

// drawRect is an image draw's target rectangle: position and size.
type drawRect struct {
	x, y, w, h float64
}

// empty reports whether the rect has no positive width or height.
func (r drawRect) empty() bool {
	return r.w <= 0 || r.h <= 0
}

// drawableSource reports whether the source dimensions and target rect
// are all positive, so the draw can proceed.
func drawableSource(srcW, srcH float64, rect drawRect) bool {
	return srcW > 0 && srcH > 0 && !rect.empty()
}

func drawCoverImage(dc *gg.Context, img image.Image, rect drawRect) {
	if img == nil {
		return
	}

	bounds := img.Bounds()
	srcW := float64(bounds.Dx())
	srcH := float64(bounds.Dy())

	if !drawableSource(srcW, srcH, rect) {
		return
	}

	scale := rect.w / srcW
	if rect.h/srcH > scale {
		scale = rect.h / srcH
	}

	dstW := int(rect.w + 0.5)
	dstH := int(rect.h + 0.5)

	visibleW := rect.w / scale
	visibleH := rect.h / scale

	srcRect := image.Rect(
		bounds.Min.X+int((srcW-visibleW)/2),
		bounds.Min.Y+int((srcH-visibleH)/2),
		0,
		0,
	)
	srcRect.Max = image.Point{
		X: srcRect.Min.X + int(visibleW+0.5),
		Y: srcRect.Min.Y + int(visibleH+0.5),
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, srcRect, xdraw.Over, nil)

	dc.Push()
	dc.Translate(rect.x, rect.y)
	dc.DrawImage(dst, 0, 0)
	dc.Pop()
}

// drawContainImage scales img to fit entirely inside the rect, centred.
// The area around it keeps whatever was drawn behind (letterboxing).
func drawContainImage(dc *gg.Context, img image.Image, rect drawRect) {
	if img == nil {
		return
	}

	bounds := img.Bounds()
	srcW := float64(bounds.Dx())
	srcH := float64(bounds.Dy())

	if !drawableSource(srcW, srcH, rect) {
		return
	}

	scale := rect.w / srcW
	if rect.h/srcH < scale {
		scale = rect.h / srcH
	}

	dstW := int(srcW*scale + 0.5)
	dstH := int(srcH*scale + 0.5)

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, bounds, xdraw.Over, nil)

	dc.Push()
	dc.Translate(rect.x+(rect.w-float64(dstW))/2, rect.y+(rect.h-float64(dstH))/2)
	dc.DrawImage(dst, 0, 0)
	dc.Pop()
}

func drawScrim(dc *gg.Context, alpha float64) {
	dc.SetColor(color.RGBA{R: 13, G: 15, B: 20, A: uint8(alpha * 255)})
	dc.DrawRectangle(0, 0, BoardWidth, BoardHeight)
	dc.Fill()
}

func (r *BoardRenderer) drawCalendarBackdrop(dc *gg.Context, theme *CalendarTheme) {
	if theme == nil || theme.Background == nil {
		return
	}

	drawCoverImage(dc, theme.Background, drawRect{w: BoardWidth, h: BoardHeight})
}

func (r *BoardRenderer) drawCalendar(
	dc *gg.Context,
	now time.Time,
	view *CalendarView,
) {
	if view == nil {
		return
	}

	theme := view.theme()
	r.drawCalendarBackdrop(dc, theme)

	if view.Scene != CalendarSceneCountdownTick {
		r.drawCalendarScene(dc, now, view)
	} else {
		switch {
		case view.Countdown != nil:
			r.drawCalendarCountdown(dc, theme, view.Countdown)
		case view.Grid != nil:
			r.drawCalendarGrid(dc, theme, view.Grid)
		case view.Reveal != nil:
			r.drawCalendarReveal(dc, theme, view.Reveal)
		case view.Content != nil:
			r.drawCalendarContentView(dc, theme, view.Content)
		}
	}

	r.drawFestiveDecorations(dc, theme, view)
}

// fullBleed reports whether the calendar view fills the whole board, in which
// case RenderBoard skips the clock header.
func (v *CalendarView) fullBleed() bool {
	return v != nil &&
		v.Scene == CalendarSceneCountdownTick &&
		v.Content != nil &&
		v.Content.Image != nil
}

func (r *BoardRenderer) drawCalendarCountdown(
	dc *gg.Context,
	theme *CalendarTheme,
	countdown *CalendarCountdown,
) {
	r.drawCalendarGrid(dc, theme, &countdown.Grid)
	drawScrim(dc, 0.62)

	seconds := countdown.Seconds
	if seconds < 0 {
		seconds = 0
	}

	dc.SetFontFace(r.face(210))
	dc.SetColor(theme.Accent)
	dc.DrawStringAnchored(
		fmt.Sprintf("%d", seconds),
		BoardWidth/2,
		(calendarRegionTop+calendarRegionBottom)/2-56,
		0.5,
		0.5,
	)

	dc.SetFontFace(r.face(44))
	dc.SetColor(color.RGBA{R: 235, G: 240, B: 245, A: 255})
	dc.DrawStringAnchored(
		"seconds until the reveal",
		BoardWidth/2,
		calendarRegionBottom-66,
		0.5,
		0.5,
	)
}

func (r *BoardRenderer) drawCalendarGrid(
	dc *gg.Context,
	theme *CalendarTheme,
	grid *CalendarGrid,
) {
	if grid.Style == CalendarGridMonth {
		r.drawCalendarMonth(dc, theme, grid)
		return
	}

	r.drawCalendarDoors(dc, theme, grid)
}

func (r *BoardRenderer) drawCalendarDoors(
	dc *gg.Context,
	theme *CalendarTheme,
	grid *CalendarGrid,
) {
	days := daysInMonth(grid.Year, grid.Month)
	doors := 24
	if days < doors {
		doors = days
	}

	cellW := (calendarRegionRight - calendarRegionLeft) / calendarDoorsColumns
	cellH := (calendarRegionBottom - calendarRegionTop) / calendarDoorsRows

	for door := 1; door <= doors; door++ {
		x := calendarRegionLeft + float64((door-1)%calendarDoorsColumns)*cellW
		y := calendarRegionTop + float64((door-1)/calendarDoorsColumns)*cellH

		cell := newCalendarDoorCell(
			drawRect{x: x + 5, y: y + 5, w: cellW - 10, h: cellH - 10},
			door,
			grid,
		)

		r.drawCalendarDoorCell(dc, theme, cell)
	}
}

// calendarDoorCell is one advent door cell's draw state: its rect, day
// number, and whether the day is today or already completed.
type calendarDoorCell struct {
	drawRect
	day       int
	isToday   bool
	completed bool
}

// newCalendarDoorCell builds a door cell's draw state from the grid.
func newCalendarDoorCell(rect drawRect, day int, grid *CalendarGrid) calendarDoorCell {
	return calendarDoorCell{
		drawRect:  rect,
		day:       day,
		isToday:   grid.Today == day,
		completed: grid.Today > 0 && day < grid.Today,
	}
}

// doorCellColors resolves a door cell's border and fill from its day
// state and the theme: the plain palette, themed by christmas, then
// overridden for today and completed days.
func doorCellColors(theme *CalendarTheme, isToday, completed bool) (border, fill color.RGBA) {
	border = color.RGBA{R: 62, G: 70, B: 86, A: 255}
	fill = color.RGBA{R: 22, G: 25, B: 33, A: 255}

	if theme.Style == CalendarStyleChristmas {
		border = color.RGBA{R: 61, G: 104, B: 74, A: 255}
		fill = color.RGBA{R: 23, G: 37, B: 28, A: 255}
	}

	if isToday {
		border = theme.Accent
		fill = color.RGBA{R: 38, G: 33, B: 20, A: 255}
	}

	if completed {
		fill = color.RGBA{R: 18, G: 20, B: 27, A: 255}

		if theme.Style == CalendarStyleChristmas {
			fill = color.RGBA{R: 19, G: 28, B: 22, A: 255}
		}
	}

	return border, fill
}

func (r *BoardRenderer) drawCalendarDoorCell(dc *gg.Context, theme *CalendarTheme, cell calendarDoorCell) {
	border, fill := doorCellColors(theme, cell.isToday, cell.completed)

	dc.DrawRoundedRectangle(cell.x, cell.y, cell.w, cell.h, 10)
	dc.SetColor(fill)
	dc.Fill()

	dc.DrawRoundedRectangle(cell.x, cell.y, cell.w, cell.h, 10)
	dc.SetLineWidth(2)
	dc.SetColor(border)
	dc.Stroke()

	if cell.isToday {
		dc.SetFontFace(r.face(40))
		dc.SetColor(theme.Accent)
	} else {
		dc.SetFontFace(r.face(34))
		dc.SetColor(color.RGBA{R: 154, G: 164, B: 178, A: 255})
	}

	dc.DrawStringAnchored(
		fmt.Sprintf("%d", cell.day),
		cell.x+cell.w/2,
		cell.y+cell.h/2,
		0.5,
		0.5,
	)

	if cell.completed {
		r.drawCrossMark(dc, cell.drawRect, theme.Accent)
	}
}

func (r *BoardRenderer) drawCalendarMonth(
	dc *gg.Context,
	theme *CalendarTheme,
	grid *CalendarGrid,
) {
	dc.SetFontFace(r.face(48))
	dc.SetColor(color.RGBA{R: 235, G: 240, B: 245, A: 255})
	dc.DrawStringAnchored(
		fmt.Sprintf("%s %d", grid.Month, grid.Year),
		BoardWidth/2,
		calendarRegionTop+8,
		0.5,
		0,
	)

	days := daysInMonth(grid.Year, grid.Month)
	firstWeekday := int(time.Date(
		grid.Year,
		grid.Month,
		1,
		0,
		0,
		0,
		0,
		time.UTC,
	).Weekday())

	rows := (firstWeekday + days + calendarMonthColumns - 1) / calendarMonthColumns

	rowTop := calendarRegionTop + 64
	rowH := (calendarRegionBottom - rowTop) / float64(rows)

	for day := 1; day <= days; day++ {
		index := firstWeekday + day - 1

		x := calendarRegionLeft + float64(index%calendarMonthColumns)*
			(calendarRegionRight-calendarRegionLeft)/calendarMonthColumns
		y := rowTop + float64(index/calendarMonthColumns)*rowH

		isToday := grid.Today == day
		completed := grid.Today > 0 && day < grid.Today

		textColor := color.RGBA{R: 154, G: 164, B: 178, A: 255}
		if isToday {
			dc.DrawRoundedRectangle(x, y, rowH*1.2, rowH-10, 12)
			dc.SetColor(color.RGBA{R: 38, G: 33, B: 20, A: 255})
			dc.Fill()

			textColor = theme.Accent
		}

		dc.SetFontFace(r.face(38))
		dc.SetColor(textColor)
		dc.DrawStringAnchored(
			fmt.Sprintf("%d", day),
			x+rowH*0.6,
			y+(rowH-10)/2,
			0.5,
			0.5,
		)

		if completed {
			r.drawCrossMark(dc, drawRect{x: x, y: y, w: rowH * 1.2, h: rowH - 10}, theme.Accent)
		}
	}
}

func (r *BoardRenderer) drawCrossMark(dc *gg.Context, rect drawRect, accent color.RGBA) {
	inset := 18.0
	dc.SetLineWidth(6)
	dc.SetColor(accent)

	dc.DrawLine(rect.x+inset, rect.y+inset, rect.x+rect.w-inset, rect.y+rect.h-inset)
	dc.DrawLine(rect.x+rect.w-inset, rect.y+inset, rect.x+inset, rect.y+rect.h-inset)
	dc.Stroke()
}

func (r *BoardRenderer) drawCalendarReveal(
	dc *gg.Context,
	theme *CalendarTheme,
	reveal *CalendarReveal,
) {
	switch reveal.Stage {
	case 0:
		r.drawCalendarGrid(dc, theme, &reveal.Grid)
		dc.SetFontFace(r.face(40))
		dc.SetColor(theme.Accent)
		dc.DrawStringAnchored(
			"today's door",
			BoardWidth/2,
			calendarRegionTop-8,
			0.5,
			1,
		)
	case 1:
		r.drawCalendarGrid(dc, theme, &reveal.Grid)
		drawScrim(dc, 0.55)

		if reveal.Image != nil {
			drawContainImage(
				dc,
				fadeImage(reveal.Image, 0.6),
				drawRect{
					y: calendarRegionTop,
					w: BoardWidth,
					h: calendarRegionBottom - calendarRegionTop,
				},
			)
		}
	default:
		r.drawCalendarContentFrame(
			dc,
			theme,
			&CalendarContent{
				Image:   reveal.Image,
				Title:   reveal.Title,
				Message: reveal.Message,
			},
		)
	}
}

func fadeImage(img image.Image, alpha float64) image.Image {
	bounds := img.Bounds()
	faded := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r32, g32, b32, a32 := img.At(x, y).RGBA()
			faded.Set(
				x,
				y,
				color.RGBA{
					R: uint8(r32 >> 8), // #nosec G115 -- RGBA() returns 16-bit channels; shift yields 0-255
					G: uint8(g32 >> 8), // #nosec G115 -- RGBA() returns 16-bit channels; shift yields 0-255
					B: uint8(b32 >> 8), // #nosec G115 -- RGBA() returns 16-bit channels; shift yields 0-255
					A: uint8(float64(a32>>8) * alpha),
				},
			)
		}
	}

	return faded
}

func (r *BoardRenderer) drawCalendarContentFrame(
	dc *gg.Context,
	theme *CalendarTheme,
	content *CalendarContent,
) {
	if content.Image == nil {
		dc.SetFontFace(r.face(56))
		dc.SetColor(color.RGBA{R: 154, G: 164, B: 178, A: 255})
		dc.DrawStringAnchored(
			"See you in December",
			BoardWidth/2,
			(calendarRegionTop+calendarRegionBottom)/2,
			0.5,
			0.5,
		)

		return
	}

	// Contain-fit so the whole image appears in the clock-framed settle;
	// off-aspect images letterbox against the board background instead of
	// being cropped by the wide region.
	drawContainImage(
		dc,
		content.Image,
		drawRect{
			x: calendarRegionLeft,
			y: calendarRegionTop,
			w: calendarRegionRight - calendarRegionLeft,
			h: calendarRegionBottom - calendarRegionTop,
		},
	)

	dc.DrawRectangle(
		calendarRegionLeft,
		calendarRegionBottom-84,
		calendarRegionRight-calendarRegionLeft,
		84,
	)
	dc.SetColor(color.RGBA{R: 13, G: 15, B: 20, A: 200})
	dc.Fill()

	dc.SetFontFace(r.face(40))
	dc.SetColor(theme.Accent)
	titleWidth, _ := dc.MeasureString(content.Title)
	dc.DrawString(content.Title, calendarRegionLeft+24, calendarRegionBottom-34)

	if content.Message != "" {
		dc.SetFontFace(r.face(32))
		dc.SetColor(color.RGBA{R: 235, G: 240, B: 245, A: 255})
		dc.DrawString(
			truncateToWidth(dc, content.Message, 900),
			calendarRegionLeft+48+titleWidth,
			calendarRegionBottom-34,
		)
	}
}

// drawCalendarContentView renders the calendar.content stills view: the
// day's image fills the whole board with no clock header or caption. Without
// an image it falls back to the themed hold frame (clock still drawn).
func (r *BoardRenderer) drawCalendarContentView(
	dc *gg.Context,
	theme *CalendarTheme,
	content *CalendarContent,
) {
	if content.Image == nil {
		r.drawCalendarContentFrame(dc, theme, content)

		return
	}

	drawCoverImage(dc, content.Image, drawRect{w: BoardWidth, h: BoardHeight})
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
