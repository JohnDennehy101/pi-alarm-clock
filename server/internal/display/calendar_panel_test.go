package display

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"testing"
	"time"
)

func renderCalendarBoard(t *testing.T, panel Panel, view *CalendarView) []byte {
	t.Helper()

	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}

	png, err := renderer.RenderBoard(
		context.Background(),
		time.Date(2025, 12, 14, 7, 30, 0, 0, time.UTC),
		BoardView{Panel: panel, Calendar: view},
	)
	if err != nil {
		t.Fatalf("render %s: %v", panel, err)
	}

	if len(png) == 0 || !bytes.HasPrefix(png, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatalf("render %s: not a png", panel)
	}

	return png
}

func TestCalendarPanelsRender(t *testing.T) {
	grid := &CalendarGrid{
		Year:  2025,
		Month: time.December,
		Today: 14,
		Style: CalendarGridDoors,
	}

	solid := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	for y := 0; y < 720; y++ {
		for x := 0; x < 1280; x++ {
			solid.Set(x, y, color.RGBA{R: 40, G: 120, B: 90, A: 255})
		}
	}

	views := []struct {
		panel Panel
		view  *CalendarView
	}{
		{PanelCalendarGrid, &CalendarView{Grid: grid}},
		{PanelCalendarCountdown, &CalendarView{
			Countdown: &CalendarCountdown{Grid: *grid, Seconds: 107},
		}},
		{PanelCalendarReveal, &CalendarView{
			Reveal: &CalendarReveal{Grid: *grid, Stage: 0, Image: solid, Title: "December 14th"},
		}},
		{PanelCalendarReveal, &CalendarView{
			Reveal: &CalendarReveal{Grid: *grid, Stage: 3, Image: solid, Title: "December 14th"},
		}},
		{PanelCalendarContent, &CalendarView{
			Content: &CalendarContent{Image: solid, Title: "December 14th", Message: "mince pies"},
		}},
		{PanelCalendarContent, &CalendarView{
			Content: &CalendarContent{},
		}},
	}

	for _, test := range views {
		png := renderCalendarBoard(t, test.panel, test.view)

		if len(png) < 5000 {
			t.Errorf("panel %s: png suspiciously small (%d bytes)", test.panel, len(png))
		}
	}
}

func TestCalendarMonthGridRender(t *testing.T) {
	grid := &CalendarGrid{
		Year:  2026,
		Month: time.January,
		Today: 14,
		Style: CalendarGridMonth,
	}

	png := renderCalendarBoard(t, PanelCalendarGrid, &CalendarView{Grid: grid})

	if len(png) < 5000 {
		t.Errorf("month grid png suspiciously small (%d bytes)", len(png))
	}
}

func TestParseCalendarGridStyle(t *testing.T) {
	tests := []struct {
		value string
		want  CalendarGridStyle
		err   bool
	}{
		{"", CalendarGridDoors, false},
		{"doors", CalendarGridDoors, false},
		{"month", CalendarGridMonth, false},
		{"spiral", CalendarGridDoors, true},
	}

	for _, test := range tests {
		style, err := ParseCalendarGridStyle(test.value)

		if test.err {
			if err == nil {
				t.Errorf("style %q: expected an error", test.value)
			}

			continue
		}

		if err != nil {
			t.Errorf("style %q: %v", test.value, err)

			continue
		}

		if style != test.want {
			t.Errorf("style %q = %v, want %v", test.value, style, test.want)
		}
	}
}

func TestDaysInMonth(t *testing.T) {
	tests := []struct {
		year  int
		month time.Month
		want  int
	}{
		{2025, time.December, 31},
		{2026, time.February, 28},
		{2028, time.February, 29},
	}

	for _, test := range tests {
		if got := daysInMonth(test.year, test.month); got != test.want {
			t.Errorf("daysInMonth(%d, %s) = %d, want %d", test.year, test.month, got, test.want)
		}
	}
}

func TestParseCalendarThemeStyle(t *testing.T) {
	tests := []struct {
		value string
		want  CalendarThemeStyle
		err   bool
	}{
		{"", CalendarStylePlain, false},
		{"plain", CalendarStylePlain, false},
		{"christmas", CalendarStyleChristmas, false},
		{"halloween", CalendarStylePlain, true},
	}

	for _, test := range tests {
		style, err := ParseCalendarThemeStyle(test.value)

		if test.err {
			if err == nil {
				t.Errorf("style %q: expected an error", test.value)
			}

			continue
		}

		if err != nil {
			t.Errorf("style %q: %v", test.value, err)

			continue
		}

		if style != test.want {
			t.Errorf("style %q = %v, want %v", test.value, style, test.want)
		}
	}
}

func christmasCountdownView(seconds int, phase float64) *CalendarView {
	return &CalendarView{
		Countdown: &CalendarCountdown{
			Grid: CalendarGrid{
				Year:  2025,
				Month: time.December,
				Today: 14,
				Style: CalendarGridDoors,
			},
			Seconds: seconds,
		},
		Theme: &CalendarTheme{
			Accent: DefaultCalendarAccent(),
			Style:  CalendarStyleChristmas,
		},
		Phase: phase,
	}
}

func TestChristmasStyleDecoratesCountdown(t *testing.T) {
	plain := renderCalendarBoard(t, PanelCalendarCountdown, &CalendarView{
		Countdown: &CalendarCountdown{
			Grid: CalendarGrid{
				Year:  2025,
				Month: time.December,
				Today: 14,
				Style: CalendarGridDoors,
			},
			Seconds: 42,
		},
	})

	christmas := renderCalendarBoard(t, PanelCalendarCountdown, christmasCountdownView(42, 3))

	if bytes.Equal(plain, christmas) {
		t.Fatal("christmas style rendered identically to the plain style")
	}

	later := renderCalendarBoard(t, PanelCalendarCountdown, christmasCountdownView(42, 4.2))

	if bytes.Equal(christmas, later) {
		t.Fatal("decorations did not animate between phases")
	}
}

func TestChristmasStyleSkipsFullScreenContent(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1280, 720))

	view := func(phase float64) *CalendarView {
		return &CalendarView{
			Content: &CalendarContent{Image: img},
			Theme: &CalendarTheme{
				Accent: DefaultCalendarAccent(),
				Style:  CalendarStyleChristmas,
			},
			Phase: phase,
		}
	}

	early := renderCalendarBoard(t, PanelCalendarContent, view(1))
	later := renderCalendarBoard(t, PanelCalendarContent, view(60))

	if !bytes.Equal(early, later) {
		t.Fatal("full-screen content view picked up themed decorations")
	}
}
