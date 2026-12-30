package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// builtinBoardPresets mirrors app.builtinPresets and is seeded into the
// table once, by migration 000009; the two lists must stay in step.
var builtinBoardPresets = map[string]string{
	"default":      "weather,bus.map,bus.schedule,bus.progress",
	"interleaved":  "weather,bus.map,weather,bus.schedule,weather,bus.progress",
	"bus-focus":    "bus.map,bus.schedule,bus.progress,weather",
	"advent":       "weather,bus.schedule,calendar.grid,calendar.content",
	"advent-intro": "calendar.countdown,calendar.reveal,calendar.content",
}

type filePreset struct {
	name        string
	composition string
}

// viewName is a view identifier inside a preset composition ("weather",
// "bus.map"). Typing it keeps view names distinct from preset names,
// raw setting values, and other strings flowing through the preset
// import. It mirrors board.ViewName, which this package cannot import:
// board already imports database.
type viewName string

// importBoardPresets seeds the built-in presets, imports the timeline
// YAML's presets (a file preset wins over a same-named built-in), and
// backfills alarm references. It runs after every migration and is a
// no-op once the table holds rows, so a failed import (an unreadable or
// malformed timeline file) leaves the table empty and retries on the
// next start instead of persisting a half-migrated state.
func importBoardPresets(ctx context.Context, db *sql.DB, timelinePath string) error {
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM board_presets`).Scan(&count); err != nil {
		return fmt.Errorf("counting board presets: %w", err)
	}

	if count > 0 {
		return nil
	}

	filePresets, err := loadTimelineFilePresets(timelinePath)
	if err != nil {
		return err
	}

	return storeBoardPresets(ctx, db, filePresets)
}

func storeBoardPresets(ctx context.Context, db *sql.DB, filePresets []filePreset) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning board preset import: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := seedBuiltinBoardPresets(ctx, tx); err != nil {
		return err
	}

	if err := upsertFileBoardPresets(ctx, tx, filePresets); err != nil {
		return err
	}

	if err := backfillAlarmPresetRefs(ctx, tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing board preset import: %w", err)
	}

	return nil
}

// seedBuiltinBoardPresets inserts the built-in presets in sorted name
// order; the file presets upsert over any same-named built-in after.
func seedBuiltinBoardPresets(ctx context.Context, tx *sql.Tx) error {
	names := make([]string, 0, len(builtinBoardPresets))
	for name := range builtinBoardPresets {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO board_presets (name, composition, built_in)
			 VALUES (?, ?, 1)`,
			name,
			builtinBoardPresets[name],
		); err != nil {
			return fmt.Errorf("seeding built-in preset %q: %w", name, err)
		}
	}

	return nil
}

// upsertFileBoardPresets imports the timeline file's presets: a file
// preset replaces a same-named built-in's composition; the built-in
// flag stays with the name.
func upsertFileBoardPresets(ctx context.Context, tx *sql.Tx, filePresets []filePreset) error {
	for _, preset := range filePresets {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO board_presets (name, composition, built_in)
			 VALUES (?, ?, ?)
			 ON CONFLICT(name) DO UPDATE SET composition = excluded.composition`,
			preset.name,
			preset.composition,
			isBuiltinBoardPreset(preset.name),
		); err != nil {
			return fmt.Errorf("importing preset %q: %w", preset.name, err)
		}
	}

	return nil
}

// backfillAlarmPresetRefs moves stored expressions that exactly match a
// preset name to the reference column: they resolved to that preset
// before this migration, so the move preserves cast behavior.
func backfillAlarmPresetRefs(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE alarms
		    SET board_timeline_preset = board_timeline,
		        board_timeline = ''
		  WHERE board_timeline <> ''
		    AND board_timeline IN (SELECT name FROM board_presets)`,
	); err != nil {
		return fmt.Errorf("backfilling alarm preset references: %w", err)
	}

	return nil
}

func isBuiltinBoardPreset(name string) bool {
	_, ok := builtinBoardPresets[name]
	return ok
}

type timelinePresetFile struct {
	Presets map[string]yaml.Node `yaml:"presets"`
}

