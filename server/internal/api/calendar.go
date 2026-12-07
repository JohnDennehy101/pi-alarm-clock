package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func (a *API) getCalendarConfig(w http.ResponseWriter, r *http.Request) {
	settings, err := a.services.Calendar.ConfigSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, settings)
}

func (a *API) updateCalendarImages(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Advent string `json:"adventImages"`
	}

	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if request.Advent == "" {
		writeError(w, http.StatusBadRequest, "adventImages is required")

		return
	}

	if err := a.services.Calendar.UpdateImagesDir(request.Advent); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	settings, err := a.services.Calendar.ConfigSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, settings)
}

func (a *API) calendarDay(w http.ResponseWriter, r *http.Request) {
	day := time.Now()

	if value := r.URL.Query().Get("date"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")

			return
		}

		day = parsed
	}

	writeJSON(w, http.StatusOK, a.services.Calendar.DayStatus(day))
}

func (a *API) putCalendarEntry(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Image   string `json:"image"`
		Message string `json:"message"`
	}

	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	date := r.PathValue("date")

	if err := a.services.Calendar.SetEntry(date, request.Image, request.Message); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, a.services.Calendar.DayStatus(parseCalendarDate(date)))
}

func (a *API) deleteCalendarEntry(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")

	if err := a.services.Calendar.DeleteEntry(date); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listAdventAssignments(w http.ResponseWriter, r *http.Request) {
	assignments, err := a.services.Calendar.AdventAssignments(r.URL.Query().Get("season"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, assignments)
}

func (a *API) putAdventAssignment(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Image string `json:"image"`
	}

	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if request.Image == "" {
		writeError(w, http.StatusBadRequest, "image is required")

		return
	}

	previous, err := a.services.Calendar.ReassignAdventImage(
		r.PathValue("date"),
		request.Image,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"date":     r.PathValue("date"),
		"image":    request.Image,
		"previous": previous,
	})
}

func parseCalendarDate(value string) time.Time {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Now()
	}

	return parsed
}

func (a *API) renderCalendarVideo(w http.ResponseWriter, r *http.Request) {
	panel, at, err := calendarVideoTarget(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	url, err := a.services.Board.RenderVideoForPanel(r.Context(), panel, at)
	if err != nil {
		writeError(w, http.StatusAccepted, "video is warming up: "+err.Error())

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"panel": panel.String(),
		"url":   url,
	})
}

func (a *API) calendarVideoStatus(w http.ResponseWriter, r *http.Request) {
	panel, at, err := calendarVideoTarget(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	status, err := a.services.Board.VideoStatusForPanel(panel, at)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, status)
}

func calendarVideoTarget(r *http.Request) (display.Panel, time.Time, error) {
	at := time.Now()

	if value := r.URL.Query().Get("date"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return display.PanelCalendarReveal, at, err
		}

		at = parsed.Add(7 * time.Hour)
	}

	raw := r.URL.Query().Get("panel")
	if raw == "" {
		raw = "calendar.reveal"
	}

	if raw != "calendar.reveal" && raw != "calendar.countdown" {
		return display.PanelCalendarReveal, at, fmt.Errorf(
			"panel %q does not render a calendar video",
			raw,
		)
	}

	panel, err := display.ParsePanel(raw)
	if err != nil {
		return display.PanelCalendarReveal, at, err
	}

	return panel, at, nil
}
