package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"gopkg.in/yaml.v3"
)

// CalendarThemeSettings is the JSON projection of one theme entry.
type CalendarThemeSettings struct {
	Name       string   `json:"name"`
	Active     []string `json:"active,omitempty"`
	Background string   `json:"background,omitempty"`
	Accent     string   `json:"accent,omitempty"`
	Style      string   `json:"style,omitempty"`
}

// CalendarConfigSettings is the JSON projection of the calendar config file.
type CalendarConfigSettings struct {
	Themes       map[string]CalendarThemeSettings `json:"themes"`
	Grid         string                           `json:"grid"`
	AdventActive []string                         `json:"adventActive,omitempty"`
	Advent       string                           `json:"adventImages"`
	Entries      []CalendarEntry                  `json:"entries"`
}

// CalendarDayStatus is the resolved content answer for one date.
type CalendarDayStatus struct {
	Date      string `json:"date"`
	Available bool   `json:"available"`
	Title     string `json:"title,omitempty"`
	Image     string `json:"image,omitempty"`
	Message   string `json:"message,omitempty"`
	Pinned    bool   `json:"pinned"`
}

// assignmentFor reports the ledgers assignment for a date, read-only.
func (s *CalendarService) assignmentFor(date string) (string, bool) {
	if len(date) < 4 {
		return "", false
	}

	path := filepath.Join(s.adventDir, date[:4]+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}

	var ledger adventLedger
	if err := json.Unmarshal(data, &ledger); err != nil {
		return "", false
	}

	name, ok := ledger.Assignments[date]

	return name, ok
}

// ConfigSettings returns the current calendar config projection. It
// resolves the config file first so a cold cache still reports the
// configured values, and Entries is always a list, never null: the
// app's first load races the call that would warm the cache.
func (s *CalendarService) ConfigSettings() (*CalendarConfigSettings, error) {
	if _, err := s.resolve(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	config := s.config
	s.mu.Unlock()

	settings := &CalendarConfigSettings{
		Themes:  map[string]CalendarThemeSettings{},
		Grid:    "doors",
		Advent:  "media/images/advent_calendar",
		Entries: []CalendarEntry{},
	}

	if config == nil {
		return settings, nil
	}

	if config.Grid.Style != "" {
		settings.Grid = config.Grid.Style
	}

	if config.Images.Advent != "" {
		settings.Advent = config.Images.Advent
	}

	if len(config.Advent.Active) == 2 {
		settings.AdventActive = config.Advent.Active
	}

	for name, theme := range config.Themes {
		settings.Themes[name] = CalendarThemeSettings{
			Name:       name,
			Active:     theme.Active,
			Background: theme.Background,
			Accent:     theme.Accent,
			Style:      theme.Style,
		}
	}

	settings.Entries = entriesSorted(config.Entries)

	return settings, nil
}

func entriesSorted(entries map[string]calendarEntryConfig) []CalendarEntry {
	dates := make([]string, 0, len(entries))
	for date := range entries {
		dates = append(dates, date)
	}
	sort.Strings(dates)

	out := make([]CalendarEntry, 0, len(entries))
	for _, date := range dates {
		out = append(out, CalendarEntry{
			Date:    date,
			Image:   entries[date].Image,
			Message: entries[date].Message,
		})
	}

	return out
}

// updateConfig loads the raw file (or the defaults), applies the mutator and
// persists canonically. The mtime bump invalidates the runtime cache.
func (s *CalendarService) updateConfig(mutate func(*calendarFile)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file := calendarFile{}
	if s.config != nil {
		file = *s.config
	}

	mutate(&file)

	if err := os.MkdirAll(filepath.Dir(s.configPath), 0o755); err != nil {
		return err
	}

	data, err := yaml.Marshal(&file)
	if err != nil {
		return fmt.Errorf("serializing calendar config: %w", err)
	}

	if err := writeFileAtomic(s.configPath, data, 0o644); err != nil {
		return fmt.Errorf("writing calendar config: %w", err)
	}

	info, err := os.Stat(s.configPath)
	if err == nil {
		s.modTime = info.ModTime()
	}

	resolved, err := buildResolvedCalendar(&file)
	if err != nil {
		return err
	}

	s.config = &file
	s.resolved = resolved

	return nil
}

// SetEntry pins (or re-pins) the entry for a date.
func (s *CalendarService) SetEntry(date, image, message string) error {
	date, err := normalizeDateKey(date)
	if err != nil {
		return err
	}

	if image != "" && filepath.Base(image) != image {
		return fmt.Errorf("entry image %q must be a plain file name", image)
	}

	return s.updateConfig(func(file *calendarFile) {
		if file.Entries == nil {
			file.Entries = map[string]calendarEntryConfig{}
		}

		file.Entries[date] = calendarEntryConfig{Image: image, Message: message}
	})
}

// DeleteEntry unpins the entry for a date; the ledger resumes selection.
func (s *CalendarService) DeleteEntry(date string) error {
	date, err := normalizeDateKey(date)
	if err != nil {
		return err
	}

	return s.updateConfig(func(file *calendarFile) {
		delete(file.Entries, date)
	})
}

// UpdateImagesDir points the advent content at a new image directory.
func (s *CalendarService) UpdateImagesDir(dir string) error {
	return s.updateConfig(func(file *calendarFile) {
		file.Images.Advent = dir
	})
}

// AdventAssignments returns the season ledger readout.
func (s *CalendarService) AdventAssignments(season string) (map[string]string, error) {
	if season == "" {
		season = fmt.Sprintf("%d", time.Now().Year())
	}

	path := filepath.Join(s.adventDir, season+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}

		return nil, err
	}

	var ledger adventLedger
	if err := json.Unmarshal(data, &ledger); err != nil {
		return nil, fmt.Errorf("reading advent ledger for %s: %w", season, err)
	}

	return ledger.Assignments, nil
}

