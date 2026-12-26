package api

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// calendarView is the JSON projection of a stored calendar row: the
// list surface shows every calendar with its type, the alarms whose
// board cast references it, and its content summary.
type calendarView struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Type      string              `json:"type"`
	StartDate string              `json:"startDate"`
	EndDate   string              `json:"endDate"`
	Alarms    []calendarAlarmView `json:"alarms"`
	Summary   calendarSummary     `json:"summary"`
}

// calendarAlarmView is an alarm whose board cast references a calendar.
type calendarAlarmView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// calendarSummary counts the content a calendar holds; a calendar with
// no pool or entries reports zeros rather than failing.
type calendarSummary struct {
	PoolItems   int `json:"poolItems"`
	Entries     int `json:"entries"`
	Assignments int `json:"assignments"`
}

// calendarEntryView is one pinned entry: the media link is optional,
// so an entry naming no media item carries only its message.
type calendarEntryView struct {
	Date    string `json:"date"`
	MediaID string `json:"mediaId,omitempty"`
	Message string `json:"message"`
}

// calendarAssignmentView maps one date to a media item.
type calendarAssignmentView struct {
	Date    string `json:"date"`
	MediaID string `json:"mediaId"`
}

// calendarDayView is the addressed calendar's read of one date: the
// pinned entry wins over the existing assignment, and available marks
// whether the date falls inside the calendar's range. wouldDraw
// reports the media the pool draw would pick for an in-range date with
// no entry or assignment, without recording the draw.
type calendarDayView struct {
	Date       string                  `json:"date"`
	Available  bool                    `json:"available"`
	Entry      *calendarEntryView      `json:"entry,omitempty"`
	Assignment *calendarAssignmentView `json:"assignment,omitempty"`
	WouldDraw  *calendarAssignmentView `json:"wouldDraw,omitempty"`
}

// calendarPayload is the create/update request body: the name, the
// type (advent or standard), the inclusive range, and the ordered pool
// of media IDs.
type calendarPayload struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	StartDate string   `json:"startDate"`
	EndDate   string   `json:"endDate"`
	Pool      []string `json:"pool"`
}

func (a *API) listCalendars(w http.ResponseWriter, r *http.Request) {
	calendars, err := a.services.Calendars.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": calendarViewsOf(calendars)})
}

// getCalendar answers the addressed calendar with its type,
// referencing alarms, and ordered pool, the one read that exposes pool
// membership: the list surface carries only content counts, and the
// app's edit-variant builder prefills from this answer. An unknown id
// answers 404.
func (a *API) getCalendar(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	calendar, err := a.services.Calendars.Get(id)
	if err != nil {
		writeCalendarError(w, err, "")

		return
	}

	pool, err := a.services.Calendars.Pool(id)
	if err != nil {
		writeCalendarError(w, err, "")

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":        calendar.ID,
		"name":      calendar.Name,
		"type":      calendar.Type,
		"startDate": calendar.StartDate,
		"endDate":   calendar.EndDate,
		"alarms":    calendarAlarmViewsOf(calendar.Alarms),
		"pool":      pool,
	})
}

// createCalendar stores a new calendar with its pool, answering 201
// with the stored calendar. A validation refusal (an empty name, an
// inverted range, an unknown media ID) answers 400 naming the
// offending field; a taken name answers 409.
func (a *API) createCalendar(w http.ResponseWriter, r *http.Request) {
	var request calendarPayload
	if !decodeBody(w, r, &request) {
		return
	}

	startDate, endDate, ok := validateCalendarRange(w, request)
	if !ok {
		return
	}

	calendar, err := a.services.Calendars.Create(
		request.Name, request.Type, startDate, endDate, request.Pool,
	)
	if err != nil {
		writeCalendarError(w, err, "pool carries an unknown media item")

		return
	}

	writeJSON(w, http.StatusCreated, calendarViewOf(calendar))
}

// updateCalendar replaces a calendar's name, range, and pool, answering
// 200 with the stored calendar. An unknown id answers 404.
func (a *API) updateCalendar(w http.ResponseWriter, r *http.Request) {
	var request calendarPayload
	if !decodeBody(w, r, &request) {
		return
	}

	startDate, endDate, ok := validateCalendarRange(w, request)
	if !ok {
		return
	}

	calendar, err := a.services.Calendars.Update(
		r.PathValue("id"), request.Name, request.Type, startDate, endDate, request.Pool,
	)
	if err != nil {
		writeCalendarError(w, err, "pool carries an unknown media item")

		return
	}

	writeJSON(w, http.StatusOK, calendarViewOf(calendar))
}

