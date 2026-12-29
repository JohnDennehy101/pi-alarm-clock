package board

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/files"
	"gopkg.in/yaml.v3"
)

const (
	timelineMaxDuration = 60 * time.Minute
	timelineMaxOrder    = 20
)

var (
	ErrBoardTimelinePresetExists   = errors.New("board timeline preset already exists")
	ErrBoardTimelinePresetNotFound = errors.New("board timeline preset not found")
	ErrBoardTimelineBuiltinPreset  = errors.New("built-in board timeline preset cannot be modified")
	ErrBoardTimelinePresetInUse    = errors.New("board timeline preset is in use")
)

var presetNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// ViewName is a canonical view identifier as offered by the settings
// API ("weather", "bus.map", "calendar.grid"). Typing it keeps view
// names distinct from preset names, expressions, and other strings
// flowing through the settings code.
type ViewName string

type BoardViewSettings struct {
	DurationSeconds int64  `json:"durationSeconds"`
	RefreshSeconds  int64  `json:"refreshSeconds"`
	Kind            string `json:"kind"`
}

type BoardPreset struct {
	Name    string   `json:"name"`
	Order   []string `json:"order"`
	BuiltIn bool     `json:"builtIn"`
}

type BoardTimelineSettings struct {
	Views          map[string]BoardViewSettings `json:"views"`
	Presets        []BoardPreset                `json:"presets"`
	Order          []string                     `json:"order"`
	Intro          []string                     `json:"intro"`
	ActivePreset   string                       `json:"activePreset"`
	AvailableViews []string                     `json:"availableViews"`
	ViewPreviews   map[string]string            `json:"viewPreviews"`
}

func availableViewNames() []string {
	return []string{
		"weather",
		"bus",
		"schedule",
		"bus.map",
		"bus.progress",
		"calendar.countdown",
		"calendar.grid",
		"calendar.reveal",
		"calendar.content",
	}
}

func canonicalViewName(panel display.Panel) string {
	switch panel {
	case display.PanelBus:
		return "bus.schedule"
	case display.PanelBusMap:
		return "bus.map"
	case display.PanelBusProgress:
		return "bus.progress"
	case display.PanelCalendarCountdown:
		return "calendar.countdown"
	case display.PanelCalendarGrid:
		return "calendar.grid"
	case display.PanelCalendarReveal:
		return "calendar.reveal"
	case display.PanelCalendarContent:
		return "calendar.content"
	default:
		return "weather"
	}
}

func normalizePresetName(name string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(name))

	if !presetNamePattern.MatchString(normalized) {
		return "", fmt.Errorf(
			"invalid preset name %q: expected lower-case letters, digits and hyphens, 1-32 characters starting with a letter or digit",
			name,
		)
	}

	return normalized, nil
}

