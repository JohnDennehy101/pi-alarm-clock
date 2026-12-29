package board

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"gopkg.in/yaml.v3"
)

type TimelineCatalog struct {
	views   map[display.Panel]TimelineStep
	presets map[string][]viewEntry
	order   []viewEntry
	intro   []viewEntry
	// activePreset names the last applied preset; any other order
	// mutation clears it, so the server — not a comparing client —
	// tells the app which preset is active.
	activePreset string
}

type timelineFile struct {
	Views        yaml.Node            `yaml:"views"`
	Order        yaml.Node            `yaml:"order"`
	Intro        yaml.Node            `yaml:"intro"`
	Presets      map[string]yaml.Node `yaml:"presets"`
	ActivePreset yaml.Node            `yaml:"activePreset"`
}

// ErrCatalogAbsent signals that no board-timeline.yml exists at the
// configured path, so the caller falls back to the legacy spec or the
// built-in defaults.
var ErrCatalogAbsent = errors.New("board timeline catalog absent")

func LoadTimelineCatalog(path string) (*TimelineCatalog, error) {
	// #nosec G304 -- path is the operator-configured data directory
	// joined with the fixed name "board-timeline.yml" at startup; no
	// request input reaches it.
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrCatalogAbsent
		}

		return nil, fmt.Errorf("reading board timeline: %w", err)
	}

	var file timelineFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing board timeline: %w", err)
	}

	catalog := newCatalogWithDefaults()
	if err := catalog.populateFromFile(&file); err != nil {
		return nil, err
	}

	if err := catalog.validateNames(); err != nil {
		return nil, err
	}

	return catalog, nil
}

func newCatalogWithDefaults() *TimelineCatalog {
	catalog := &TimelineCatalog{
		views:   defaultViews(),
		presets: map[string][]viewEntry{},
	}

	for name, entries := range builtinPresets {
		catalog.presets[name] = entriesForNames(entries)
	}

	return catalog
}

func (c *TimelineCatalog) populateFromFile(file *timelineFile) error {
	if err := c.loadViews(&file.Views); err != nil {
		return err
	}

	if err := c.loadPresets(file.Presets); err != nil {
		return err
	}

	order, err := c.decodeOrder(&file.Order)
	if err != nil {
		return err
	}
	c.order = order

	intro, err := c.decodeIntro(&file.Intro)
	if err != nil {
		return err
	}
	c.intro = intro

	c.loadActivePreset(&file.ActivePreset)

	return nil
}

// loadActivePreset records the file's activePreset value. A file
// without the field (or with an empty one) loads with the field
// empty; the value is not validated against the preset catalog so a
// stale reference never breaks loading the rest of the file.
func (c *TimelineCatalog) loadActivePreset(node *yaml.Node) {
	if yamlNodeEmpty(node) {
		return
	}

	c.activePreset = strings.TrimSpace(node.Value)
}

// yamlNodeEmpty reports whether a decoded YAML node carries no value:
// the field was absent from the file, the node is zero, or it is an
// explicit null.
func yamlNodeEmpty(node *yaml.Node) bool {
	if node == nil {
		return true
	}

	return node.Kind == 0 || node.Tag == "!!null"
}

func (c *TimelineCatalog) loadPresets(rawPresets map[string]yaml.Node) error {
	for name, node := range rawPresets {
		order, err := decodeViewList(&node)
		if err != nil {
			return fmt.Errorf("preset %q: %w", name, err)
		}

		c.presets[name] = order
	}

	return nil
}

func (c *TimelineCatalog) validateNames() error {
	if err := c.validateEntries(c.order); err != nil {
		return fmt.Errorf("order: %w", err)
	}

	if err := c.validateEntries(c.intro); err != nil {
		return fmt.Errorf("intro: %w", err)
	}

	names := make([]string, 0, len(c.presets))
	for name := range c.presets {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		if err := c.validateEntries(c.presets[name]); err != nil {
			return fmt.Errorf("preset %q: %w", name, err)
		}
	}

	return nil
}

