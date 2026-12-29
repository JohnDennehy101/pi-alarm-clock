package board

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// LiveCalendarView builds the calendar payload for the media server's live
// board endpoint, so calendar panels can be eyeballed without a cast.
// calendarID addresses the calendar the preview renders; without one the
// panels render their no-content state. It stays a plain string because
// the display package's CalendarSource port — which cannot import the
// calendar package — defines this function's type.
func (b *BoardService) LiveCalendarView(
	ctx context.Context,
	now time.Time,
	panel display.Panel,
	calendarID string,
) *display.CalendarView {
	b.mu.Lock()
	service := b.calendar
	b.mu.Unlock()

	if service == nil {
		return nil
	}

	id := calendar.CalendarID(calendarID)

	switch panel {
	case display.PanelCalendarCountdown:
		return service.CountdownView(ctx, id, now, 90*time.Second)
	case display.PanelCalendarReveal:
		return service.RevealView(ctx, id, now, 2)
	case display.PanelCalendarContent:
		return service.ContentView(ctx, id, now)
	default:
		return service.GridView(ctx, id, now)
	}
}

// RenderPreviewVideo renders (or returns the cached) workbench clip for
// the addressed calendar's panel at the given moment. The render
// resolves the date's content transiently and keys the clip into the
// preview namespace, so previewing records no assignment and an alarm
// cast never reuses or plays the clip.
func (b *BoardService) RenderPreviewVideo(
	ctx context.Context,
	calendarID calendar.CalendarID,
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

// VideoClipStatus is the typed result of a calendar video status query:
// the panel and date addressed, the clip's cache state, and its URL.
// State is one of "ready", "encoding", "unavailable", "failed", or
// "missing".
type VideoClipStatus struct {
	Panel string `json:"panel"`
	Date  string `json:"date"`
	State string `json:"state"`
	URL   string `json:"url"`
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
	calendarID calendar.CalendarID,
	panel display.Panel,
	at time.Time,
) (VideoClipStatus, error) {
	settings, err := b.viewSettingsForPanel(panel)
	if err != nil {
		return VideoClipStatus{}, err
	}

	timeline := &Timeline{Steps: []TimelineStep{settings}}

	start := at.Truncate(time.Minute)

	key, err := b.videoCacheKeyForRequest(ctx, BoardRenderRequest{
		Timeline:     timeline,
		SessionStart: start,
		RenderTime:   start,
		CalendarID:   calendarID,
		Preview:      true,
	})
	if err != nil {
		return VideoClipStatus{}, err
	}

	status := b.previewStatusFor(panel, at, key)

	if status.State == "ready" {
		return status, nil
	}

	done, err := b.video.beginEncode(key)
	if err != nil {
		if errors.Is(err, ErrVideoEncoding) {
			status.State = "encoding"

			return status, nil
		}

		return VideoClipStatus{}, err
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

	go b.runPreviewEncode(encodeCtx, cancel, req, claim)

	status.State = "encoding"

	return status, nil
}

// runPreviewEncode performs one claimed preview encode on the detached
// context, logging failures instead of answering them to a caller that
// has already moved on. The prewarm slot gates the encode behind the
// same concurrency limit as alarm prewarms.
func (b *BoardService) runPreviewEncode(
	ctx context.Context,
	cancel context.CancelFunc,
	req BoardRenderRequest,
	claim *videoEncodeClaim,
) {
	defer cancel()

	if err := b.video.acquirePrewarmSlot(ctx); err != nil {
		log.Printf("Calendar: starting preview video render: %v", err)
		claim.release()

		return
	}

	defer b.video.releasePrewarmSlot()

	if _, err := b.boardVideoURLForTimeline(ctx, req, true, claim); err != nil {
		log.Printf("Calendar: preview video render failed: %v", err)
	}
}

// VideoPreviewStatus reports the state of the addressed calendar's
// clip for one panel at the given moment, resolving the target in the
// cast namespace first: a cached clip the alarm's board cast rendered
// answers ready with its URL, so the morning's render stays viewable
// after its alarm has ended.
func (b *BoardService) VideoPreviewStatus(
	calendarID calendar.CalendarID,
	panel display.Panel,
	at time.Time,
) (VideoClipStatus, error) {
	settings, err := b.viewSettingsForPanel(panel)
	if err != nil {
		return VideoClipStatus{}, err
	}

	timeline := &Timeline{Steps: []TimelineStep{settings}}

	start := at.Truncate(time.Minute)

	key, err := b.videoCacheKeyForRequest(context.Background(), BoardRenderRequest{
		Timeline:     timeline,
		SessionStart: start,
		RenderTime:   start,
		CalendarID:   calendarID,
		Preview:      true,
	})
	if err != nil {
		return VideoClipStatus{}, err
	}

	return b.previewStatusFor(panel, at, key), nil
}

// previewStatusFor builds the clip's status for a resolved preview
// cache key. The target resolves in the cast namespace first: a cached
// clip the alarm's board cast rendered for the same calendar, panel,
// and date answers ready with its URL — the cast cache retains clips
// for 24 hours, so the morning's render stays viewable after its
// alarm — and only when none exists does the status describe the
// preview clip. The preview clip's state derives from the cache files
// as well as the store's in-flight set, and gains failed/unavailable
// from the encoder's failure state so a failed encode no longer reads
// as missing.
func (b *BoardService) previewStatusFor(
	panel display.Panel,
	at time.Time,
	key string,
) VideoClipStatus {
	b.mu.Lock()
	boardsRoot := b.boardsRoot
	baseURL := b.baseURL
	b.mu.Unlock()

	status := VideoClipStatus{
		Panel: panel.String(),
		Date:  at.Format("2006-01-02"),
	}

	// The cast's recording content read and the transient read agree
	// whenever the cast recorded the day's draw, which a cached cast
	// clip implies — so the cast key is the preview key without its
	// marker.
	castKey := strings.TrimPrefix(key, "preview-")

	castTarget := filepath.Join(boardsRoot, "videos", castKey+".mp4")
	if fileExists(castTarget) {
		status.State = "ready"
		status.URL = videoURL(baseURL, castKey)

		return status
	}

	target := filepath.Join(boardsRoot, "videos", key+".mp4")

	status.URL = videoURL(baseURL, key)

	inFlight, failures, unavailable := b.video.encodeState(key)

	switch {
	case fileExists(target):
		status.State = "ready"
	case inFlight || fileExists(target+".tmp"):
		status.State = "encoding"
	case unavailable:
		status.State = "unavailable"
	case failures > 0:
		status.State = "failed"
	default:
		status.State = "missing"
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

	if _, step, err := catalog.lookupViewStep(ViewName(panel.String())); err == nil {
		step.Panel = panel

		return step, nil
	}

	step := defaultViewSettings(panel)
	step.Panel = panel

	return step, nil
}
