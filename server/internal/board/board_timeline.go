package board

import (
	"errors"
	"path/filepath"
	"strings"
	"time"
)

func OpenBoardTimeline(
	dataDir string,
	legacySpec string,
) (timeline *Timeline, catalog *TimelineCatalog, err error) {
	catalog, err = LoadTimelineCatalog(
		filepath.Join(dataDir, "board-timeline.yml"),
	)
	if err != nil && !errors.Is(err, ErrCatalogAbsent) {
		return nil, nil, err
	}

	if err == nil {
		return resolveLoadedCatalog(catalog)
	}

	// No catalog file: fall back to the legacy spec or the defaults.
	if strings.TrimSpace(legacySpec) != "" {
		return openLegacyTimeline(legacySpec)
	}

	catalog = DefaultTimelineCatalog()
	timeline, err = catalog.Resolve("")

	return timeline, catalog, err
}

func resolveLoadedCatalog(
	catalog *TimelineCatalog,
) (*Timeline, *TimelineCatalog, error) {
	timeline, err := catalog.Resolve("")
	if err != nil {
		return nil, nil, err
	}

	return timeline, catalog, nil
}

func openLegacyTimeline(
	legacySpec string,
) (*Timeline, *TimelineCatalog, error) {
	schedule, err := ParseBoardSchedule(legacySpec)
	if err != nil {
		return nil, nil, err
	}

	return NewTimelineFromLegacySchedule(schedule), DefaultTimelineCatalog(), nil
}

func DefaultTimelineCatalog() *TimelineCatalog {
	catalog := &TimelineCatalog{
		views:   defaultViews(),
		presets: map[string][]viewEntry{},
	}

	for name, entries := range builtinPresets {
		catalog.presets[name] = entriesForNames(entries)
	}

	catalog.order = catalog.presets["default"]

	return catalog
}

func NewTimelineFromLegacySchedule(schedule BoardSchedule) *Timeline {
	timeline := &Timeline{}

	for _, segment := range schedule {
		timeline.Steps = append(timeline.Steps, TimelineStep{
			Panel:    segment.Panel,
			Duration: time.Duration(segment.Minutes) * time.Minute,
			Refresh:  time.Minute,
		})
	}

	return timeline
}
