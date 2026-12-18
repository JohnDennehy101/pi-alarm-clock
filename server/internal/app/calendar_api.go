package app

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// LiveCalendarView builds the calendar payload for the media server's live
// board endpoint, so calendar panels can be eyeballed without a cast.
// calendarID addresses the calendar the preview renders; without one the
// panels render their no-content state.
func (b *BoardService) LiveCalendarView(
	ctx context.Context,
	now time.Time,
	panel display.Panel,
	calendarID string,
) *display.CalendarView {
	b.mu.Lock()
	calendar := b.calendar
	b.mu.Unlock()

	if calendar == nil {
		return nil
	}

	switch panel {
	case display.PanelCalendarCountdown:
		return calendar.CountdownView(calendarID, now, 90*time.Second)
	case display.PanelCalendarReveal:
		return calendar.RevealView(ctx, calendarID, now, 2)
	case display.PanelCalendarContent:
		return calendar.ContentView(ctx, calendarID, now)
	default:
		return calendar.GridView(calendarID, now)
	}
}

// RenderPreviewVideo renders (or returns the cached) workbench clip for
// the addressed calendar's panel at the given moment. The render
// resolves the date's content transiently and keys the clip into the
// preview namespace, so previewing records no assignment and an alarm
// cast never reuses or plays the clip.
func (b *BoardService) RenderPreviewVideo(
	ctx context.Context,
	calendarID string,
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
		CalendarID:   calendarID,
		Preview:      true,
	}, false, nil)
}

// StartPreviewVideoRender starts the addressed calendar's workbench clip
// encode on a context detached from the caller — the encode outlives the
// request that triggered it — and answers with the clip's status without
// holding for the encode. The in-flight key is claimed before answering,
// so a second trigger of the same clip answers the encoding status
// instead of double-encoding. The encode queues behind the same gate as
// prewarms; a cached clip needs no encode and answers its ready status
// untouched.
func (b *BoardService) StartPreviewVideoRender(
	ctx context.Context,
	calendarID string,
	panel display.Panel,
	at time.Time,
) (map[string]any, error) {
	settings, err := b.viewSettingsForPanel(panel)
	if err != nil {
		return nil, err
	}

	timeline := &Timeline{Steps: []TimelineStep{settings}}

	start := at.Truncate(time.Minute)

	key, err := b.videoCacheKeyForRequest(ctx, timeline, calendarID, start, true)
	if err != nil {
		return nil, err
	}

	status := b.previewStatusFor(panel, at, key)

	if status["state"] == "ready" {
		return status, nil
	}

	done, err := b.video.beginEncode(key)
	if err != nil {
		if errors.Is(err, ErrVideoEncoding) {
			status["state"] = "encoding"

			return status, nil
		}

		return nil, err
	}

	req := BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     timeline,
		CalendarID:   calendarID,
		Preview:      true,
	}

	encodeCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		prewarmEncodeTimeout,
	)

	claim := &videoEncodeClaim{
		key:     key,
		done:    done,
		release: func() { b.video.releaseEncode(key) },
	}

	go func() {
		defer cancel()

		if err := b.video.acquirePrewarmSlot(encodeCtx); err != nil {
			log.Printf("Calendar: starting preview video render: %v", err)
			claim.release()

			return
		}

		defer b.video.releasePrewarmSlot()

		if _, err := b.boardVideoURLForTimeline(encodeCtx, req, true, claim); err != nil {
			log.Printf("Calendar: preview video render failed: %v", err)
		}
	}()

	status["state"] = "encoding"

	return status, nil
}

// VideoPreviewStatus reports the cache state of the addressed
// calendar's workbench clip for one panel at the given moment.
func (b *BoardService) VideoPreviewStatus(
	calendarID string,
	panel display.Panel,
	at time.Time,
) (map[string]any, error) {
	settings, err := b.viewSettingsForPanel(panel)
	if err != nil {
		return nil, err
	}

	timeline := &Timeline{Steps: []TimelineStep{settings}}

	start := at.Truncate(time.Minute)

	key, err := b.videoCacheKeyForRequest(context.Background(), timeline, calendarID, start, true)
	if err != nil {
		return nil, err
	}

	return b.previewStatusFor(panel, at, key), nil
}

// previewStatusFor builds the workbench clip's status object for a
// resolved cache key: ready when the clip is cached, encoding while a
// .tmp marks an encode in flight, missing otherwise.
func (b *BoardService) previewStatusFor(
	panel display.Panel,
	at time.Time,
	key string,
) map[string]any {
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

	return status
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
