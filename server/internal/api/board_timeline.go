package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
)

func (a *API) getBoardTimeline(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.services.Board.TimelineSettings(r.Context()))
}

func (a *API) updateBoardTimelineView(w http.ResponseWriter, r *http.Request) {
	var request boardTimelineViewRequest

	if !decodeBody(w, r, &request) {
		return
	}

	if request.DurationSeconds == nil && request.RefreshSeconds == nil {
		writeError(w, http.StatusBadRequest, "durationSeconds or refreshSeconds is required")
		return
	}

	if err := a.services.Board.UpdateViewSettings(
		r.PathValue("view"),
		request.DurationSeconds,
		request.RefreshSeconds,
	); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, a.services.Board.TimelineSettings(r.Context()))
}

func (a *API) setBoardTimelineOrder(w http.ResponseWriter, r *http.Request) {
	var request boardTimelineOrderRequest

	if !decodeBody(w, r, &request) {
		return
	}

	if len(request.Order) == 0 {
		writeError(w, http.StatusBadRequest, "order is required")
		return
	}

	var viewList []string
	if err := json.Unmarshal(request.Order, &viewList); err == nil {
		a.applyTimelineOrderViews(w, r, viewList)
		return
	}

	a.applyTimelineOrderPreset(w, r, request.Order)
}

func (a *API) applyTimelineOrderViews(w http.ResponseWriter, r *http.Request, views []string) {
	if len(views) == 0 {
		writeError(w, http.StatusBadRequest, "order must contain at least one view")
		return
	}

	if err := a.services.Board.SetTimelineOrderViews(views); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, a.services.Board.TimelineSettings(r.Context()))
}

func (a *API) applyTimelineOrderPreset(w http.ResponseWriter, r *http.Request, rawOrder json.RawMessage) {
	var expr string
	if err := json.Unmarshal(rawOrder, &expr); err != nil {
		writeError(w, http.StatusBadRequest, "order must be a preset name or a list of view names")
		return
	}

	if strings.TrimSpace(expr) == "" {
		writeError(w, http.StatusBadRequest, "order is required")
		return
	}

	if err := a.services.Board.SetTimelineOrder(expr); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, a.services.Board.TimelineSettings(r.Context()))
}

func (a *API) setBoardTimelineIntro(w http.ResponseWriter, r *http.Request) {
	var request boardTimelineIntroRequest

	if !decodeBody(w, r, &request) {
		return
	}

	if request.Intro == nil {
		writeError(w, http.StatusBadRequest, "intro is required (use an empty list to clear)")
		return
	}

	if err := a.services.Board.SetTimelineIntro(*request.Intro); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, a.services.Board.TimelineSettings(r.Context()))
}

func (a *API) listBoardTimelinePresets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, boardTimelinePresetsResponse{
		Presets: a.services.Board.ListPresets(r.Context()),
	})
}

func (a *API) createBoardTimelinePreset(w http.ResponseWriter, r *http.Request) {
	var request boardTimelinePresetCreateRequest

	if !decodeBody(w, r, &request) {
		return
	}

	if strings.TrimSpace(request.Name) == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	a.saveBoardTimelinePreset(w, r, presetWriteRequest{
		name:       request.Name,
		order:      request.Order,
		statusCode: http.StatusCreated,
	}, a.services.Board.CreatePreset)
}

func (a *API) getBoardTimelinePreset(w http.ResponseWriter, r *http.Request) {
	preset, err := a.services.Board.GetPreset(r.Context(), r.PathValue("name"))
	if err != nil {
		writeBoardError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, preset)
}

func (a *API) updateBoardTimelinePreset(w http.ResponseWriter, r *http.Request) {
	var request boardTimelinePresetUpdateRequest

	if !decodeBody(w, r, &request) {
		return
	}

	a.saveBoardTimelinePreset(w, r, presetWriteRequest{
		name:       r.PathValue("name"),
		order:      request.Order,
		statusCode: http.StatusOK,
	}, a.services.Board.UpdatePreset)
}

type presetWriteRequest struct {
	name       string
	order      []string
	statusCode int
}

func (a *API) saveBoardTimelinePreset(
	w http.ResponseWriter,
	r *http.Request,
	req presetWriteRequest,
	save func(ctx context.Context, name string, order []string) error,
) {
	if len(req.order) == 0 {
		writeError(w, http.StatusBadRequest, "order is required")
		return
	}

	if err := save(r.Context(), req.name, req.order); err != nil {
		writeBoardError(w, err)
		return
	}

	preset, err := a.services.Board.GetPreset(r.Context(), req.name)
	if err != nil {
		writeBoardError(w, err)
		return
	}

	writeJSON(w, req.statusCode, preset)
}

func (a *API) deleteBoardTimelinePreset(w http.ResponseWriter, r *http.Request) {
	if err := a.services.Board.DeletePreset(r.Context(), r.PathValue("name")); err != nil {
		writeBoardError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeBoardError(w http.ResponseWriter, err error) {
	writeMappedError(w, err, errorTranslation{
		mappings: []errorMapping{
			{err: board.ErrBoardTimelinePresetExists, status: http.StatusConflict},
			{err: board.ErrBoardTimelinePresetInUse, status: http.StatusConflict},
			{err: board.ErrBoardTimelinePresetNotFound, status: http.StatusNotFound},
		},
		fallbackStatus: http.StatusBadRequest,
	})
}
