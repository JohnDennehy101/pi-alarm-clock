package display

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/fogleman/gg"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/weather"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed fonts/JetBrainsMono-Regular.ttf
var fontData []byte

const (
	BoardWidth  = 1280
	BoardHeight = 720

	hourlySlots = 12
)

// CalendarSource builds a calendar view payload for live panel rendering.
// The app layer supplies it so the media endpoint can serve calendar panels
// without a cast session. calendarID addresses the calendar the payload
// renders; an empty reference renders the no-content state.
type CalendarSource func(ctx context.Context, now time.Time, panel Panel, calendarID string) *CalendarView

// IsCalendarPanel reports whether a panel renders from a calendar payload.
func IsCalendarPanel(panel Panel) bool {
	switch panel {
	case PanelCalendarCountdown, PanelCalendarGrid, PanelCalendarReveal, PanelCalendarContent:
		return true
	default:
		return false
	}
}

// BusSource loads one bus panel's payload for live panel rendering, through
// the same loaders the cast path uses. The app layer supplies it so the
// media endpoint can serve bus panels without a cast session. Only the
// return matching the panel is non-zero; the others stay nil so the panel
// renders its no-data state.
type BusSource func(
	ctx context.Context,
	now time.Time,
	panel Panel,
) (departures []BusDeparture, mapBoard *MapBoard, progress *BusProgress)

// IsBusPanel reports whether a panel renders from a bus payload.
func IsBusPanel(panel Panel) bool {
	switch panel {
	case PanelBus, PanelBusMap, PanelBusProgress:
		return true
	default:
		return false
	}
}

type WeatherService interface {
	Forecast(ctx context.Context) (*weather.Forecast, error)
}

type BoardRenderer struct {
	font     *opentype.Font
	weather  WeatherService
	basemap  BasemapProvider
	calendar CalendarSource
	bus      BusSource
	preview  *PreviewCache
}

type BusDeparture struct {
	Route         string
	Destination   string
	ScheduledTime time.Time
	ExpectedTime  time.Time
	MinutesAway   int
	IsRealtime    bool
}

type Panel int

const (
	PanelWeather Panel = iota
	PanelBus
	PanelBusMap
	PanelBusProgress
	PanelCalendarCountdown
	PanelCalendarGrid
	PanelCalendarReveal
	PanelCalendarContent
)

// panelByAlias maps each accepted panel alias (lowercased and trimmed)
// to its panel.
var panelByAlias = map[string]Panel{
	"":                   PanelWeather,
	"weather":            PanelWeather,
	"bus":                PanelBus,
	"buses":              PanelBus,
	"schedule":           PanelBus,
	"map":                PanelBusMap,
	"bus-map":            PanelBusMap,
	"position":           PanelBusMap,
	"progress":           PanelBusProgress,
	"track":              PanelBusProgress,
	"calendar":           PanelCalendarGrid,
	"grid":               PanelCalendarGrid,
	"calendar.grid":      PanelCalendarGrid,
	"calendar.countdown": PanelCalendarCountdown,
	"countdown":          PanelCalendarCountdown,
	"calendar.reveal":    PanelCalendarReveal,
	"reveal":             PanelCalendarReveal,
	"calendar.content":   PanelCalendarContent,
	"content":            PanelCalendarContent,
}

func ParsePanel(value string) (Panel, error) {
	if panel, ok := panelByAlias[strings.ToLower(strings.TrimSpace(value))]; ok {
		return panel, nil
	}

	return PanelWeather, fmt.Errorf("unknown board panel %q", value)
}

func (p Panel) String() string {
	switch p {
	case PanelBus:
		return "bus"
	case PanelBusMap:
		return "map"
	case PanelBusProgress:
		return "progress"
	case PanelCalendarCountdown:
		return "calendar.countdown"
	case PanelCalendarGrid:
		return "calendar.grid"
	case PanelCalendarReveal:
		return "calendar.reveal"
	case PanelCalendarContent:
		return "calendar.content"
	default:
		return "weather"
	}
}

