package display

import (
	"image/color"
	"math"

	"github.com/fogleman/gg"
)

// Festive decorations for themed calendar styles. Everything here is
// deterministic: flake and bulb positions derive from their index, and the
// only time input is the view's Phase, so storyboard frames and fallback
// stills animate identically and encodes stay reproducible.

const (
	festiveLightsY    = 334.0
	festiveLightsSag  = 22.0
	festiveLightsSpan = 28

	// festiveSnowFlakes is deliberately modest: snowfall is whole-frame
	// motion, so every flake multiplies the x264 cost of animated video
	// frames on the Pi. Fewer, larger flakes read the same at TV distance.
	festiveSnowFlakes   = 48
	festiveLightsPhases = 5
)

var festiveBulbColours = [festiveLightsPhases]color.RGBA{
	{R: 214, G: 69, B: 69, A: 255},   // red
	{R: 230, G: 185, B: 60, A: 255},  // gold
	{R: 63, G: 160, B: 96, A: 255},   // green
	{R: 74, G: 144, B: 217, A: 255},  // blue
	{R: 242, G: 237, B: 225, A: 255}, // warm white
}

// drawFestiveDecorations overlays the active theme style's decorations. The
// full-bleed content view is skipped: the day's image is the whole show.
func (r *BoardRenderer) drawFestiveDecorations(
	dc *gg.Context,
	theme *CalendarTheme,
	view *CalendarView,
) {
	if theme == nil || theme.Style != CalendarStyleChristmas || view.fullBleed() {
		return
	}

	drawFestiveLights(dc, view.Phase)
	drawFestiveSnow(dc, view.Phase)
}

// drawFestiveLights drapes a sagging strand of twinkling bulbs between the
// clock divider and the top of the calendar region.
func drawFestiveLights(dc *gg.Context, phase float64) {
	left := calendarRegionLeft
	right := calendarRegionRight

	// Wire: a simple sag sampled as a polyline.
	dc.MoveTo(left, festiveLightsY)

	for step := 1; step <= festiveLightsSpan; step++ {
		t := float64(step) / float64(festiveLightsSpan)
		dc.LineTo(
			left+(right-left)*t,
			festiveLightsY+festiveLightsSag*math.Sin(math.Pi*t),
		)
	}

	dc.SetLineWidth(2)
	dc.SetColor(color.RGBA{R: 58, G: 66, B: 50, A: 255})
	dc.Stroke()

	// Bulbs hang below the wire, twinkling out of phase with each other.
	for step := 2; step < festiveLightsSpan; step += 2 {
		t := float64(step) / float64(festiveLightsSpan)

		x := left + (right-left)*t
		y := festiveLightsY + festiveLightsSag*math.Sin(math.Pi*t) + 8

		twinkle := 0.45 + 0.55*(0.5+0.5*math.Sin(phase*2.2+float64(step)*1.7))
		bulb := festiveBulbColours[step/festiveLightsPhases%festiveLightsPhases]

		dc.DrawCircle(x, y, 10)
		dc.SetColor(color.RGBA{R: bulb.R, G: bulb.G, B: bulb.B, A: uint8(38 * twinkle)})
		dc.Fill()

		dc.DrawCircle(x, y, 4.5)
		dc.SetColor(color.RGBA{R: bulb.R, G: bulb.G, B: bulb.B, A: uint8(90 + 165*twinkle)})
		dc.Fill()
	}
}

// drawFestiveSnow drifts flakes down the whole board. Flake positions wrap,
// so the fall loops for as long as the clip runs.
func drawFestiveSnow(dc *gg.Context, phase float64) {
	for i := range festiveSnowFlakes {
		x := festiveJitter(i, 12.9898) * BoardWidth
		base := festiveJitter(i, 78.233) * BoardHeight
		speed := 14 + festiveJitter(i, 37.719)*30
		size := 1.4 + festiveJitter(i, 53.171)*2.2
		alpha := 70 + festiveJitter(i, 94.331)*110

		y := math.Mod(base+phase*speed, BoardHeight)

		dc.DrawCircle(x, y, size)
		dc.SetColor(color.RGBA{R: 255, G: 255, B: 255, A: uint8(alpha)})
		dc.Fill()
	}
}

// festiveJitter is a deterministic pseudo-random value in [0,1) from a flake
// index, so every render of the same frame is identical.
func festiveJitter(index int, salt float64) float64 {
	value := math.Sin(float64(index+1)*salt) * 43758.5453

	return value - math.Floor(value)
}