func entriesFromStrings(values []string) ([]viewEntry, error) {
	entries := make([]viewEntry, 0, len(values))

	for _, value := range values {
		entry, err := parseViewExpression(value)
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func canonicalizeEntries(entries []viewEntry) ([]viewEntry, error) {
	for i, entry := range entries {
		canonical, err := entry.Canonical()
		if err != nil {
			return nil, fmt.Errorf("%w (available: %s)", err, strings.Join(availableViewNames(), ", "))
		}
		entries[i] = canonical
	}
	return entries, nil
}

func normalizeViewEntries(entries []viewEntry) ([]viewEntry, error) {
	if len(entries) < 1 || len(entries) > timelineMaxOrder {
		return nil, fmt.Errorf("order must contain between 1 and %d views", timelineMaxOrder)
	}

	return canonicalizeEntries(entries)
}

func cloneEntries(entries []viewEntry) []viewEntry {
	if entries == nil {
		return nil
	}

	cloned := make([]viewEntry, len(entries))

	for i, entry := range entries {
		cloned[i] = viewEntry{Name: entry.Name, Duration: entry.Duration, Refresh: entry.Refresh}
	}

	return cloned
}

func (c *TimelineCatalog) clone() *TimelineCatalog {
	if c == nil {
		return DefaultTimelineCatalog()
	}

	cloned := &TimelineCatalog{
		views:        make(map[display.Panel]TimelineStep, len(c.views)),
		presets:      make(map[string][]viewEntry, len(c.presets)),
		order:        cloneEntries(c.order),
		intro:        cloneEntries(c.intro),
		activePreset: c.activePreset,
	}

	for panel, step := range c.views {
		cloned.views[panel] = step
	}

	for name, entries := range c.presets {
		cloned.presets[name] = cloneEntries(entries)
	}

	return cloned
}

func durationString(d time.Duration) string {
	if d%time.Minute == 0 {
		return fmt.Sprintf("%dm", d/time.Minute)
	}

	return fmt.Sprintf("%ds", d/time.Second)
}

func stepKindName(kind StepKind) string {
	if kind == StepKindVideo {
		return "video"
	}

	return "frames"
}

func (c *TimelineCatalog) setViewSettings(
	name ViewName,
	duration *time.Duration,
	refresh *time.Duration,
) error {
	if duration == nil && refresh == nil {
		return fmt.Errorf("durationSeconds or refreshSeconds is required")
	}

	panel, step, err := c.lookupViewStep(name)
	if err != nil {
		return err
	}

	updated, err := updatedViewStep(step, name, duration, refresh)
	if err != nil {
		return err
	}

	c.views[panel] = updated

	return nil
}

// updatedViewStep validates the requested duration and refresh changes
// against the current step and returns the step with them applied. The
// catalog is only written once every check passes.
func updatedViewStep(
	step TimelineStep,
	name ViewName,
	duration *time.Duration,
	refresh *time.Duration,
) (TimelineStep, error) {
	if refresh != nil && step.Kind == StepKindVideo {
		return step, fmt.Errorf("view %s: kind video cannot set a refreshSeconds", name)
	}

	if err := applyViewDuration(&step, name, duration); err != nil {
		return step, err
	}

	if err := applyViewRefresh(&step, name, refresh); err != nil {
		return step, err
	}

	if err := validateRefreshWithinDuration(step, name); err != nil {
		return step, err
	}

	return step, nil
}

// validateRefreshWithinDuration rejects a frames step whose refresh
// exceeds its duration.
func validateRefreshWithinDuration(step TimelineStep, name ViewName) error {
	if step.Kind == StepKindFrames && step.Refresh > step.Duration {
		return fmt.Errorf(
			"view %s: refresh %s exceeds duration %s",
			name,
			step.Refresh,
			step.Duration,
		)
	}

	return nil
}

func (c *TimelineCatalog) lookupViewStep(name ViewName) (display.Panel, TimelineStep, error) {
	panel, err := panelForViewName(string(name))
	if err != nil {
		return 0, TimelineStep{}, fmt.Errorf(
			"%w (available: %s)",
			err,
			strings.Join(availableViewNames(), ", "),
		)
	}

	step, ok := c.views[panel]
	if !ok {
		step = defaultViewSettings(panel)
	}

	return panel, step, nil
}

func applyViewDuration(step *TimelineStep, name ViewName, duration *time.Duration) error {
	if duration == nil {
		return nil
	}

	if *duration < time.Second || *duration > timelineMaxDuration {
		return fmt.Errorf(
			"view %s: duration must be between 1s and %s",
			name,
			timelineMaxDuration,
		)
	}

	step.Duration = *duration

	return nil
}

func applyViewRefresh(step *TimelineStep, name ViewName, refresh *time.Duration) error {
	if refresh == nil {
		return nil
	}

	if *refresh < timelineRefreshFloor {
		return fmt.Errorf(
			"view %s: refresh must be at least %s",
			name,
			timelineRefreshFloor,
		)
	}

	step.Refresh = *refresh

	return nil
}

func (c *TimelineCatalog) setOrder(entries []viewEntry) error {
	normalized, err := normalizeViewEntries(entries)
	if err != nil {
		return err
	}

	c.order = normalized

	return nil
}

func (c *TimelineCatalog) setIntro(entries []viewEntry) error {
	if len(entries) > timelineMaxOrder {
		return fmt.Errorf("intro must contain at most %d views", timelineMaxOrder)
	}

	normalized, err := canonicalizeEntries(entries)
	if err != nil {
		return err
	}

	c.intro = normalized

	return nil
}

func (c *TimelineCatalog) orderFromExpression(expr string) ([]viewEntry, error) {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return nil, fmt.Errorf("order is required")
	}

	return c.orderEntries(trimmed)
}

func (c *TimelineCatalog) putPreset(name string, entries []viewEntry) error {
	normalizedName, err := normalizePresetName(name)
	if err != nil {
		return err
	}

	normalizedOrder, err := normalizeViewEntries(entries)
	if err != nil {
		return err
	}

	c.presets[normalizedName] = normalizedOrder

	return nil
}

func entryStrings(entries []viewEntry) []string {
	out := make([]string, 0, len(entries))

	for _, entry := range entries {
		rendered := entry.String()

		if canonical, err := entry.Canonical(); err == nil {
			rendered = canonical.String()
		}

		out = append(out, rendered)
	}

	return out
}

func (c *TimelineCatalog) settings() BoardTimelineSettings {
	settings := BoardTimelineSettings{
		Views:          map[string]BoardViewSettings{},
		Presets:        []BoardPreset{},
		Order:          entryStrings(c.order),
		Intro:          entryStrings(c.intro),
		ActivePreset:   c.activePreset,
		AvailableViews: availableViewNames(),
	}

	for panel, step := range c.views {
		settings.Views[canonicalViewName(panel)] = BoardViewSettings{
			DurationSeconds: int64(step.Duration / time.Second),
			RefreshSeconds:  int64(step.Refresh / time.Second),
			Kind:            stepKindName(step.Kind),
		}
	}

	return settings
}

func yamlScalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func viewSettingsNode(step TimelineStep) *yaml.Node {
	node := &yaml.Node{
		Kind:  yaml.MappingNode,
		Tag:   "!!map",
		Style: yaml.FlowStyle,
	}

	node.Content = append(
		node.Content,
		yamlScalar("duration"),
		yamlScalar(durationString(step.Duration)),
	)

	if step.Kind == StepKindVideo {
		node.Content = append(
			node.Content,
			yamlScalar("kind"),
			yamlScalar("video"),
		)

		return node
	}

	node.Content = append(
		node.Content,
		yamlScalar("refresh"),
		yamlScalar(durationString(step.Refresh)),
	)

	return node
}

func entrySettingsNode(entry viewEntry) *yaml.Node {
	node := &yaml.Node{
		Kind:  yaml.MappingNode,
		Tag:   "!!map",
		Style: yaml.FlowStyle,
	}

	if entry.Duration != nil {
		node.Content = append(
			node.Content,
			yamlScalar("duration"),
			yamlScalar(durationString(*entry.Duration)),
		)
	}

	if entry.Refresh != nil {
		node.Content = append(
			node.Content,
			yamlScalar("refresh"),
			yamlScalar(durationString(*entry.Refresh)),
		)
	}

	return node
}

func viewPairNode(name string, value *yaml.Node) *yaml.Node {
	node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	node.Content = append(node.Content, yamlScalar(name), value)

	return node
}

func entryNode(entry viewEntry) (*yaml.Node, error) {
	canonical, err := entry.Canonical()
	if err != nil {
		return nil, err
	}

	prefix, leaf, grouped := strings.Cut(string(canonical.Name), ".")

	if !canonical.HasOverrides() {
		if grouped {
			return viewPairNode(prefix, yamlScalar(leaf)), nil
		}

		return yamlScalar(string(canonical.Name)), nil
	}

	settings := entrySettingsNode(canonical)

	if grouped {
		inner := viewPairNode(leaf, settings)

		return viewPairNode(prefix, inner), nil
	}

	return viewPairNode(string(canonical.Name), settings), nil
}

func viewsNode(c *TimelineCatalog) *yaml.Node {
	views := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	groups := map[string]*yaml.Node{}

	for _, name := range sortedViewNames(c) {
		appendViewNode(views, groups, c, name)
	}

	return views
}

func sortedViewNames(c *TimelineCatalog) []string {
	names := make([]string, 0, len(c.views))
	for panel := range c.views {
		names = append(names, canonicalViewName(panel))
	}

	sort.Strings(names)

	return names
}

func appendViewNode(
	views *yaml.Node,
	groups map[string]*yaml.Node,
	c *TimelineCatalog,
	name string,
) {
	panel, err := panelForViewName(name)
	if err != nil {
		return
	}

	step, ok := c.views[panel]
	if !ok {
		return
	}

	defaultStep := defaultViewSettings(panel)
	if step == defaultStep {
		return
	}

	prefix, leaf, grouped := strings.Cut(name, ".")
	if !grouped {
		views.Content = append(views.Content, yamlScalar(name), viewSettingsNode(step))
		return
	}

	group, exists := groups[prefix]
	if !exists {
		group = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		groups[prefix] = group
		views.Content = append(views.Content, yamlScalar(prefix), group)
	}

	group.Content = append(group.Content, yamlScalar(leaf), viewSettingsNode(step))
}

func entriesSeq(entries []viewEntry) (*yaml.Node, error) {
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}

	for _, entry := range entries {
		node, err := entryNode(entry)
		if err != nil {
			return nil, err
		}

		seq.Content = append(seq.Content, node)
	}

	return seq, nil
}