func (c *TimelineCatalog) validateEntries(entries []viewEntry) error {
	for _, entry := range entries {
		if err := c.validateEntrySettings(entry); err != nil {
			return err
		}

		if _, err := panelForViewName(string(entry.Name)); err != nil {
			return err
		}
	}

	return nil
}

func (c *TimelineCatalog) validateEntrySettings(entry viewEntry) error {
	if entry.Duration != nil && *entry.Duration < time.Second {
		return fmt.Errorf("view %s: duration is below 1s", entry.Name)
	}

	if entry.Refresh != nil {
		if c.viewKind(entry.Name) == StepKindVideo {
			return fmt.Errorf("view %s: kind video cannot set a refresh", entry.Name)
		}

		if *entry.Refresh < timelineRefreshFloor {
			return fmt.Errorf(
				"view %s: refresh is below %s",
				entry.Name,
				timelineRefreshFloor,
			)
		}
	}

	return nil
}

func (c *TimelineCatalog) viewKind(name ViewName) StepKind {
	panel, err := panelForViewName(string(name))
	if err != nil {
		return StepKindFrames
	}

	if step, ok := c.views[panel]; ok {
		return step.Kind
	}

	return defaultViewSettings(panel).Kind
}

func defaultViews() map[display.Panel]TimelineStep {
	views := make(map[display.Panel]TimelineStep)

	for _, panel := range []display.Panel{
		display.PanelWeather,
		display.PanelBus,
		display.PanelBusMap,
		display.PanelBusProgress,
		display.PanelCalendarCountdown,
		display.PanelCalendarGrid,
		display.PanelCalendarReveal,
		display.PanelCalendarContent,
	} {
		views[panel] = defaultViewSettings(panel)
	}

	return views
}

var builtinPresets = map[string][]string{
	"default":      {"weather", "bus.map", "bus.schedule", "bus.progress"},
	"interleaved":  {"weather", "bus.map", "weather", "bus.schedule", "weather", "bus.progress"},
	"bus-focus":    {"bus.map", "bus.schedule", "bus.progress", "weather"},
	"advent":       {"weather", "bus.schedule", "calendar.grid", "calendar.content"},
	"advent-intro": {"calendar.countdown", "calendar.reveal", "calendar.content"},
}

func entriesForNames(names []string) []viewEntry {
	entries := make([]viewEntry, 0, len(names))

	for _, name := range names {
		entries = append(entries, viewEntry{Name: ViewName(name)})
	}

	return entries
}

func (c *TimelineCatalog) decodeOrder(node *yaml.Node) ([]viewEntry, error) {
	if node == nil || node.Kind == 0 {
		return c.presets["default"], nil
	}

	if node.Kind == yaml.ScalarNode {
		var name string

		if err := node.Decode(&name); err != nil {
			return nil, fmt.Errorf("parsing order: %w", err)
		}

		if strings.TrimSpace(name) == "" {
			return c.presets["default"], nil
		}

		preset, err := c.preset(strings.TrimSpace(name))
		if err != nil {
			return nil, err
		}

		return preset, nil
	}

	return decodeViewList(node)
}

func (c *TimelineCatalog) decodeIntro(node *yaml.Node) ([]viewEntry, error) {
	if node == nil || node.Kind == 0 {
		return nil, nil
	}

	if node.Kind == yaml.ScalarNode {
		return c.decodeIntroPreset(node)
	}

	if node.Kind == yaml.SequenceNode && len(node.Content) == 0 {
		return nil, nil
	}

	views, err := decodeViewList(node)
	if err != nil {
		return nil, fmt.Errorf("intro: %w", err)
	}

	return views, nil
}

func (c *TimelineCatalog) decodeIntroPreset(node *yaml.Node) ([]viewEntry, error) {
	if node.Tag == "!!null" || strings.TrimSpace(node.Value) == "" {
		return nil, nil
	}

	preset, err := c.preset(strings.TrimSpace(node.Value))
	if err != nil {
		return nil, fmt.Errorf("intro: %w", err)
	}

	return append([]viewEntry(nil), preset...), nil
}