var ledgerOpMu sync.Mutex

// ReassignAdventImage swaps the assignment for a date: the previous image
// returns to the pool and the new one is marked used.
func (s *CalendarService) ReassignAdventImage(date, image string) (string, error) {
	ledgerOpMu.Lock()
	defer ledgerOpMu.Unlock()

	date, err := normalizeDateKey(date)
	if err != nil {
		return "", err
	}

	if filepath.Base(image) != image {
		return "", fmt.Errorf("entry image %q must be a plain file name", image)
	}

	resolved, err := s.resolve()
	if err != nil {
		return "", err
	}

	candidates, err := s.adventCandidates(resolved.AdventDir)
	if err != nil {
		return "", err
	}

	known := map[string]bool{}
	for _, name := range candidates {
		known[name] = true
	}

	if !known[image] {
		return "", fmt.Errorf("image %q is not in the advent image dir", image)
	}

	s.ledgerMu.Lock()
	defer s.ledgerMu.Unlock()

	if err := s.loadLedgerLocked(date[:4]); err != nil {
		return "", err
	}

	previous, hadPrevious := s.ledger.Assignments[date]

	s.ledger.Assignments[date] = image

	used := make([]string, 0, len(s.ledger.Used))
	for _, name := range s.ledger.Used {
		if hadPrevious && name == previous {
			continue
		}

		used = append(used, name)
	}

	used = append(used, image)
	s.ledger.Used = used

	if err := s.saveLedgerLocked(); err != nil {
		return "", err
	}

	return previous, nil
}

// DayStatus resolves what a date would show right now.
func (s *CalendarService) DayStatus(day time.Time) *CalendarDayStatus {
	status := &CalendarDayStatus{
		Date: day.Format("2006-01-02"),
	}

	resolved, err := s.resolve()
	if err != nil {
		return status
	}

	status.Available = day.Month() == time.December && day.Day() <= adventDays

	if !status.Available {
		return status
	}

	status.Title = ordinalDay(day)

	if entry, ok := resolved.Entries[status.Date]; ok {
		status.Pinned = true
		status.Image = entry.Image
		status.Message = entry.Message

		return status
	}

	if image, ok := s.assignmentFor(status.Date); ok {
		status.Image = image
	} else if assigned, err := s.assignAdventImage(resolved.AdventDir, status.Date); err == nil {
		status.Image = assigned
	}

	return status
}

// LiveCalendarView builds the calendar payload for the media server's live
// board endpoint, so calendar panels can be eyeballed without a cast.
func (b *BoardService) LiveCalendarView(
	ctx context.Context,
	now time.Time,
	panel display.Panel,
) *display.CalendarView {
	b.mu.Lock()
	calendar := b.calendar
	b.mu.Unlock()

	if calendar == nil {
		return nil
	}

	switch panel {
	case display.PanelCalendarCountdown:
		return calendar.CountdownView(now, 90*time.Second)
	case display.PanelCalendarReveal:
		return calendar.RevealView(ctx, now, 2)
	case display.PanelCalendarContent:
		return calendar.ContentView(ctx, now)
	default:
		return calendar.GridView(now)
	}
}

// RenderVideoForPanel starts (or returns the cached) clip for one panel at
// the given moment, used by the preview API.
func (b *BoardService) RenderVideoForPanel(
	ctx context.Context,
	panel display.Panel,
	at time.Time,
) (string, error) {
	settings, err := b.viewSettingsForPanel(panel)
	if err != nil {
		return "", err
	}

	timeline := &Timeline{Steps: []TimelineStep{settings}}

	start := at.Truncate(time.Minute)

	return b.boardVideoURLForTimeline(ctx, BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     timeline,
	}, false)
}

// VideoStatusForPanel reports the cache state of one panel's clip.
func (b *BoardService) VideoStatusForPanel(
	panel display.Panel,
	at time.Time,
) (map[string]any, error) {
	settings, err := b.viewSettingsForPanel(panel)
	if err != nil {
		return nil, err
	}

	timeline := &Timeline{Steps: []TimelineStep{settings}}

	start := at.Truncate(time.Minute)

	key, err := b.videoCacheKeyForRequest(context.Background(), timeline, start)
	if err != nil {
		return nil, err
	}

	b.mu.Lock()
	boardsRoot := b.boardsRoot
	baseURL := b.baseURL
	b.mu.Unlock()

	target := filepath.Join(boardsRoot, "videos", key+".mp4")

	status := map[string]any{
		"panel": panel.String(),
		"date":  at.Format("2006-01-02"),
		"url":   videoURL(baseURL, key),
	}

	switch {
	case fileExists(target):
		status["state"] = "ready"
	case fileExists(target + ".tmp"):
		status["state"] = "encoding"
	default:
		status["state"] = "missing"
	}

	return status, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)

	return err == nil && !info.IsDir()
}

// viewSettingsForPanel returns the catalog's current step settings for a
// panel, or its defaults when no catalog is loaded.
func (b *BoardService) viewSettingsForPanel(panel display.Panel) (TimelineStep, error) {
	catalog := b.snapshotCatalog()

	if _, step, err := catalog.lookupViewStep(panel.String()); err == nil {
		step.Panel = panel

		return step, nil
	}

	step := defaultViewSettings(panel)
	step.Panel = panel

	return step, nil
}