func serializeCatalog(c *TimelineCatalog) ([]byte, error) {
	if c == nil {
		c = DefaultTimelineCatalog()
	}

	root := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}

	if views := viewsNode(c); len(views.Content) > 0 {
		root.Content = append(root.Content, yamlScalar("views"), views)
	}

	if err := appendEntriesSection(root, "intro", c.intro, true); err != nil {
		return nil, err
	}

	if err := appendEntriesSection(root, "order", c.order, false); err != nil {
		return nil, err
	}

	// An empty activePreset is written as an absent key: the loader
	// treats both shapes as "no preset active".
	if c.activePreset != "" {
		root.Content = append(
			root.Content,
			yamlScalar("activePreset"),
			yamlScalar(c.activePreset),
		)
	}

	return yaml.Marshal(root)
}

func appendEntriesSection(
	root *yaml.Node,
	key string,
	entries []viewEntry,
	skipIfEmpty bool,
) error {
	if skipIfEmpty && len(entries) == 0 {
		return nil
	}

	seq, err := entriesSeq(entries)
	if err != nil {
		return err
	}

	root.Content = append(root.Content, yamlScalar(key), seq)

	return nil
}

func (b *BoardService) persistCatalog(catalog *TimelineCatalog) error {
	if b.timelinePath == "" {
		return fmt.Errorf("board timeline file path is not configured")
	}

	data, err := serializeCatalog(catalog)
	if err != nil {
		return err
	}

	dir := filepath.Dir(b.timelinePath)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("creating board timeline directory: %w", err)
	}

	if err := files.WriteFileAtomic(b.timelinePath, data, 0o600); err != nil {
		return fmt.Errorf("writing board timeline: %w", err)
	}

	return nil
}