func (c *TimelineCatalog) preset(name string) ([]viewEntry, error) {
	if entries, ok := c.presets[name]; ok {
		return entries, nil
	}

	available := make([]string, 0, len(c.presets))
	for name := range c.presets {
		available = append(available, name)
	}
	sort.Strings(available)

	return nil, fmt.Errorf(
		"unknown board timeline preset %q (available: %s)",
		name,
		strings.Join(available, ", "),
	)
}

func decodeViewList(node *yaml.Node) ([]viewEntry, error) {
	if node.Kind != yaml.SequenceNode {
		return nil, errors.New("expected a list of view entries")
	}

	entries := make([]viewEntry, 0, len(node.Content))

	for i, item := range node.Content {
		decoded, err := decodeViewEntryNode(item)
		if err != nil {
			return nil, fmt.Errorf("view %d: %w", i+1, err)
		}

		entries = append(entries, decoded...)
	}

	if len(entries) == 0 {
		return nil, errors.New("view list is empty")
	}

	return entries, nil
}

func decodeViewEntryNode(item *yaml.Node) ([]viewEntry, error) {
	switch item.Kind {
	case yaml.ScalarNode:
		if item.Tag == "!!null" {
			return nil, errors.New("expected a view name")
		}

		name := strings.TrimSpace(item.Value)
		if name == "" {
			return nil, errors.New("expected a view name")
		}

		return []viewEntry{{Name: ViewName(name)}}, nil
	case yaml.MappingNode:
		return decodeViewEntryMapping(item)
	default:
		return nil, errors.New("expected a view name, a view with duration/refresh settings, or a group: view entry")
	}
}

func decodeViewEntryMapping(item *yaml.Node) ([]viewEntry, error) {
	if len(item.Content) != 2 {
		return nil, fmt.Errorf("expected a single view entry, got %d", len(item.Content)/2)
	}

	name := strings.TrimSpace(item.Content[0].Value)
	if name == "" {
		return nil, errors.New("view name is empty")
	}

	value := item.Content[1]
	switch value.Kind {
	case yaml.ScalarNode:
		return decodeGroupedViewScalar(name, value)
	case yaml.MappingNode:
		if isViewSettingsMapping(value) {
			return decodeSingleViewSettings(name, value)
		}

		return decodeGroupedViewSettings(name, value)
	default:
		return nil, fmt.Errorf(
			"view %q: expected a view name, group view, or duration/refresh settings",
			name,
		)
	}
}

func decodeSingleViewSettings(name string, value *yaml.Node) ([]viewEntry, error) {
	entry, err := viewEntryFromSettings(ViewName(name), value)
	if err != nil {
		return nil, err
	}

	return []viewEntry{entry}, nil
}

func decodeGroupedViewScalar(prefix string, value *yaml.Node) ([]viewEntry, error) {
	if value.Tag == "!!null" || strings.TrimSpace(value.Value) == "" {
		return nil, fmt.Errorf("view %q: expected a view name", prefix)
	}

	// Grouped name: "bus: schedule" resolves to "bus.schedule".
	return []viewEntry{{Name: ViewName(prefix + "." + strings.TrimSpace(value.Value))}}, nil
}

func decodeGroupedViewSettings(prefix string, value *yaml.Node) ([]viewEntry, error) {
	entries := make([]viewEntry, 0, len(value.Content)/2)

	for i := 0; i+1 < len(value.Content); i += 2 {
		viewName := strings.TrimSpace(value.Content[i].Value)
		item := value.Content[i+1]

		entry, err := decodeGroupedView(prefix, viewName, item)
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("view %q: group is empty", prefix)
	}

	return entries, nil
}

func decodeGroupedView(prefix, viewName string, item *yaml.Node) (viewEntry, error) {
	switch {
	case item.Kind == yaml.ScalarNode:
		if item.Tag == "!!null" || strings.TrimSpace(item.Value) == "" {
			return viewEntry{}, fmt.Errorf("view %q: expected a view name", prefix)
		}

		duration, err := parseEntryDuration(ViewName(viewName), "duration", item.Value)
		if err != nil {
			return viewEntry{}, fmt.Errorf("view %s.%s: %w", prefix, viewName, err)
		}

		return viewEntry{Name: ViewName(prefix + "." + viewName), Duration: &duration}, nil
	case item.Kind == yaml.MappingNode && isViewSettingsMapping(item):
		return viewEntryFromSettings(ViewName(prefix+"."+viewName), item)
	default:
		return viewEntry{}, fmt.Errorf(
			"view %s.%s: expected a view name, duration or duration/refresh settings",
			prefix,
			viewName,
		)
	}
}

