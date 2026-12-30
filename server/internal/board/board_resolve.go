package board

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

func (b *BoardService) ResolveTimeline(order string) (*Timeline, error) {
	b.mu.Lock()
	catalog := b.catalog
	timeline := b.timeline
	b.mu.Unlock()

	if strings.TrimSpace(order) == "" || catalog == nil {
		return timeline, nil
	}

	return catalog.Resolve(order)
}

func (b *BoardService) ResolveTimelineForCast(
	order, intro string,
	introDuration *time.Duration,
) (*Timeline, error) {
	b.mu.Lock()
	catalog := b.catalog
	timeline := b.timeline
	b.mu.Unlock()

	order = strings.TrimSpace(order)
	intro = strings.TrimSpace(intro)

	if catalog == nil {
		if order == "" && intro == "" {
			return timeline, nil
		}

		catalog = DefaultTimelineCatalog()
	}

	return catalog.ResolveForCast(order, intro, introDuration)
}

// ResolvePresetTimelineForCast resolves an alarm's stored preset
// reference: the preset's composition is read from the board_presets
// table and parsed as a timeline expression, so the cast follows the
// preset the reference names without name-matching an order expression.
// The intro keeps its expression semantics, including preset name
// matching, and an optional intro duration rescales the resolved intro
// steps so the intro totals it.
func (b *BoardService) ResolvePresetTimelineForCast(
	ctx context.Context,
	preset, intro string,
	introDuration *time.Duration,
) (*Timeline, error) {
	b.mu.Lock()
	catalog := b.catalog
	store := b.presets
	b.mu.Unlock()

	entries, err := loadPresetEntries(ctx, store, preset)
	if err != nil {
		return nil, err
	}

	if catalog == nil {
		catalog = DefaultTimelineCatalog()
	}

	return catalog.buildForCast(entries, intro, introDuration)
}

// loadPresetEntries resolves a preset reference to its composition
// entries: the name is normalized, the row read from the store, and the
// stored composition parsed.
func loadPresetEntries(ctx context.Context, store BoardPresetStore, preset string) ([]viewEntry, error) {
	normalizedName, err := normalizePresetName(strings.TrimSpace(preset))
	if err != nil {
		return nil, err
	}

	if store == nil {
		return nil, errors.New("board preset store is not configured")
	}

	row, err := store.Get(ctx, normalizedName)
	if err != nil {
		return nil, err
	}

	entries, err := entriesFromStrings(strings.Split(row.Composition, ","))
	if err != nil {
		return nil, fmt.Errorf("preset %q: parsing composition: %w", row.Name, err)
	}

	return entries, nil
}