func (b *BoardService) persistAndSwapLocked(catalog *TimelineCatalog) error {
	timeline, err := catalog.Resolve("")
	if err != nil {
		return err
	}

	if err := b.persistCatalog(catalog); err != nil {
		return err
	}

	b.catalog = catalog
	b.timeline = timeline

	return nil
}

// snapshotCatalog takes a read-only snapshot of the catalog under lock,
// defaulting to a fresh DefaultTimelineCatalog when no catalog is loaded.
func (b *BoardService) snapshotCatalog() *TimelineCatalog {
	b.mu.Lock()
	catalog := b.catalog
	b.mu.Unlock()
	if catalog == nil {
		return DefaultTimelineCatalog()
	}
	return catalog
}

func (b *BoardService) TimelineSettings(ctx context.Context) BoardTimelineSettings {
	settings := b.snapshotCatalog().settings()
	settings.Presets = b.storedPresets(ctx)
	settings.ViewPreviews = b.viewPreviews(settings.AvailableViews)

	return settings
}

// viewPreviews maps each offered view name to a preview URL of the
// media server's single-panel render of that view. With no media base
// URL recorded (the local IP lookup failed at startup), the map stays
// empty and clients fall back to their placeholder.
func (b *BoardService) viewPreviews(views []string) map[string]string {
	b.mu.Lock()
	baseURL := b.previewBaseURL
	b.mu.Unlock()

	previews := map[string]string{}
	if baseURL == "" {
		return previews
	}

	for _, name := range views {
		panel, err := panelForViewName(name)
		if err != nil {
			continue
		}

		previews[name] = fmt.Sprintf(
			"%s/display/board.png?panel=%s",
			baseURL,
			previewPanelParameter(panel),
		)
	}

	return previews
}