func viewEntryFromSettings(name ViewName, node *yaml.Node) (viewEntry, error) {
	entry := viewEntry{Name: name}

	for i := 0; i < len(node.Content); i += 2 {
		key := strings.TrimSpace(node.Content[i].Value)
		value := strings.TrimSpace(node.Content[i+1].Value)

		if err := applyViewEntrySetting(name, &entry, key, value); err != nil {
			return viewEntry{}, err
		}
	}

	if !entry.HasOverrides() {
		return viewEntry{}, fmt.Errorf(
			"view %q: expected duration and/or refresh settings",
			name,
		)
	}

	return entry, nil
}

func applyViewEntrySetting(
	viewName ViewName,
	entry *viewEntry,
	key string,
	value string,
) error {
	switch key {
	case "duration":
		return assignDurationField(viewName, "duration", value, &entry.Duration)
	case "refresh":
		return assignDurationField(viewName, "refresh", value, &entry.Refresh)
	default:
		return nil
	}
}

type viewSettingsFile struct {
	Duration string `yaml:"duration"`
	Refresh  string `yaml:"refresh"`
	Kind     string `yaml:"kind"`
}

func (c *TimelineCatalog) loadViews(views *yaml.Node) error {
	if err := validateViewsRootNode(views); err != nil {
		return err
	}

	if views == nil {
		return nil
	}

	if views.Kind == 0 {
		return nil
	}

	if views.Kind == yaml.ScalarNode && views.Value == "" {
		return nil
	}

	for i := 0; i < len(views.Content); i += 2 {
		if err := c.loadViewEntry(views.Content[i].Value, views.Content[i+1]); err != nil {
			return err
		}
	}

	return nil
}

func validateViewsRootNode(views *yaml.Node) error {
	if views == nil || views.Kind == 0 {
		return nil
	}

	if views.Kind == yaml.ScalarNode && views.Value == "" {
		return nil
	}

	if views.Kind != yaml.MappingNode {
		return errors.New("views must be a mapping of view settings")
	}

	return nil
}

func (c *TimelineCatalog) loadViewEntry(name string, entry *yaml.Node) error {
	if isViewSettingsMapping(entry) {
		return c.applyViewSettings(name, entry)
	}

	if entry.Kind == yaml.MappingNode {
		return c.loadViewGroupMapping(name, entry)
	}

	return fmt.Errorf("view %q: expected view settings", name)
}

func (c *TimelineCatalog) loadViewGroupMapping(groupName string, groupNode *yaml.Node) error {
	for j := 0; j < len(groupNode.Content); j += 2 {
		subName := groupNode.Content[j].Value
		settings := groupNode.Content[j+1]

		if !isViewSettingsMapping(settings) {
			return fmt.Errorf(
				"view %s.%s: expected duration/refresh settings",
				groupName,
				subName,
			)
		}

		if err := c.applyViewSettings(groupName+"."+subName, settings); err != nil {
			return err
		}
	}

	return nil
}

func isViewSettingsMapping(node *yaml.Node) bool {
	if node.Kind != yaml.MappingNode {
		return false
	}

	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value

		switch key {
		case "duration", "refresh", "kind":
		default:
			return false
		}
	}

	return true
}

func (c *TimelineCatalog) applyViewSettings(name string, node *yaml.Node) error {
	panel, err := panelForViewName(name)
	if err != nil {
		return err
	}

	var settings viewSettingsFile
	if err := node.Decode(&settings); err != nil {
		return fmt.Errorf("view %s: %w", name, err)
	}

	step := c.viewStepOrDefault(panel)
	if err := applyStepOverrides(ViewName(name), &step, settings); err != nil {
		return err
	}

	c.views[panel] = step

	return nil
}