// loadTimelineFilePresets reads the timeline YAML's presets section and
// renders each preset as a timeline expression: comma-joined
// view[:duration[:refresh]] entries. A missing file contributes nothing.
func loadTimelineFilePresets(path string) ([]filePreset, error) {
	file, err := readTimelinePresetFile(path)
	if errors.Is(err, errTimelineFileAbsent) {
		// A missing file contributes no presets.
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return renderFilePresets(file)
}

// errTimelineFileAbsent signals that no board-timeline.yml exists at
// the configured path, so there are no file presets to import.
var errTimelineFileAbsent = errors.New("timeline preset file absent")

// readTimelinePresetFile reads and parses the timeline YAML, returning
// errTimelineFileAbsent when the file does not exist.
func readTimelinePresetFile(path string) (*timelinePresetFile, error) {
	// #nosec G304 -- path is the configured data dir joined with the
	// fixed preset filename.
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errTimelineFileAbsent
		}

		return nil, fmt.Errorf("reading board timeline: %w", err)
	}

	var file timelinePresetFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing board timeline: %w", err)
	}

	return &file, nil
}

// renderFilePresets renders each parsed preset as a timeline expression
// in sorted name order.
func renderFilePresets(file *timelinePresetFile) ([]filePreset, error) {
	names := make([]string, 0, len(file.Presets))
	for name := range file.Presets {
		names = append(names, name)
	}
	sort.Strings(names)

	presets := make([]filePreset, 0, len(names))
	for _, name := range names {
		node := file.Presets[name]

		composition, err := presetComposition(name, &node)
		if err != nil {
			return nil, err
		}

		presets = append(presets, filePreset{name: name, composition: composition})
	}

	return presets, nil
}

func presetComposition(name string, node *yaml.Node) (string, error) {
	if node.Kind != yaml.SequenceNode {
		return "", fmt.Errorf("preset %q: expected a list of view entries", name)
	}

	var entries []string
	for _, item := range node.Content {
		entry, err := presetEntryComposition(item)
		if err != nil {
			return "", fmt.Errorf("preset %q: %w", name, err)
		}

		entries = append(entries, entry...)
	}

	if len(entries) == 0 {
		return "", fmt.Errorf("preset %q: view list is empty", name)
	}

	return strings.Join(entries, ","), nil
}

// presetEntryComposition renders one YAML view-entry item into one or
// more expression entries, mirroring the shapes the timeline loader
// accepts: a plain view name, a grouped name (bus: map), and duration or
// refresh settings under a view or a group.
func presetEntryComposition(item *yaml.Node) ([]string, error) {
	switch item.Kind {
	case yaml.ScalarNode:
		name, err := scalarEntryValue("view name", item)
		if err != nil {
			return nil, err
		}

		// The loader only accepts bare view names as scalar entries;
		// timing on a scalar would decode as part of the view name.
		if strings.Contains(name, ":") {
			return nil, fmt.Errorf("view %q: expected a view name", name)
		}

		return []string{name}, nil

	case yaml.MappingNode:
		if len(item.Content) != 2 {
			return nil, fmt.Errorf("expected a single view entry, got %d", len(item.Content)/2)
		}

		name, err := scalarEntryValue("view name", item.Content[0])
		if err != nil {
			return nil, err
		}

		return presetEntryFromMapping(viewName(name), item.Content[1])

	default:
		return nil, errors.New(
			"expected a view name, a view with duration/refresh settings, or a group: view entry",
		)
	}
}

func presetEntryFromMapping(name viewName, value *yaml.Node) ([]string, error) {
	switch value.Kind {
	case yaml.ScalarNode:
		return presetScalarEntry(name, value)

	case yaml.MappingNode:
		return presetMappingEntry(name, value)

	default:
		return nil, fmt.Errorf(
			"view %q: expected a view name, group view, or duration/refresh settings",
			name,
		)
	}
}

// presetScalarEntry renders a scalar under a grouped name as the view
// itself: bus: map.
func presetScalarEntry(name viewName, value *yaml.Node) ([]string, error) {
	leaf, err := scalarEntryValue("view name", value)
	if err != nil {
		return nil, err
	}

	return []string{string(name) + "." + leaf}, nil
}

// presetMappingEntry renders a mapping under a grouped name: timing
// settings produce one entry, anything else is a view group.
func presetMappingEntry(name viewName, value *yaml.Node) ([]string, error) {
	if isTimingSettingsMapping(value) {
		entry, err := settingsEntry(name, value)
		if err != nil {
			return nil, err
		}

		return []string{entry}, nil
	}

	return presetGroupEntries(name, value)
}