// deleteCalendar removes a calendar and cascades its content,
// answering 204. The database refuses the delete while an alarm
// references the calendar; that refusal answers 409. An unknown id
// answers 404.
func (a *API) deleteCalendar(w http.ResponseWriter, r *http.Request) {
	err := a.services.Calendars.Delete(r.PathValue("id"))
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, database.ErrCalendarReferenced):
		writeError(w, http.StatusConflict, calendarReferencedMessage(a.services.Calendars, r.PathValue("id")))
	case errors.Is(err, database.ErrCalendarNotFound):
		writeError(w, http.StatusNotFound, "calendar not found")
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

// calendarReferencedMessage explains the refused delete, naming the
// alarms that block it. The refusal keeps the calendar stored, so the
// lookup resolves; a failed lookup falls back to the generic wording.
func calendarReferencedMessage(repo *database.CalendarRepository, id string) string {
	generic := "the calendar cannot be deleted while alarms reference it"

	calendar, err := repo.Get(id)
	if err != nil {
		return generic
	}

	names := make([]string, 0, len(calendar.Alarms))
	for _, alarm := range calendar.Alarms {
		names = append(names, alarm.Name)
	}

	return fmt.Sprintf("%s: %s", generic, strings.Join(names, ", "))
}

// calendarDay answers the addressed calendar's content for one date:
// the pinned entry, else the existing assignment, else the would-draw
// — the media the pool draw picks for an unassigned in-range date,
// reported transiently so reading the day never records an assignment.
// The orchestration lives in the application service; this handler
// parses the request and projects the result.
func (a *API) calendarDay(w http.ResponseWriter, r *http.Request) {
	value := r.URL.Query().Get("date")
	if value == "" {
		writeError(w, http.StatusBadRequest, "date query parameter is required")

		return
	}

	date, ok := parseCalendarISODate(w, "date", value)
	if !ok {
		return
	}

	result, err := a.dayService().DayView(r.PathValue("id"), date)
	if err != nil {
		writeCalendarError(w, err, "")

		return
	}

	view := calendarDayView{
		Date:      result.Date,
		Available: result.StartDate <= result.Date && result.Date <= result.EndDate,
	}

	if result.Entry != nil {
		view.Entry = &calendarEntryView{
			Date:    result.Date,
			MediaID: result.Entry.MediaID,
			Message: result.Entry.Message,
		}
	}

	if result.Assignment != nil {
		view.Assignment = &calendarAssignmentView{
			Date:    result.Date,
			MediaID: result.Assignment.MediaID,
		}
	}

	if result.WouldDraw != nil {
		view.WouldDraw = &calendarAssignmentView{
			Date:    result.Date,
			MediaID: result.WouldDraw.MediaID,
		}
	}

	writeJSON(w, http.StatusOK, view)
}

// putCalendarEntry pins (or re-pins) the addressed calendar's entry for
// a date. The entry carries a mediaId, not a filename; an empty mediaId
// stores the entry with no media link. An unknown media ID answers 400
// naming mediaId.
func (a *API) putCalendarEntry(w http.ResponseWriter, r *http.Request) {
	date, ok := parseCalendarISODate(w, "date", r.PathValue("date"))
	if !ok {
		return
	}

	var request struct {
		MediaID string `json:"mediaId"`
		Message string `json:"message"`
	}
	if !decodeBody(w, r, &request) {
		return
	}

	err := a.services.Calendars.SetEntry(
		r.PathValue("id"), date, request.MediaID, request.Message,
	)
	if err != nil {
		writeCalendarError(w, err, "mediaId names an unknown media item")

		return
	}

	writeJSON(w, http.StatusOK, calendarEntryView{
		Date:    date,
		MediaID: request.MediaID,
		Message: request.Message,
	})
}

// deleteCalendarEntry unpins the addressed calendar's entry for a date,
// answering 204. A date with no entry answers 404.
func (a *API) deleteCalendarEntry(w http.ResponseWriter, r *http.Request) {
	date, ok := parseCalendarISODate(w, "date", r.PathValue("date"))
	if !ok {
		return
	}

	err := a.services.Calendars.DeleteEntry(r.PathValue("id"), date)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, database.ErrCalendarEntryNotFound):
		writeError(w, http.StatusNotFound, "no entry pinned for that date")
	case errors.Is(err, database.ErrCalendarNotFound):
		writeError(w, http.StatusNotFound, "calendar not found")
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func (a *API) listCalendarAssignments(w http.ResponseWriter, r *http.Request) {
	assignments, err := a.services.Calendars.ListAssignments(r.PathValue("id"))
	if err != nil {
		writeCalendarError(w, err, "")

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"assignments": calendarAssignmentViewsOf(assignments),
	})
}