type BoardView struct {
	Panel      Panel
	Departures []BusDeparture
	Map        *MapBoard
	Progress   *BusProgress
	Calendar   *CalendarView
}

func NewBoardRenderer(
	weatherClient WeatherService,
	basemapProvider BasemapProvider,
) (*BoardRenderer, error) {
	parsed, err := opentype.Parse(fontData)
	if err != nil {
		return nil, fmt.Errorf("parsing board font: %w", err)
	}

	return &BoardRenderer{
		font:    parsed,
		weather: weatherClient,
		basemap: basemapProvider,
	}, nil
}

// SetCalendarSource attaches the app-layer calendar payload builder used by
// the live board endpoint only.
func (r *BoardRenderer) SetCalendarSource(source CalendarSource) {
	r.calendar = source
}

// CalendarViewFor builds a calendar payload for a live panel render,
// addressing the calendar by ID (an empty reference renders the
// no-content state).
func (r *BoardRenderer) CalendarViewFor(
	ctx context.Context,
	now time.Time,
	panel Panel,
	calendarID string,
) *CalendarView {
	if r.calendar == nil || !IsCalendarPanel(panel) {
		return nil
	}

	return r.calendar(ctx, now, panel, calendarID)
}

// SetBusSource attaches the app-layer bus payload loader used by the live
// board endpoint only.
func (r *BoardRenderer) SetBusSource(source BusSource) {
	r.bus = source
}

// SetPreviewCache attaches the cache the live board endpoint serves
// single-panel renders from; without one every request re-renders.
func (r *BoardRenderer) SetPreviewCache(cache *PreviewCache) {
	r.preview = cache
}

// BusViewFor loads the bus payload for a live panel render through the
// attached source. Without one, or for a non-bus panel, it answers zero
// data so the panel renders its no-data state.
func (r *BoardRenderer) BusViewFor(
	ctx context.Context,
	now time.Time,
	panel Panel,
) (departures []BusDeparture, mapBoard *MapBoard, progress *BusProgress) {
	if r.bus == nil || !IsBusPanel(panel) {
		return nil, nil, nil
	}

	return r.bus(ctx, now, panel)
}

func (r *BoardRenderer) face(size float64) font.Face {
	face, err := opentype.NewFace(r.font, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingNone,
	})
	if err != nil {
		return nil
	}

	return face
}

func (r *BoardRenderer) RenderBoard(
	ctx context.Context,
	now time.Time,
	view BoardView,
) ([]byte, error) {
	dc := gg.NewContext(BoardWidth, BoardHeight)

	dc.SetColor(color.RGBA{R: 13, G: 15, B: 20, A: 255})
	dc.Clear()

	if !view.Calendar.fullBleed() {
		r.drawClock(dc, now)
	}

	switch view.Panel {
	case PanelBus:
		r.drawBusDepartures(dc, view.Departures)
	case PanelBusMap:
		r.drawBusMap(ctx, dc, view.Map)
	case PanelBusProgress:
		r.drawBusProgress(dc, now, view.Progress)
	case PanelCalendarCountdown, PanelCalendarGrid, PanelCalendarReveal, PanelCalendarContent:
		r.drawCalendar(dc, now, view.Calendar)
	default:
		r.drawWeatherBoard(ctx, dc, now)
	}

	var buf bytes.Buffer

	if err := dc.EncodePNG(&buf); err != nil {
		return nil, fmt.Errorf("encoding board PNG: %w", err)
	}

	return buf.Bytes(), nil
}

func (r *BoardRenderer) drawWeatherBoard(
	ctx context.Context,
	dc *gg.Context,
	now time.Time,
) {
	if r.weather == nil {
		return
	}

	forecast, err := r.weather.Forecast(ctx)
	if err != nil {
		r.drawWeatherUnavailable(dc, err)
		return
	}

	r.drawCurrent(dc, now, forecast)
	r.drawHourly(dc, now, forecast)
}