// presetGroupEntries renders a group mapping (bus: {map: ..., schedule: ...})
// into one entry per leaf.
func presetGroupEntries(group viewName, node *yaml.Node) ([]string, error) {
	var entries []string

	for i := 0; i+1 < len(node.Content); i += 2 {
		leaf, err := scalarEntryValue("view name", node.Content[i])
		if err != nil {
			return nil, err
		}

		entry, err := presetGroupLeaf(viewName(string(group)+"."+leaf), node.Content[i+1])
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("view %q: group is empty", group)
	}

	return entries, nil
}

// presetGroupLeaf renders one leaf under a group: a scalar is the view's
// duration shorthand (bus: {map: 30s}), a mapping carries duration and/or
// refresh settings.
func presetGroupLeaf(name viewName, node *yaml.Node) (string, error) {
	switch node.Kind {
	case yaml.ScalarNode:
		raw, err := scalarEntryValue("duration", node)
		if err != nil {
			return "", err
		}

		duration, err := parseEntryDuration(name, raw)
		if err != nil {
			return "", err
		}

		return string(name) + ":" + renderDuration(duration), nil

	case yaml.MappingNode:
		if !isTimingSettingsMapping(node) {
			return "", fmt.Errorf("view %q: expected duration and/or refresh settings", name)
		}

		return settingsEntry(name, node)

	default:
		return "", fmt.Errorf(
			"view %q: expected a view name, duration or duration/refresh settings",
			name,
		)
	}
}

// isTimingSettingsMapping reports whether a mapping holds only view
// timing keys, mirroring the timeline loader's settings detection.
func isTimingSettingsMapping(node *yaml.Node) bool {
	if node.Kind != yaml.MappingNode {
		return false
	}

	for i := 0; i < len(node.Content); i += 2 {
		switch strings.TrimSpace(node.Content[i].Value) {
		case "duration", "refresh", "kind":
		default:
			return false
		}
	}

	return true
}

// settingsEntry renders view timing settings as an expression entry
// (view[:duration[:refresh]]).
func settingsEntry(name viewName, node *yaml.Node) (string, error) {
	var settings timingSettings

	for i := 0; i+1 < len(node.Content); i += 2 {
		key := strings.TrimSpace(node.Content[i].Value)
		raw := strings.TrimSpace(node.Content[i+1].Value)

		if err := settings.set(key, name, raw); err != nil {
			return "", err
		}
	}

	return settings.entry(name)
}

// timingSettings collects a view entry's duration and refresh settings
// while its settings mapping is walked.
type timingSettings struct {
	duration *time.Duration
	refresh  *time.Duration
}

// set applies one settings mapping pair: duration and refresh parse as
// durations, kind is ignored, anything else is rejected.
func (s *timingSettings) set(key string, name viewName, raw string) error {
	var target **time.Duration

	switch key {
	case "duration":
		target = &s.duration
	case "refresh":
		target = &s.refresh
	case "kind":
		// Preset compositions carry no kind; the timeline loader
		// ignores it on preset entries too.
		return nil
	default:
		return fmt.Errorf("view %q: unknown setting %q", name, key)
	}

	parsed, err := parseEntryDuration(name, raw)
	if err != nil {
		return err
	}

	*target = &parsed

	return nil
}

// entry renders the collected settings as an expression entry
// (view[:duration[:refresh]]).
func (s *timingSettings) entry(name viewName) (string, error) {
	if s.duration == nil && s.refresh == nil {
		return "", fmt.Errorf("view %q: expected duration and/or refresh settings", name)
	}

	entry := string(name)
	if s.duration != nil {
		entry += ":" + renderDuration(*s.duration)
	}
	if s.refresh != nil {
		entry += ":" + renderDuration(*s.refresh)
	}

	return entry, nil
}

func scalarEntryValue(what string, node *yaml.Node) (string, error) {
	if node.Kind != yaml.ScalarNode || node.Tag == "!!null" {
		return "", fmt.Errorf("expected %s", what)
	}

	value := strings.TrimSpace(node.Value)
	if value == "" {
		return "", fmt.Errorf("expected %s", what)
	}

	return value, nil
}

func parseEntryDuration(name viewName, raw string) (time.Duration, error) {
	parsed, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || parsed < time.Second {
		return 0, fmt.Errorf(
			"view %s: invalid duration %q (expected 1s or more)",
			name,
			raw,
		)
	}

	return parsed, nil
}

// renderDuration renders a duration the way the timeline serializer does:
// whole minutes as "Nm", anything else as "Ns".
func renderDuration(d time.Duration) string {
	if d%time.Minute == 0 {
		return fmt.Sprintf("%dm", d/time.Minute)
	}

	return fmt.Sprintf("%ds", d/time.Second)
}
