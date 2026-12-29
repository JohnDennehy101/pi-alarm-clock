package display

import (
	"math"

	"github.com/fogleman/gg"
)

const (
	iconSun    = "#F5B841"
	iconMoon   = "#CBD5E1"
	iconCloud  = "#94A3B8"
	iconPrecip = "#60A5FA"
	iconSnow   = "#E5EAF2"
	iconBolt   = "#FCD34D"

	boardBackgroundHex = "#0D0F14"
)

type weatherKind int

const (
	kindClear weatherKind = iota
	kindPartly
	kindCloudy
	kindFog
	kindRain
	kindSnow
	kindThunder
)

func kindForCode(code int) weatherKind {
	switch code {
	case 0, 1:
		return kindClear
	case 2:
		return kindPartly
	case 3:
		return kindCloudy
	case 45, 48:
		return kindFog
	case 51, 53, 55, 56, 57,
		61, 63, 65, 66, 67,
		80, 81, 82:
		return kindRain
	case 71, 73, 75, 77, 85, 86:
		return kindSnow
	case 95, 96, 99:
		return kindThunder
	default:
		return kindCloudy
	}
}

func isNightHour(hour int) bool {
	return hour >= 20 || hour < 6
}

// iconSpot is a weather icon's geometry: centre point and size.
type iconSpot struct {
	cx, cy, size float64
}

// iconPart is one drawing step of a weather icon: which primitive to
// draw, where relative to the icon centre (in size units), and at what
// size multiplier.
type iconPart struct {
	draw  func(dc *gg.Context, cx, cy, size float64)
	dx    float64
	dy    float64
	scale float64
}

// iconParts lists the drawing steps per weather kind; kindClear is
// handled separately because it depends on night.
var iconParts = map[weatherKind][]iconPart{
	kindPartly: {
		{draw: drawSun, dx: 0.16, dy: -0.16, scale: 0.5},
		{draw: drawCloud, dx: -0.08, dy: 0.10, scale: 1},
	},
	kindCloudy: {
		{draw: drawCloud, scale: 1},
	},
	kindFog: {
		{draw: drawCloud, dy: -0.16, scale: 0.8},
		{draw: drawFogLines, dy: 0.22, scale: 1},
	},
	kindRain: {
		{draw: drawCloud, dy: -0.16, scale: 0.85},
		{draw: drawRainDrops, dy: 0.24, scale: 1},
	},
	kindSnow: {
		{draw: drawCloud, dy: -0.16, scale: 0.85},
		{draw: drawSnowFlakes, dy: 0.24, scale: 1},
	},
	kindThunder: {
		{draw: drawCloud, dy: -0.20, scale: 0.85},
		{draw: drawBolt, dy: 0.16, scale: 1},
	},
}

func drawWeatherIcon(dc *gg.Context, code int, spot iconSpot, night bool) {
	kind := kindForCode(code)

	if kind == kindClear {
		if night {
			drawMoon(dc, spot.cx, spot.cy, spot.size)
		} else {
			drawSun(dc, spot.cx, spot.cy, spot.size)
		}

		return
	}

	for _, part := range iconParts[kind] {
		part.draw(
			dc,
			spot.cx+part.dx*spot.size,
			spot.cy+part.dy*spot.size,
			spot.size*part.scale,
		)
	}
}

func drawSun(dc *gg.Context, cx, cy, size float64) {
	dc.SetHexColor(iconSun)

	radius := size * 0.2

	for i := 0; i < 8; i++ {
		angle := float64(i) * (2 * math.Pi / 8)
		x1 := cx + 0.34*size*math.Cos(angle)
		y1 := cy + 0.34*size*math.Sin(angle)
		x2 := cx + 0.48*size*math.Cos(angle)
		y2 := cy + 0.48*size*math.Sin(angle)

		dc.SetLineWidth(size * 0.05)
		dc.DrawLine(x1, y1, x2, y2)
		dc.Stroke()
	}

	dc.DrawCircle(cx, cy, radius)
	dc.Fill()
}

func drawMoon(dc *gg.Context, cx, cy, size float64) {
	dc.SetHexColor(iconMoon)
	dc.DrawCircle(cx, cy, size*0.28)
	dc.Fill()

	dc.SetHexColor(boardBackgroundHex)
	dc.DrawCircle(cx+size*0.12, cy-size*0.06, size*0.25)
	dc.Fill()
}

func drawCloud(dc *gg.Context, cx, cy, size float64) {
	dc.SetHexColor(iconCloud)

	dc.DrawCircle(cx-size*0.22, cy, size*0.18)
	dc.Fill()

	dc.DrawCircle(cx+size*0.12, cy-size*0.10, size*0.22)
	dc.Fill()

	dc.DrawCircle(cx+size*0.26, cy, size*0.15)
	dc.Fill()

	dc.DrawRoundedRectangle(
		cx-size*0.38,
		cy-size*0.02,
		size*0.76,
		size*0.20,
		size*0.10,
	)
	dc.Fill()
}

func drawRainDrops(dc *gg.Context, cx, cy, size float64) {
	dc.SetHexColor(iconPrecip)

	offsets := [3][2]float64{
		{-0.24, 0.02},
		{0.00, -0.06},
		{0.24, 0.04},
	}

	for _, offset := range offsets {
		dc.DrawCircle(
			cx+offset[0]*size,
			cy+offset[1]*size,
			size*0.06,
		)
		dc.Fill()
	}
}

func drawSnowFlakes(dc *gg.Context, cx, cy, size float64) {
	dc.SetHexColor(iconSnow)
	dc.SetLineWidth(size * 0.025)

	centres := [3][2]float64{
		{-0.24, 0.0},
		{0.0, 0.08},
		{0.24, 0.0},
	}

	for _, centre := range centres {
		fx := cx + centre[0]*size
		fy := cy + centre[1]*size
		radius := size * 0.075

		for i := 0; i < 3; i++ {
			angle := float64(i) * (math.Pi / 3)
			x1 := fx - radius*math.Cos(angle)
			y1 := fy - radius*math.Sin(angle)
			x2 := fx + radius*math.Cos(angle)
			y2 := fy + radius*math.Sin(angle)

			dc.DrawLine(x1, y1, x2, y2)
		}

		dc.Stroke()
	}
}

func drawBolt(dc *gg.Context, cx, cy, size float64) {
	dc.SetHexColor(iconBolt)

	top := cy - size*0.10
	mid := cy + size*0.04
	bottom := cy + size*0.30

	halfWidth := size * 0.16

	dc.MoveTo(cx-halfWidth, top)
	dc.LineTo(cx+halfWidth*0.4, top)
	dc.LineTo(cx+halfWidth*0.1, mid)
	dc.LineTo(cx+halfWidth, mid)
	dc.LineTo(cx-halfWidth*0.2, bottom)
	dc.LineTo(cx-halfWidth*0.05, mid+size*0.04)
	dc.LineTo(cx-halfWidth, mid+size*0.04)
	dc.ClosePath()
	dc.Fill()
}

func drawFogLines(dc *gg.Context, cx, cy, size float64) {
	dc.SetHexColor(iconCloud)
	dc.SetLineWidth(size * 0.045)

	lines := [3][2]float64{
		{-0.32, 0.0},
		{0.0, 0.14},
		{0.32, 0.0},
	}

	for _, line := range lines {
		y := cy + line[1]*size
		dc.DrawLine(cx+line[0]*size-size*0.12, y, cx+line[0]*size+size*0.12, y)
		dc.Stroke()
	}
}