// putCalendarAssignments swaps the addressed calendar's whole
// assignment set (date to mediaId) in one write, answering 200 with
// the resulting list. An unknown media ID answers 400.
func (a *API) putCalendarAssignments(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Assignments map[string]string `json:"assignments"`
	}
	if !decodeBody(w, r, &request) {
		return
	}

	for date := range request.Assignments {
		if _, ok := parseCalendarISODate(w, "date", date); !ok {
			return
		}
	}

	err := a.services.Calendars.ReplaceAssignments(
		r.PathValue("id"), request.Assignments,
	)
	if err != nil {
		writeCalendarError(w, err, "assignments carry an unknown media item")

		return
	}

	assignments, err := a.services.Calendars.ListAssignments(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"assignments": calendarAssignmentViewsOf(assignments),
	})
}

// proposeRandomAssignments answers the addressed calendar's random
// proposal: the date-to-media mapping the pool sweep draws for the
// calendar's range, in the assignments' list shape. Nothing is
// recorded — applying the proposal is a client-side decision made
// through the assignment PUT. An unknown id answers 404.
func (a *API) proposeRandomAssignments(w http.ResponseWriter, r *http.Request) {
	proposal, err := a.services.Calendar.RandomAssignments(r.PathValue("id"))
	if err != nil {
		writeCalendarError(w, err, "")

		return
	}

	dates := make([]string, 0, len(proposal))
	for date := range proposal {
		dates = append(dates, date)
	}
	sort.Strings(dates)

	views := make([]calendarAssignmentView, 0, len(dates))
	for _, date := range dates {
		views = append(views, calendarAssignmentView{Date: date, MediaID: proposal[date]})
	}

	writeJSON(w, http.StatusOK, map[string]any{"assignments": views})
}

// writeCalendarError maps a calendar repository error to its HTTP
// answer. unknownMedia names the field for the repository's generic
// unknown-media refusal, which is identical across the pool, entry, and
// assignment surfaces.
func writeCalendarError(w http.ResponseWriter, err error, unknownMedia string) {
	writeMappedError(w, err, []errorMapping{
		{err: database.ErrCalendarNotFound, status: http.StatusNotFound, message: "calendar not found"},
		{err: database.ErrCalendarReferenced, status: http.StatusConflict, message: "the calendar cannot be deleted while alarms reference it"},
		{err: database.ErrCalendarNameTaken, status: http.StatusConflict, message: "name is already taken"},
		{err: database.ErrCalendarEmptyName, status: http.StatusBadRequest, message: "name cannot be empty"},
		{err: database.ErrCalendarInvalidType, status: http.StatusBadRequest, message: `type must be "advent" or "standard"`},
		{err: database.ErrCalendarInvalidRange, status: http.StatusBadRequest, message: "endDate must not precede startDate"},
		{err: database.ErrCalendarUnknownMedia, status: http.StatusBadRequest, message: unknownMedia},
	}, http.StatusInternalServerError, "")
}

// validateCalendarRange checks the payload's date fields before the
// repository call, naming the offending field in the 400's message. It
// returns the normalized dates and false once a response is written.
func validateCalendarRange(w http.ResponseWriter, request calendarPayload) (string, string, bool) {
	startDate, ok := parseCalendarISODate(w, "startDate", request.StartDate)
	if !ok {
		return "", "", false
	}

	endDate, ok := parseCalendarISODate(w, "endDate", request.EndDate)
	if !ok {
		return "", "", false
	}

	if startDate > endDate {
		writeError(w, http.StatusBadRequest, "endDate must not precede startDate")

		return "", "", false
	}

	return startDate, endDate, true
}

// parseCalendarISODate validates one date-valued field, naming it in
// the 400's message. It returns the normalized date and false once a
// response is written.
func parseCalendarISODate(w http.ResponseWriter, field, value string) (string, bool) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf(
			"%s %q: expected date YYYY-MM-DD", field, value,
		))

		return "", false
	}

	return parsed.Format("2006-01-02"), true
}

func calendarViewsOf(calendars []database.Calendar) []calendarView {
	views := make([]calendarView, 0, len(calendars))
	for _, calendar := range calendars {
		views = append(views, calendarViewOf(calendar))
	}

	return views
}

