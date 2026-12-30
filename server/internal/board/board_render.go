package board

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func (b *BoardService) BoardURL(
	ctx context.Context,
	sessionStart time.Time,
	renderTime time.Time,
	stopNumber string,
) (string, error) {
	return b.BoardURLForTimeline(ctx, BoardRenderRequest{
		SessionStart: sessionStart,
		RenderTime:   renderTime,
		Timeline:     nil,
	}, stopNumber)
}

type boardRenderState struct {
	renderer   BoardRenderer
	baseURL    string
	boardsRoot string
	timeline   *Timeline
}

type BoardRenderRequest struct {
	SessionStart time.Time
	RenderTime   time.Time
	Timeline     *Timeline
	// CalendarID addresses the calendar the board renders; an empty
	// reference renders the calendar panels' no-content state.
	CalendarID calendar.CalendarID
	// Preview marks a workbench render: the day content resolves
	// transiently (no assignment is recorded) and the clip is keyed
	// into the preview namespace, so an alarm cast never reuses it.
	Preview bool
}

func (b *BoardService) BoardURLForTimeline(
	ctx context.Context,
	req BoardRenderRequest,
	stopNumber string,
) (string, error) {
	state, err := b.loadRenderState(req.Timeline)
	if err != nil {
		return "", err
	}

	renderTime := req.RenderTime.Truncate(time.Second)
	sessionStart := req.SessionStart.Truncate(time.Minute)

	if err := ctx.Err(); err != nil {
		return "", err
	}

	if renderTime.Before(sessionStart) {
		return "", errors.New("render time is before board session start")
	}

	view, err := b.buildBoardView(ctx, BoardRenderRequest{
		SessionStart: sessionStart,
		RenderTime:   renderTime,
		Timeline:     state.timeline,
		CalendarID:   req.CalendarID,
	}, stopNumber)
	if err != nil {
		return "", err
	}

	image, err := state.renderer.RenderBoard(ctx, renderTime, view)
	if err != nil {
		return "", fmt.Errorf("rendering board: %w", err)
	}

	session := sessionStart.Format("20060102T1504")
	sessionDir := filepath.Join(state.boardsRoot, session)
	name := fmt.Sprintf("frame-%d.png", renderTime.Unix())

	if err := saveBoardImage(sessionDir, name, image); err != nil {
		return "", err
	}

	pruneOldSessions(state.boardsRoot)

	return fmt.Sprintf("%s/%s/%s", state.baseURL, session, name), nil
}

func (b *BoardService) loadRenderState(timeline *Timeline) (boardRenderState, error) {
	b.mu.Lock()
	state := boardRenderState{
		renderer:   b.renderer,
		baseURL:    b.baseURL,
		boardsRoot: b.boardsRoot,
		timeline:   timeline,
	}
	if state.timeline == nil {
		state.timeline = b.timeline
	}
	b.mu.Unlock()

	if state.renderer == nil {
		return boardRenderState{}, errors.New("board renderer is not configured")
	}

	if state.baseURL == "" {
		return boardRenderState{}, errors.New("board URL is not configured")
	}

	return state, nil
}

func (b *BoardService) loadTimelineState(timeline *Timeline) (boardRenderState, error) {
	b.mu.Lock()
	state := boardRenderState{
		boardsRoot: b.boardsRoot,
		baseURL:    b.baseURL,
		timeline:   timeline,
	}
	if state.timeline == nil {
		state.timeline = b.timeline
	}
	b.mu.Unlock()

	if state.timeline == nil {
		return boardRenderState{}, errors.New("board timeline is not configured")
	}

	return state, nil
}

func (b *BoardService) buildBoardView(
	ctx context.Context,
	req BoardRenderRequest,
	stopNumber string,
) (display.BoardView, error) {
	slot := req.Timeline.At(req.SessionStart, req.RenderTime)

	view := display.BoardView{Panel: slot.Panel}

	switch slot.Panel {
	case display.PanelBus, display.PanelBusMap, display.PanelBusProgress:
		if err := b.populateBusView(ctx, &view, req, stopNumber); err != nil {
			return display.BoardView{}, err
		}
	case display.PanelCalendarCountdown, display.PanelCalendarGrid,
		display.PanelCalendarReveal, display.PanelCalendarContent:
		b.populateCalendarView(ctx, &view, req)
	}

	return view, nil
}

// populateBusView fills the bus panels of a board view: departures,
// map, and progress.
func (b *BoardService) populateBusView(
	ctx context.Context,
	view *display.BoardView,
	req BoardRenderRequest,
	stopNumber string,
) error {
	slot := req.Timeline.At(req.SessionStart, req.RenderTime)

	switch view.Panel {
	case display.PanelBus:
		departures, err := b.loadBusDepartures(ctx, stopNumber, req.RenderTime)
		if err != nil {
			return fmt.Errorf("loading bus departures: %w", err)
		}
		view.Departures = departures
	case display.PanelBusMap:
		mapBoard, err := b.loadBusMap(stopNumber, req.RenderTime)
		if err != nil {
			return fmt.Errorf("loading bus map: %w", err)
		}
		view.Map = mapBoard
	case display.PanelBusProgress:
		progress, err := b.loadBusProgress(stopNumber, req.RenderTime, slot.Tick)
		if err != nil {
			return fmt.Errorf("loading bus progress: %w", err)
		}
		view.Progress = progress
	}

	return nil
}

// populateCalendarView fills the calendar panels of a board view when
// a calendar source is configured; without one the panels keep their
// zero value.
func (b *BoardService) populateCalendarView(
	ctx context.Context,
	view *display.BoardView,
	req BoardRenderRequest,
) {
	if b.calendar == nil {
		return
	}

	slot := req.Timeline.At(req.SessionStart, req.RenderTime)

	switch view.Panel {
	case display.PanelCalendarCountdown:
		remaining := req.Timeline.StepRemaining(req.SessionStart, req.RenderTime, slot)
		view.Calendar = b.calendar.CountdownView(ctx, req.CalendarID, req.RenderTime, remaining)
	case display.PanelCalendarGrid:
		view.Calendar = b.calendar.GridView(ctx, req.CalendarID, req.RenderTime)
	case display.PanelCalendarReveal:
		stage := min(
			int(req.Timeline.StepElapsed(req.SessionStart, req.RenderTime, slot)/degradedVideoRefresh),
			calendarRevealStages-1,
		)
		view.Calendar = b.calendar.RevealView(ctx, req.CalendarID, req.RenderTime, stage)
	case display.PanelCalendarContent:
		view.Calendar = b.calendar.ContentView(ctx, req.CalendarID, req.RenderTime)
	}
}

const calendarRevealStages = 4