func (r *BoardRenderer) drawBusDepartures(
	dc *gg.Context,
	departures []BusDeparture,
) {
	if len(departures) == 0 {
		dc.SetFontFace(r.face(44))
		dc.SetColor(color.RGBA{R: 130, G: 140, B: 155, A: 255})
		dc.DrawStringAnchored(
			"No upcoming departures",
			BoardWidth/2,
			500,
			0.5,
			0.5,
		)

		return
	}

	right := float64(BoardWidth) - 60

	for i, departure := range departures {
		baseline := 404.0 + 64.0*float64(i)

		dc.SetFontFace(r.face(56))
		dc.SetColor(color.RGBA{R: 235, G: 240, B: 245, A: 255})
		dc.DrawString(departure.Route, 60, baseline)

		routeWidth, _ := dc.MeasureString(departure.Route)

		dc.SetFontFace(r.face(36))
		dc.SetColor(color.RGBA{R: 154, G: 164, B: 178, A: 255})
		dc.DrawString(
			truncateToWidth(
				dc,
				departure.Destination,
				right-60-routeWidth-40,
			),
			60+routeWidth+40,
			baseline,
		)

		dc.SetFontFace(r.face(56))

		if departure.IsRealtime {
			dc.SetColor(color.RGBA{R: 96, G: 165, B: 250, A: 255})
		} else {
			dc.SetColor(color.RGBA{R: 235, G: 240, B: 245, A: 255})
		}

		minutesLabel := "due"
		if departure.MinutesAway > 0 {
			minutesLabel = fmt.Sprintf("%d min", departure.MinutesAway)
		}

		minutesWidth, _ := dc.MeasureString(minutesLabel)
		dc.DrawString(minutesLabel, right-minutesWidth, baseline)

		dc.SetFontFace(r.face(30))
		dc.SetColor(color.RGBA{R: 130, G: 140, B: 155, A: 255})
	}
}

func truncateToWidth(dc *gg.Context, text string, maxWidth float64) string {
	if maxWidth <= 0 {
		return text
	}

	width, _ := dc.MeasureString(text)
	if width <= maxWidth {
		return text
	}

	runes := []rune(text)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]

		if w, _ := dc.MeasureString(string(runes) + "…"); w <= maxWidth {
			break
		}
	}

	return string(runes) + "…"
}

func (r *BoardRenderer) drawClock(dc *gg.Context, now time.Time) {
	dc.SetFontFace(r.face(220))
	dc.SetColor(color.RGBA{R: 235, G: 240, B: 245, A: 255})
	dc.DrawString(now.Format("15:04"), 56, 210)

	dc.SetFontFace(r.face(52))
	dc.SetColor(color.RGBA{R: 154, G: 164, B: 178, A: 255})
	dc.DrawString(now.Format("Monday, 2 January"), 60, 268)

	dc.SetColor(color.RGBA{R: 40, G: 46, B: 58, A: 255})
	dc.SetLineWidth(2)
	dc.DrawLine(60, 320, BoardWidth-60, 320)
	dc.Stroke()
}

func (r *BoardRenderer) drawCurrent(
	dc *gg.Context,
	now time.Time,
	forecast *weather.Forecast,
) {
	current := forecast.Current

	dc.SetFontFace(r.face(120))
	dc.SetColor(color.RGBA{R: 235, G: 240, B: 245, A: 255})

	temperature := fmt.Sprintf("%.0f°", current.Temperature)
	dc.DrawString(temperature, 60, 450)

	temperatureWidth, _ := dc.MeasureString(temperature)

	drawWeatherIcon(
		dc,
		current.Code,
		iconSpot{cx: 60 + temperatureWidth + 55, cy: 405, size: 100},
		isNightHour(current.Time.Hour()),
	)

	dc.SetFontFace(r.face(40))
	dc.SetColor(color.RGBA{R: 154, G: 164, B: 178, A: 255})

	details := fmt.Sprintf(
		"%s · Feels like %.0f° · Wind %.0f km/h",
		describeWeather(current.Code),
		current.FeelsLike,
		current.WindSpeed,
	)
	dc.DrawString(details, 60, 496)
}

