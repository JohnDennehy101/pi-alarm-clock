package board

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

type viewEntry struct {
	Name     ViewName
	Duration *time.Duration
	Refresh  *time.Duration
}

func (e viewEntry) HasOverrides() bool {
	return e.Duration != nil || e.Refresh != nil
}

func (e viewEntry) Canonical() (viewEntry, error) {
	panel, err := panelForViewName(string(e.Name))
	if err != nil {
		return viewEntry{}, err
	}

	return viewEntry{
		Name:     ViewName(canonicalViewName(panel)),
		Duration: e.Duration,
		Refresh:  e.Refresh,
	}, nil
}

func (e viewEntry) String() string {
	rendered := string(e.Name)

	if e.Duration != nil {
		rendered += ":" + durationString(*e.Duration)
	}

	if e.Refresh != nil {
		rendered += ":" + durationString(*e.Refresh)
	}

	return rendered
}

func parseViewExpression(value string) (viewEntry, error) {
	name, parts, err := splitViewExpression(value)
	if err != nil {
		return viewEntry{}, err
	}

	return parseViewEntryParts(ViewName(name), parts)
}

func splitViewExpression(value string) (string, []string, error) {
	trimmed := strings.TrimSpace(value)
	parts := strings.Split(trimmed, ":")

	if len(parts) > 3 {
		return "", nil, fmt.Errorf(
			"invalid view expression %q: expected view[:duration[:refresh]]",
			value,
		)
	}

	name := strings.TrimSpace(parts[0])
	if name == "" {
		return "", nil, fmt.Errorf("invalid view expression %q: view name is empty", value)
	}

	return name, parts, nil
}

type durationFieldSpec struct {
	field  string
	raw    string
	target **time.Duration
}

func parseViewEntryParts(name ViewName, parts []string) (viewEntry, error) {
	entry := viewEntry{Name: name}
	specs := buildDurationSpecs(parts, &entry)

	for _, spec := range specs {
		if err := assignDurationField(name, spec.field, spec.raw, spec.target); err != nil {
			return viewEntry{}, err
		}
	}

	return entry, nil
}

func buildDurationSpecs(parts []string, entry *viewEntry) []durationFieldSpec {
	specs := make([]durationFieldSpec, 0, 2)

	if len(parts) >= 2 {
		specs = append(specs, durationFieldSpec{
			field:  "duration",
			raw:    parts[1],
			target: &entry.Duration,
		})
	}

	if len(parts) == 3 {
		specs = append(specs, durationFieldSpec{
			field:  "refresh",
			raw:    parts[2],
			target: &entry.Refresh,
		})
	}

	return specs
}

func assignDurationField(
	viewName ViewName,
	fieldName string,
	raw string,
	target **time.Duration,
) error {
	parsed, err := parseEntryDuration(viewName, fieldName, raw)
	if err != nil {
		return err
	}

	*target = &parsed

	return nil
}

func parseEntryDuration(name ViewName, field string, value string) (time.Duration, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return 0, fmt.Errorf("view %s: missing %s", name, field)
	}

	parsed, err := time.ParseDuration(trimmed)
	if err != nil || parsed < time.Second {
		return 0, fmt.Errorf(
			"view %s: invalid %s %q (expected 1s or more, e.g. 30s, 2m)",
			name,
			field,
			value,
		)
	}

	if field == "refresh" && parsed < timelineRefreshFloor {
		return 0, fmt.Errorf(
			"view %s: invalid refresh %q (minimum %s)",
			name,
			value,
			timelineRefreshFloor,
		)
	}

	return parsed, nil
}

func parseStepKind(value string, viewName ViewName) (StepKind, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "frames":
		return StepKindFrames, nil
	case "video":
		return StepKindVideo, nil
	default:
		return StepKindFrames, fmt.Errorf(
			"view %s: unknown kind %q (expected frames or video)",
			viewName,
			value,
		)
	}
}

// viewNamePanels maps every accepted view name (lower-case, trimmed)
// to its panel.
var viewNamePanels = map[string]display.Panel{
	"weather":            display.PanelWeather,
	"bus":                display.PanelBus,
	"schedule":           display.PanelBus,
	"timetable":          display.PanelBus,
	"bus.schedule":       display.PanelBus,
	"bus.timetable":      display.PanelBus,
	"map":                display.PanelBusMap,
	"bus.map":            display.PanelBusMap,
	"progress":           display.PanelBusProgress,
	"bus.progress":       display.PanelBusProgress,
	"track":              display.PanelBusProgress,
	"bus.track":          display.PanelBusProgress,
	"calendar":           display.PanelCalendarGrid,
	"calendar.grid":      display.PanelCalendarGrid,
	"grid":               display.PanelCalendarGrid,
	"calendar.countdown": display.PanelCalendarCountdown,
	"countdown":          display.PanelCalendarCountdown,
	"calendar.reveal":    display.PanelCalendarReveal,
	"reveal":             display.PanelCalendarReveal,
	"calendar.content":   display.PanelCalendarContent,
	"content":            display.PanelCalendarContent,
}

func panelForViewName(name string) (display.Panel, error) {
	panel, ok := viewNamePanels[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return display.PanelWeather, fmt.Errorf("unknown board view %q", name)
	}

	return panel, nil
}

func parseEntryList(expr string) ([]viewEntry, error) {
	parts := strings.Split(expr, ",")
	entries := make([]viewEntry, 0, len(parts))

	for _, part := range parts {
		entry, err := parseViewExpression(part)
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	if len(entries) == 0 {
		return nil, errors.New("view list is empty")
	}

	return entries, nil
}