func calendarViewOf(calendar database.Calendar) calendarView {
	return calendarView{
		ID:        calendar.ID,
		Name:      calendar.Name,
		Type:      calendar.Type,
		StartDate: calendar.StartDate,
		EndDate:   calendar.EndDate,
		Alarms:    calendarAlarmViewsOf(calendar.Alarms),
		Summary: calendarSummary{
			PoolItems:   calendar.Summary.PoolItems,
			Entries:     calendar.Summary.Entries,
			Assignments: calendar.Summary.Assignments,
		},
	}
}

// calendarAlarmViewsOf always yields a non-nil slice, so a calendar
// referenced by no alarm answers an empty list rather than null.
func calendarAlarmViewsOf(alarms []database.CalendarAlarm) []calendarAlarmView {
	views := make([]calendarAlarmView, 0, len(alarms))
	for _, alarm := range alarms {
		views = append(views, calendarAlarmView{ID: alarm.ID, Name: alarm.Name})
	}

	return views
}

func calendarAssignmentViewsOf(assignments []database.CalendarAssignment) []calendarAssignmentView {
	views := make([]calendarAssignmentView, 0, len(assignments))
	for _, assignment := range assignments {
		views = append(views, calendarAssignmentView{
			Date:    assignment.Date,
			MediaID: assignment.MediaID,
		})
	}

	return views
}

// videoBoard returns the calendar video board seam when set, falling
// back to the production BoardService.
func (a *API) videoBoard() calendarVideoBoard {
	if a.calendarVideoBoard != nil {
		return a.calendarVideoBoard
	}

	return a.services.Board
}

// dayService returns the calendar day seam when set, falling back to
// the production CalendarService.
func (a *API) dayService() calendarDayService {
	if a.calendarDaySvc != nil {
		return a.calendarDaySvc
	}

	return a.services.Calendar
}

// renderCalendarVideo starts the encode of the addressed calendar's
// workbench clip for the panel and date query parameters on a context
// detached from the request, and answers 202 with the clip's status
// instead of holding the request for the encode. The render resolves
// the date's content transiently, so previewing records no assignment.
// An unknown calendar answers 404; a bad panel or date answers 400.
func (a *API) renderCalendarVideo(w http.ResponseWriter, r *http.Request) {
	panel, at, err := calendarVideoTarget(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	calendar, err := a.services.Calendars.Get(r.PathValue("id"))
	if err != nil {
		writeCalendarError(w, err, "")

		return
	}

	status, err := a.videoBoard().StartPreviewVideoRender(
		r.Context(), calendar.ID, panel, at,
	)
	if err != nil {
		if errors.Is(err, app.ErrVideoUnavailable) {
			writeError(w, http.StatusServiceUnavailable, err.Error())
		} else {
			writeError(w, http.StatusInternalServerError, err.Error())
		}

		return
	}

	writeJSON(w, http.StatusAccepted, status)
}

// calendarVideoStatus answers the cache state of the addressed
// calendar's workbench clip for the panel and date query parameters.
// An unknown calendar answers 404; a bad panel or date answers 400.
func (a *API) calendarVideoStatus(w http.ResponseWriter, r *http.Request) {
	panel, at, err := calendarVideoTarget(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	calendar, err := a.services.Calendars.Get(r.PathValue("id"))
	if err != nil {
		writeCalendarError(w, err, "")

		return
	}

	status, err := a.videoBoard().VideoPreviewStatus(calendar.ID, panel, at)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, status)
}

// castCalendarVideo casts the addressed calendar's finished clip for
// the panel and date query parameters to the paired Chromecast device.
// Only a ready clip casts: a clip that is encoding, failed, or missing
// answers 409 naming its state, so the Pi's multi-minute encode can
// never be cast half-finished. An unknown calendar answers 404; a bad
// panel or date answers 400.
func (a *API) castCalendarVideo(w http.ResponseWriter, r *http.Request) {
	panel, at, err := calendarVideoTarget(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	calendar, err := a.services.Calendars.Get(r.PathValue("id"))
	if err != nil {
		writeCalendarError(w, err, "")

		return
	}

	status, err := a.videoBoard().VideoPreviewStatus(calendar.ID, panel, at)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	state := status.State
	if state != "ready" {
		writeError(w, http.StatusConflict, fmt.Sprintf(
			"the clip is %s; only a ready clip can be cast", state,
		))

		return
	}

	clipURL := status.URL

	deviceID, err := a.services.Chromecast.CastVideo(r.Context(), clipURL)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":  "Clip cast to Chromecast",
		"deviceId": deviceID,
		"url":      clipURL,
	})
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
