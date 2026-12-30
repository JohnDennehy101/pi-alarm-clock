package board

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

type BoardSegment struct {
	Panel   display.Panel
	Minutes int
}

type BoardSchedule []BoardSegment

func ParseBoardSchedule(spec string) (BoardSchedule, error) {
	if strings.TrimSpace(spec) == "" {
		spec = boardScheduleDefault
	}

	var schedule BoardSchedule

	for _, entry := range splitScheduleEntries(spec) {
		segments, err := parseScheduleEntry(entry)
		if err != nil {
			return nil, err
		}

		schedule = append(schedule, segments...)
	}

	return schedule, nil
}

func splitScheduleEntries(spec string) []string {
	var entries []string

	depth := 0
	start := 0

	for i, r := range spec {
		switch r {
		case '{':
			depth++
		case '}':
			depth--
		case ',':
			if depth == 0 {
				entries = append(entries, spec[start:i])
				start = i + 1
			}
		}
	}

	if depth != 0 {
		return []string{spec}
	}

	return append(entries, spec[start:])
}

func parseScheduleEntry(entry string) ([]BoardSegment, error) {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return nil, fmt.Errorf("invalid board schedule entry %q", entry)
	}

	if strings.Contains(entry, "{") {
		return parseViewGroupEntry(entry)
	}

	name, minutesValue, found := strings.Cut(entry, ":")
	if !found {
		return nil, fmt.Errorf("invalid board schedule entry %q", entry)
	}

	panel, err := parsePanelName(name)
	if err != nil {
		return nil, err
	}

	minutes, err := parsePositiveMinutes(minutesValue)
	if err != nil {
		return nil, err
	}

	return []BoardSegment{{Panel: panel, Minutes: minutes}}, nil
}

// panelAliases maps every accepted panel name (lower-case, trimmed) to
// its panel. An empty name means weather. It mirrors the name mappings
// the display package's ParsePanel accepts so existing BOARD_SCHEDULE
// values keep working.
var panelAliases = map[string]display.Panel{
	"":                   display.PanelWeather,
	"weather":            display.PanelWeather,
	"bus":                display.PanelBus,
	"buses":              display.PanelBus,
	"schedule":           display.PanelBus,
	"map":                display.PanelBusMap,
	"bus-map":            display.PanelBusMap,
	"position":           display.PanelBusMap,
	"progress":           display.PanelBusProgress,
	"track":              display.PanelBusProgress,
	"calendar":           display.PanelCalendarGrid,
	"grid":               display.PanelCalendarGrid,
	"calendar.grid":      display.PanelCalendarGrid,
	"calendar.countdown": display.PanelCalendarCountdown,
	"countdown":          display.PanelCalendarCountdown,
	"calendar.reveal":    display.PanelCalendarReveal,
	"reveal":             display.PanelCalendarReveal,
	"calendar.content":   display.PanelCalendarContent,
	"content":            display.PanelCalendarContent,
}

// parsePanelName resolves a legacy schedule entry's view name to a
// panel. It lives in the board package so the application layer owns
// its parsing logic rather than depending on the display
// infrastructure package.
func parsePanelName(value string) (display.Panel, error) {
	panel, ok := panelAliases[strings.ToLower(strings.TrimSpace(value))]
	if !ok {
		return display.PanelWeather, fmt.Errorf("unknown board panel %q", value)
	}

	return panel, nil
}

var boardGroupViews = map[string]func(name string) (display.Panel, error){
	"bus":      ParseBusView,
	"calendar": ParseCalendarView,
}

func ParseCalendarView(name string) (display.Panel, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "grid":
		return display.PanelCalendarGrid, nil
	case "countdown":
		return display.PanelCalendarCountdown, nil
	case "reveal":
		return display.PanelCalendarReveal, nil
	case "content":
		return display.PanelCalendarContent, nil
	default:
		return display.PanelWeather, fmt.Errorf("unknown calendar board view %q", name)
	}
}

func parseViewGroupEntry(entry string) ([]BoardSegment, error) {
	open := strings.Index(entry, "{")
	if open < 0 || !strings.HasSuffix(entry, "}") {
		return nil, fmt.Errorf("invalid board schedule entry %q", entry)
	}

	parse, err := parseViewGroupHeader(entry[:open], entry)
	if err != nil {
		return nil, err
	}

	views := strings.TrimSuffix(entry[open+1:], "}")
	var segments []BoardSegment

	for _, view := range splitScheduleEntries(views) {
		seg, err := parseViewGroupView(entry, view, parse)
		if err != nil {
			return nil, err
		}

		segments = append(segments, seg)
	}

	if len(segments) == 0 {
		return nil, fmt.Errorf("empty board view group %q", entry)
	}

	return segments, nil
}

func parseViewGroupHeader(prefix, fullEntry string) (func(string) (display.Panel, error), error) {
	name, remainder, found := strings.Cut(prefix, ":")
	if !found || strings.TrimSpace(remainder) != "" {
		return nil, fmt.Errorf("invalid board schedule entry %q", fullEntry)
	}

	name = strings.TrimSpace(name)
	parse, ok := boardGroupViews[name]
	if !ok {
		return nil, fmt.Errorf(
			"unknown board view group %q (supported: bus, calendar)",
			name,
		)
	}

	return parse, nil
}

func parseViewGroupView(
	entry, view string,
	parse func(string) (display.Panel, error),
) (BoardSegment, error) {
	viewName, minutesValue, found := strings.Cut(view, ":")
	if !found {
		return BoardSegment{}, fmt.Errorf("invalid board schedule entry %q", entry)
	}

	panel, err := parse(viewName)
	if err != nil {
		return BoardSegment{}, err
	}

	minutes, err := parsePositiveMinutes(minutesValue)
	if err != nil {
		return BoardSegment{}, err
	}

	return BoardSegment{
		Panel:   panel,
		Minutes: minutes,
	}, nil
}

func parsePositiveMinutes(raw string) (int, error) {
	minutes, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || minutes < 1 {
		return 0, fmt.Errorf("invalid board schedule duration %q", raw)
	}

	return minutes, nil
}

func ParseBusView(name string) (display.Panel, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "schedule", "timetable":
		return display.PanelBus, nil
	case "map", "position":
		return display.PanelBusMap, nil
	case "progress", "track":
		return display.PanelBusProgress, nil
	default:
		return display.PanelWeather, fmt.Errorf("unknown bus board view %q", name)
	}
}

func (s BoardSchedule) PanelAt(minute int) display.Panel {
	if len(s) == 0 {
		return display.PanelWeather
	}

	total := 0
	for _, segment := range s {
		total += segment.Minutes
	}

	if total > 0 {
		minute %= total
	}

	for _, segment := range s {
		if minute < segment.Minutes {
			return segment.Panel
		}

		minute -= segment.Minutes
	}

	return s[len(s)-1].Panel
}