func previewPanelParameter(panel display.Panel) string {
	switch panel {
	case display.PanelBus:
		return "schedule"
	case display.PanelBusMap:
		return "bus-map"
	case display.PanelBusProgress:
		return "progress"
	default:
		return panel.String()
	}
}

func (b *BoardService) ListPresets(ctx context.Context) []BoardPreset {
	return b.storedPresets(ctx)
}

func (b *BoardService) GetPreset(ctx context.Context, name string) (BoardPreset, error) {
	normalizedName, err := normalizePresetName(name)
	if err != nil {
		return BoardPreset{}, err
	}

	store, err := b.presetStore()
	if err != nil {
		return BoardPreset{}, err
	}

	row, err := store.Get(ctx, normalizedName)
	if err != nil {
		return BoardPreset{}, boardPresetError(err)
	}

	return presetFromRow(row)
}

func (b *BoardService) CreatePreset(ctx context.Context, name string, order []string) error {
	normalizedName, composition, err := presetWrite(name, order)
	if err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	store, err := b.presetStore()
	if err != nil {
		return err
	}

	return boardPresetError(store.Create(ctx, normalizedName, composition))
}

func (b *BoardService) UpdatePreset(ctx context.Context, name string, order []string) error {
	normalizedName, composition, err := presetWrite(name, order)
	if err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	store, err := b.presetStore()
	if err != nil {
		return err
	}

	return boardPresetError(store.Update(ctx, normalizedName, composition))
}

func (b *BoardService) currentCatalogLocked() *TimelineCatalog {
	if b.catalog == nil {
		return DefaultTimelineCatalog()
	}

	return b.catalog
}

func (b *BoardService) DeletePreset(ctx context.Context, name string) error {
	normalizedName, err := normalizePresetName(name)
	if err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	store, err := b.presetStore()
	if err != nil {
		return err
	}

	err = boardPresetError(store.Delete(ctx, normalizedName))
	if !errors.Is(err, ErrBoardTimelinePresetInUse) {
		return err
	}

	// The RESTRICT reference refused the delete; name the alarms that
	// block it so the caller can explain what to remove or repoint. If
	// the reference lookup fails or finds nothing (an alarm changed
	// between the refusal and the query), the plain in-use error stands.
	alarms, lookupErr := store.NamesReferencingPreset(ctx, normalizedName)
	if lookupErr != nil || len(alarms) == 0 {
		return err
	}

	quoted := make([]string, 0, len(alarms))
	for _, alarmName := range alarms {
		quoted = append(quoted, fmt.Sprintf("%q", alarmName))
	}

	return fmt.Errorf(
		"%w: alarms %s reference preset %q",
		ErrBoardTimelinePresetInUse,
		strings.Join(quoted, ", "),
		normalizedName,
	)
}

// presetWrite validates a preset name and view order and renders the
// composition text the board_presets table stores: canonical
// view[:duration[:refresh]] entries, comma-joined.
func presetWrite(name string, order []string) (string, string, error) {
	normalizedName, err := normalizePresetName(name)
	if err != nil {
		return "", "", err
	}

	entries, err := entriesFromStrings(order)
	if err != nil {
		return "", "", err
	}

	normalized, err := normalizeViewEntries(entries)
	if err != nil {
		return "", "", err
	}

	return normalizedName, strings.Join(entryStrings(normalized), ","), nil
}