func (c *TimelineCatalog) viewStepOrDefault(panel display.Panel) TimelineStep {
	if step, ok := c.views[panel]; ok {
		return step
	}

	return defaultViewSettings(panel)
}

func applyStepOverrides(name ViewName, step *TimelineStep, settings viewSettingsFile) error {
	if err := applyDurationOverride(name, step, settings.Duration); err != nil {
		return err
	}

	if err := applyKindOverride(name, step, settings); err != nil {
		return err
	}

	return applyKindSettings(name, step, settings)
}

// applyKindOverride applies a requested kind change, adjusting the
// refresh for the transition: frames to video clears it, while video
// to frames requires one and starts at the floor.
func applyKindOverride(name ViewName, step *TimelineStep, settings viewSettingsFile) error {
	if strings.TrimSpace(settings.Kind) == "" {
		return nil
	}

	kind, err := parseStepKind(settings.Kind, name)
	if err != nil {
		return err
	}

	if kind == StepKindVideo && step.Kind == StepKindFrames {
		step.Refresh = 0
	}

	if kind == StepKindFrames && step.Kind == StepKindVideo {
		if strings.TrimSpace(settings.Refresh) == "" {
			return fmt.Errorf(
				"view %s: switching kind video to frames requires a refresh",
				name,
			)
		}

		step.Refresh = timelineRefreshFloor
	}

	step.Kind = kind

	return nil
}

// applyKindSettings applies the settings that depend on the step's
// (possibly changed) kind: video steps refuse a refresh and cap their
// duration; frames steps take the refresh override.
func applyKindSettings(name ViewName, step *TimelineStep, settings viewSettingsFile) error {
	if step.Kind == StepKindVideo {
		return applyVideoSettings(name, step, settings)
	}

	return applyRefreshOverride(name, step, settings.Refresh)
}

// applyVideoSettings enforces the video step rules: no refresh, and a
// duration within the clip maximum.
func applyVideoSettings(name ViewName, step *TimelineStep, settings viewSettingsFile) error {
	if strings.TrimSpace(settings.Refresh) != "" {
		return fmt.Errorf("view %s: kind video cannot set a refresh", name)
	}

	step.Refresh = 0

	if step.Duration > timelineMaxVideoDuration {
		return fmt.Errorf(
			"view %s: duration %s exceeds the video clip maximum %s",
			name,
			step.Duration,
			timelineMaxVideoDuration,
		)
	}

	return nil
}

func applyDurationOverride(name ViewName, step *TimelineStep, raw string) error {
	if raw == "" {
		return nil
	}

	duration, err := parseMinDuration(raw, time.Second, func() error {
		return fmt.Errorf("view %s: invalid duration %q", name, raw)
	})
	if err != nil {
		return err
	}

	step.Duration = duration

	return nil
}

func applyRefreshOverride(name ViewName, step *TimelineStep, raw string) error {
	if raw == "" {
		return nil
	}

	refresh, err := parseMinDuration(raw, timelineRefreshFloor, func() error {
		return fmt.Errorf(
			"view %s: invalid refresh %q (minimum %s)",
			name,
			raw,
			timelineRefreshFloor,
		)
	})
	if err != nil {
		return err
	}

	step.Refresh = refresh

	return nil
}

func parseMinDuration(
	raw string,
	minDuration time.Duration,
	onInvalid func() error,
) (time.Duration, error) {
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed < minDuration {
		return 0, onInvalid()
	}

	return parsed, nil
}

func (c *TimelineCatalog) stepsForEntries(entries []viewEntry) ([]TimelineStep, error) {
	steps := make([]TimelineStep, 0, len(entries))

	for _, entry := range entries {
		step, err := c.stepForEntry(entry)
		if err != nil {
			return nil, err
		}

		steps = append(steps, step)
	}

	return steps, nil
}