func (r *BoardRenderer) drawHourly(
	dc *gg.Context,
	now time.Time,
	forecast *weather.Forecast,
) {
	upcoming := upcomingHours(now, forecast.Hourly)
	if len(upcoming) == 0 {
		return
	}

	columnWidth := float64(BoardWidth-120) / float64(len(upcoming))

	for i, hour := range upcoming {
		x := 60 + columnWidth*float64(i) + columnWidth/2

		r.drawHourlyColumn(dc, hour, x, i == 0)
	}
}

// upcomingHours returns the forecast hours from now onward, capped at
// the hourly slot count.
func upcomingHours(now time.Time, hourly []weather.Conditions) []weather.Conditions {
	upcoming := make([]weather.Conditions, 0, hourlySlots)

	for _, hour := range hourly {
		if hour.Time.Before(now.Truncate(time.Hour)) {
			continue
		}

		upcoming = append(upcoming, hour)

		if len(upcoming) == hourlySlots {
			break
		}
	}

	return upcoming
}

// drawHourlyColumn renders one hour column: its label (the first column
// reads "Now"), icon, temperature, and precipitation when present.
func (r *BoardRenderer) drawHourlyColumn(dc *gg.Context, hour weather.Conditions, x float64, first bool) {
	label := hour.Time.Format("3pm")
	if first {
		label = "Now"
	}

	dc.SetFontFace(r.face(34))
	dc.SetColor(color.RGBA{R: 130, G: 140, B: 155, A: 255})
	dc.DrawStringAnchored(label, x, 544, 0.5, 0.5)

	drawWeatherIcon(
		dc,
		hour.Code,
		iconSpot{cx: x, cy: 600, size: 40},
		isNightHour(hour.Time.Hour()),
	)

	dc.SetFontFace(r.face(44))
	dc.SetColor(color.RGBA{R: 235, G: 240, B: 245, A: 255})
	dc.DrawStringAnchored(
		fmt.Sprintf("%.0f°", hour.Temperature),
		x,
		652,
		0.5,
		0.5,
	)

	if hour.Precipitation > 0 {
		dc.SetFontFace(r.face(28))
		dc.SetColor(color.RGBA{R: 96, G: 165, B: 250, A: 255})
		dc.DrawStringAnchored(
			fmt.Sprintf("%d%%", hour.Precipitation),
			x,
			694,
			0.5,
			0.5,
		)
	}
}

func (r *BoardRenderer) drawWeatherUnavailable(
	dc *gg.Context,
	err error,
) {
	dc.SetFontFace(r.face(40))
	dc.SetColor(color.RGBA{R: 130, G: 140, B: 155, A: 255})
	dc.DrawStringAnchored(
		"Weather unavailable",
		BoardWidth/2,
		480,
		0.5,
		0.5,
	)
}

// weatherDescriptions maps WMO weather codes to their board labels.
var weatherDescriptions = map[int]string{
	0:  "Clear",
	1:  "Mainly clear",
	2:  "Partly cloudy",
	3:  "Overcast",
	45: "Fog",
	48: "Fog",
	51: "Drizzle",
	53: "Drizzle",
	55: "Drizzle",
	56: "Freezing drizzle",
	57: "Freezing drizzle",
	61: "Rain",
	63: "Rain",
	65: "Rain",
	66: "Freezing rain",
	67: "Freezing rain",
	71: "Snow",
	73: "Snow",
	75: "Snow",
	77: "Snow grains",
	80: "Showers",
	81: "Showers",
	82: "Showers",
	85: "Snow showers",
	86: "Snow showers",
	95: "Thunderstorm",
	96: "Thunderstorm with hail",
	99: "Thunderstorm with hail",
}

func describeWeather(code int) string {
	if description, ok := weatherDescriptions[code]; ok {
		return description
	}

	return "Unknown"
}