func (b *BoardService) presetStore() (BoardPresetStore, error) {
	if b.presets == nil {
		return nil, fmt.Errorf("board preset store is not configured")
	}

	return b.presets, nil
}

// storedPresets lists the stored presets for API responses. A missing
// store or a failed read yields an empty list: the settings response
// must still render views, order, and intro.
func (b *BoardService) storedPresets(ctx context.Context) []BoardPreset {
	presets := []BoardPreset{}

	if b.presets == nil {
		return presets
	}

	rows, err := b.presets.List(ctx)
	if err != nil {
		log.Printf("Board presets: listing stored presets: %v", err)
		return presets
	}

	for _, row := range rows {
		preset, err := presetFromRow(row)
		if err != nil {
			log.Printf("Board presets: %v", err)
			continue
		}

		presets = append(presets, preset)
	}

	return presets
}

func presetFromRow(row database.BoardPreset) (BoardPreset, error) {
	entries, err := entriesFromStrings(strings.Split(row.Composition, ","))
	if err != nil {
		return BoardPreset{}, fmt.Errorf("preset %q: parsing composition: %w", row.Name, err)
	}

	return BoardPreset{
		Name:    row.Name,
		Order:   entryStrings(entries),
		BuiltIn: row.BuiltIn,
	}, nil
}

func boardPresetError(err error) error {
	switch {
	case errors.Is(err, database.ErrBoardPresetExists):
		return ErrBoardTimelinePresetExists
	case errors.Is(err, database.ErrBoardPresetNotFound):
		return ErrBoardTimelinePresetNotFound
	case errors.Is(err, database.ErrBoardPresetBuiltin):
		return ErrBoardTimelineBuiltinPreset
	case errors.Is(err, database.ErrBoardPresetInUse):
		return ErrBoardTimelinePresetInUse
	default:
		return err
	}
}

func (b *BoardService) UpdateViewSettings(
	name string,
	durationSeconds *int64,
	refreshSeconds *int64,
) error {
	var duration, refresh *time.Duration

	if durationSeconds != nil {
		d := time.Duration(*durationSeconds) * time.Second
		duration = &d
	}

	if refreshSeconds != nil {
		r := time.Duration(*refreshSeconds) * time.Second
		refresh = &r
	}

	return b.updateCatalogLocked(func(cloned *TimelineCatalog) error {
		return cloned.setViewSettings(ViewName(name), duration, refresh)
	})
}

func (b *BoardService) SetTimelineOrder(expr string) error {
	return b.updateCatalogLocked(func(cloned *TimelineCatalog) error {
		trimmed := strings.TrimSpace(expr)

		entries, err := cloned.orderFromExpression(expr)
		if err != nil {
			return err
		}

		if err := cloned.setOrder(entries); err != nil {
			return err
		}

		// Only an expression that is exactly a preset name counts as
		// applying a preset; every other order clears the record.
		cloned.activePreset = ""
		if _, ok := cloned.presets[trimmed]; ok {
			cloned.activePreset = trimmed
		}

		return nil
	})
}

func (b *BoardService) SetTimelineOrderViews(views []string) error {
	return b.updateCatalogLocked(func(cloned *TimelineCatalog) error {
		entries, err := entriesFromStrings(views)
		if err != nil {
			return err
		}

		if err := cloned.setOrder(entries); err != nil {
			return err
		}

		cloned.activePreset = ""

		return nil
	})
}

func (b *BoardService) SetTimelineIntro(views []string) error {
	return b.updateCatalogLocked(func(cloned *TimelineCatalog) error {
		entries, err := entriesFromStrings(views)
		if err != nil {
			return err
		}

		return cloned.setIntro(entries)
	})
}

func (b *BoardService) updateCatalogLocked(apply func(cloned *TimelineCatalog) error) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	cloned := b.currentCatalogLocked().clone()
	if err := apply(cloned); err != nil {
		return err
	}

	return b.persistAndSwapLocked(cloned)
}