// stepForEntry resolves one entry to its timeline step: the catalog
// settings for the entry's panel (or the panel defaults), with the
// entry's own duration and refresh overrides applied and the refresh
// clamped to the duration for frames steps.
func (c *TimelineCatalog) stepForEntry(entry viewEntry) (TimelineStep, error) {
	panel, err := panelForViewName(string(entry.Name))
	if err != nil {
		return TimelineStep{}, err
	}

	settings, ok := c.views[panel]
	if !ok {
		settings = defaultViewSettings(panel)
	}

	if entry.Duration != nil {
		settings.Duration = *entry.Duration
	}

	if entry.Refresh != nil {
		if settings.Kind == StepKindVideo {
			return TimelineStep{}, fmt.Errorf(
				"view %s: kind video cannot set a refresh",
				entry.Name,
			)
		}

		settings.Refresh = *entry.Refresh
	}

	settings.Panel = panel

	if settings.Kind == StepKindFrames && settings.Refresh > settings.Duration {
		settings.Refresh = settings.Duration
	}

	return settings, nil
}

// orderEntries resolves a single-line order expression (from the alarm
// board_timeline column or the API) into view entries. A single word that
// names a preset expands to that preset; otherwise the expression is a
// comma-separated list of view[:duration[:refresh]] references.
func (c *TimelineCatalog) orderEntries(order string) ([]viewEntry, error) {
	trimmed := strings.TrimSpace(order)

	switch {
	case trimmed == "":
		return c.order, nil
	case !strings.ContainsAny(trimmed, ",:"):
		if entries, ok := c.presets[trimmed]; ok {
			return append([]viewEntry(nil), entries...), nil
		}

		return []viewEntry{{Name: ViewName(trimmed)}}, nil
	default:
		return parseEntryList(trimmed)
	}
}

func (c *TimelineCatalog) introFromExpression(expr string) ([]viewEntry, error) {
	trimmed := strings.TrimSpace(expr)

	switch {
	case trimmed == "":
		return nil, nil
	case !strings.ContainsAny(trimmed, ",:"):
		if entries, ok := c.presets[trimmed]; ok {
			return append([]viewEntry(nil), entries...), nil
		}

		return []viewEntry{{Name: ViewName(trimmed)}}, nil
	default:
		return parseEntryList(trimmed)
	}
}

func (c *TimelineCatalog) build(orderEntries, introEntries []viewEntry) (*Timeline, error) {
	timeline := &Timeline{}

	introSteps, err := c.stepsForEntries(introEntries)
	if err != nil {
		return nil, fmt.Errorf("intro: %w", err)
	}

	timeline.Intro = introSteps

	loopSteps, err := c.stepsForEntries(orderEntries)
	if err != nil {
		return nil, err
	}

	timeline.Steps = loopSteps

	if err := timeline.validate(); err != nil {
		return nil, err
	}

	return timeline, nil
}

func (c *TimelineCatalog) Resolve(order string) (*Timeline, error) {
	entries, err := c.orderEntries(order)
	if err != nil {
		return nil, err
	}

	return c.build(entries, c.intro)
}

// ResolveForCast resolves an alarm's cast board selection: the order
// expression and the per-alarm intro expression, plus an optional
// intro duration that rescales the resolved intro steps so the intro
// totals it.
func (c *TimelineCatalog) ResolveForCast(
	order, intro string,
	introDuration *time.Duration,
) (*Timeline, error) {
	entries, err := c.orderEntries(order)
	if err != nil {
		return nil, err
	}

	return c.buildForCast(entries, intro, introDuration)
}

// buildForCast builds a timeline from order entries and an intro
// expression, rescaling the resolved intro steps so the intro totals
// introDuration when one is set.
func (c *TimelineCatalog) buildForCast(
	entries []viewEntry,
	intro string,
	introDuration *time.Duration,
) (*Timeline, error) {
	introEntries, err := c.introFromExpression(intro)
	if err != nil {
		return nil, fmt.Errorf("board intro %q: %w", intro, err)
	}

	timeline, err := c.build(entries, introEntries)
	if err != nil {
		return nil, err
	}

	if introDuration != nil {
		if err := timeline.scaleIntroToDuration(*introDuration); err != nil {
			return nil, err
		}
	}

	return timeline, nil
}
