package calendar

import (
	"context"
	"errors"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// repositoryAdapter bridges the concrete database.CalendarRepository
// to the calendar.Repository port, converting between database and calendar
// types.
type repositoryAdapter struct {
	repo *database.CalendarRepository
}

// NewRepositoryPort adapts a concrete database.CalendarRepository
// to the Repository port.
func NewRepositoryPort(repo *database.CalendarRepository) Repository {
	return &repositoryAdapter{repo: repo}
}

func (a *repositoryAdapter) List(ctx context.Context) ([]Calendar, error) {
	cals, err := a.repo.List(ctx)
	if err != nil {
		return nil, adaptError(err)
	}

	result := make([]Calendar, 0, len(cals))
	for _, c := range cals {
		result = append(result, fromDB(c))
	}

	return result, nil
}

func (a *repositoryAdapter) Get(ctx context.Context, id CalendarID) (Calendar, error) {
	c, err := a.repo.Get(ctx, string(id))
	if err != nil {
		return Calendar{}, adaptError(err)
	}

	return fromDB(c), nil
}

func (a *repositoryAdapter) Create(ctx context.Context, draft CalendarDraft) (Calendar, error) {
	c, err := a.repo.Create(ctx, toDBDraft(draft))
	if err != nil {
		return Calendar{}, adaptError(err)
	}

	return fromDB(c), nil
}

func (a *repositoryAdapter) Update(ctx context.Context, id CalendarID, draft CalendarDraft) (Calendar, error) {
	c, err := a.repo.Update(ctx, string(id), toDBDraft(draft))
	if err != nil {
		return Calendar{}, adaptError(err)
	}

	return fromDB(c), nil
}

func (a *repositoryAdapter) Delete(ctx context.Context, id CalendarID) error {
	return adaptError(a.repo.Delete(ctx, string(id)))
}

func (a *repositoryAdapter) Pool(ctx context.Context, calendarID CalendarID) ([]MediaID, error) {
	pool, err := a.repo.Pool(ctx, string(calendarID))
	if err != nil {
		return nil, adaptError(err)
	}

	return mediaIDsOf(pool), nil
}

func (a *repositoryAdapter) ListEntries(ctx context.Context, calendarID CalendarID) ([]Entry, error) {
	entries, err := a.repo.ListEntries(ctx, string(calendarID))
	if err != nil {
		return nil, adaptError(err)
	}

	result := make([]Entry, 0, len(entries))
	for _, e := range entries {
		result = append(result, Entry{
			Date:     CalendarDate(e.Date),
			MediaID:  MediaID(e.MediaID),
			HasMedia: e.HasMedia,
			Message:  e.Message,
		})
	}

	return result, nil
}

func (a *repositoryAdapter) SetEntry(ctx context.Context, calendarID CalendarID, date CalendarDate, mediaID MediaID, message string) error {
	return adaptError(a.repo.SetEntry(ctx, string(calendarID), string(date), string(mediaID), message))
}

func (a *repositoryAdapter) DeleteEntry(ctx context.Context, calendarID CalendarID, date CalendarDate) error {
	return adaptError(a.repo.DeleteEntry(ctx, string(calendarID), string(date)))
}

func (a *repositoryAdapter) ListAssignments(ctx context.Context, calendarID CalendarID) ([]Assignment, error) {
	assignments, err := a.repo.ListAssignments(ctx, string(calendarID))
	if err != nil {
		return nil, adaptError(err)
	}

	result := make([]Assignment, 0, len(assignments))
	for _, as := range assignments {
		result = append(result, Assignment{
			Date:    CalendarDate(as.Date),
			MediaID: MediaID(as.MediaID),
		})
	}

	return result, nil
}

func (a *repositoryAdapter) SetAssignment(ctx context.Context, calendarID CalendarID, date CalendarDate, mediaID MediaID) error {
	return adaptError(a.repo.SetAssignment(ctx, string(calendarID), string(date), string(mediaID)))
}

func (a *repositoryAdapter) DeleteAssignment(ctx context.Context, calendarID CalendarID, date CalendarDate) error {
	return adaptError(a.repo.DeleteAssignment(ctx, string(calendarID), string(date)))
}

func (a *repositoryAdapter) ReplaceAssignments(ctx context.Context, calendarID CalendarID, assignments map[CalendarDate]MediaID) error {
	return adaptError(a.repo.ReplaceAssignments(ctx, string(calendarID), assignmentStringsOf(assignments)))
}

func (a *repositoryAdapter) DayResolution(ctx context.Context, calendarID CalendarID, date CalendarDate) (DayResolution, error) {
	r, err := a.repo.DayResolution(ctx, string(calendarID), string(date))
	if err != nil {
		return DayResolution{}, adaptError(err)
	}

	return DayResolution{
		Entry: Entry{
			Date:     CalendarDate(r.Entry.Date),
			MediaID:  MediaID(r.Entry.MediaID),
			HasMedia: r.Entry.HasMedia,
			Message:  r.Entry.Message,
		},
		HasEntry: r.HasEntry,
		Assignment: Assignment{
			Date:    CalendarDate(r.Assignment.Date),
			MediaID: MediaID(r.Assignment.MediaID),
		},
		HasAssignment: r.HasAssignment,
		Pool:          mediaIDsOf(r.Pool),
		HasPool:       r.HasPool,
		Used:          usedSetOf(r.Used),
	}, nil
}

// contentAdapter bridges the concrete database.MediaRepository
// to the ContentStore port.
type contentAdapter struct {
	repo *database.MediaRepository
}

// NewContentPort adapts a concrete database.MediaRepository to
// the ContentStore port.
func NewContentPort(repo *database.MediaRepository) ContentStore {
	return &contentAdapter{repo: repo}
}

func (a *contentAdapter) StoredPaths(ctx context.Context, id MediaID) (original, thumbnail string, err error) {
	return a.repo.StoredPaths(ctx, string(id))
}

// toDBDraft converts the port's calendar draft to the database
// repository's draft, mirroring fromDB's row conversion.
func toDBDraft(draft CalendarDraft) database.CalendarDraft {
	return database.CalendarDraft{
		Name:      draft.Name,
		Type:      string(draft.Type),
		StartDate: string(draft.StartDate),
		EndDate:   string(draft.EndDate),
		Pool:      mediaStringsOf(draft.Pool),
	}
}

func fromDB(c database.Calendar) Calendar {
	alarms := make([]Alarm, 0, len(c.Alarms))
	for _, a := range c.Alarms {
		alarms = append(alarms, Alarm{ID: a.ID, Name: a.Name})
	}

	return Calendar{
		ID:        CalendarID(c.ID),
		Name:      c.Name,
		Type:      CalendarType(c.Type),
		StartDate: CalendarDate(c.StartDate),
		EndDate:   CalendarDate(c.EndDate),
		Alarms:    alarms,
		Summary: Summary{
			PoolItems:   c.Summary.PoolItems,
			Entries:     c.Summary.Entries,
			Assignments: c.Summary.Assignments,
		},
	}
}

// mediaIDsOf converts database media ID strings to the port's MediaID
// type, preserving order.
func mediaIDsOf(ids []string) []MediaID {
	result := make([]MediaID, len(ids))
	for i, id := range ids {
		result[i] = MediaID(id)
	}

	return result
}

// mediaStringsOf converts MediaIDs to the plain strings the database
// repository accepts, preserving order.
func mediaStringsOf(ids []MediaID) []string {
	result := make([]string, len(ids))
	for i, id := range ids {
		result[i] = string(id)
	}

	return result
}

// assignmentStringsOf converts the port's date-to-media map to the
// plain string map the database repository accepts.
func assignmentStringsOf(assignments map[CalendarDate]MediaID) map[string]string {
	result := make(map[string]string, len(assignments))
	for date, mediaID := range assignments {
		result[string(date)] = string(mediaID)
	}

	return result
}

// usedSetOf converts the database's used-media set to the port's
// MediaID-keyed set.
func usedSetOf(used map[string]bool) map[MediaID]bool {
	result := make(map[MediaID]bool, len(used))
	for id, drawn := range used {
		result[MediaID(id)] = drawn
	}

	return result
}

// errorMapping pairs a database sentinel error with the calendar port
// error it surfaces as. adaptError walks the list in order, so the
// first matching pair wins, exactly like the switch it replaces.
var errorMappings = []struct {
	db   error
	port error
}{
	{database.ErrCalendarNotFound, ErrNotFound},
	{database.ErrCalendarNameTaken, ErrNameTaken},
	{database.ErrCalendarEmptyName, ErrEmptyName},
	{database.ErrCalendarInvalidRange, ErrInvalidRange},
	{database.ErrCalendarInvalidType, ErrInvalidType},
	{database.ErrCalendarReferenced, ErrReferenced},
	{database.ErrCalendarUnknownMedia, ErrUnknownMedia},
	{database.ErrCalendarEntryNotFound, ErrEntryNotFound},
	{database.ErrCalendarAssignmentNotFound, ErrAssignmentNotFound},
}

// adaptError maps a database error to its calendar port equivalent,
// passing through nil and unrecognised errors unchanged.
func adaptError(err error) error {
	for _, mapping := range errorMappings {
		if errors.Is(err, mapping.db) {
			return mapping.port
		}
	}

	return err
}
