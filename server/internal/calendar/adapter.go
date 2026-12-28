package calendar

import (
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

func (a *repositoryAdapter) List() ([]Calendar, error) {
	cals, err := a.repo.List()
	if err != nil {
		return nil, adaptError(err)
	}

	result := make([]Calendar, 0, len(cals))
	for _, c := range cals {
		result = append(result, fromDB(c))
	}

	return result, nil
}

func (a *repositoryAdapter) Get(id string) (Calendar, error) {
	c, err := a.repo.Get(id)
	if err != nil {
		return Calendar{}, adaptError(err)
	}

	return fromDB(c), nil
}

func (a *repositoryAdapter) Create(draft CalendarDraft) (Calendar, error) {
	c, err := a.repo.Create(
		draft.Name, draft.Type, draft.StartDate, draft.EndDate, draft.Pool,
	)
	if err != nil {
		return Calendar{}, adaptError(err)
	}

	return fromDB(c), nil
}

func (a *repositoryAdapter) Update(id string, draft CalendarDraft) (Calendar, error) {
	c, err := a.repo.Update(
		id, draft.Name, draft.Type, draft.StartDate, draft.EndDate, draft.Pool,
	)
	if err != nil {
		return Calendar{}, adaptError(err)
	}

	return fromDB(c), nil
}

func (a *repositoryAdapter) Delete(id string) error {
	return adaptError(a.repo.Delete(id))
}

func (a *repositoryAdapter) Pool(calendarID string) ([]string, error) {
	pool, err := a.repo.Pool(calendarID)
	if err != nil {
		return nil, adaptError(err)
	}

	return pool, nil
}

func (a *repositoryAdapter) ListEntries(calendarID string) ([]Entry, error) {
	entries, err := a.repo.ListEntries(calendarID)
	if err != nil {
		return nil, adaptError(err)
	}

	result := make([]Entry, 0, len(entries))
	for _, e := range entries {
		result = append(result, Entry{
			Date:     e.Date,
			MediaID:  e.MediaID,
			HasMedia: e.HasMedia,
			Message:  e.Message,
		})
	}

	return result, nil
}

func (a *repositoryAdapter) SetEntry(calendarID, date, mediaID, message string) error {
	return adaptError(a.repo.SetEntry(calendarID, date, mediaID, message))
}

func (a *repositoryAdapter) DeleteEntry(calendarID, date string) error {
	return adaptError(a.repo.DeleteEntry(calendarID, date))
}

func (a *repositoryAdapter) ListAssignments(calendarID string) ([]Assignment, error) {
	assignments, err := a.repo.ListAssignments(calendarID)
	if err != nil {
		return nil, adaptError(err)
	}

	result := make([]Assignment, 0, len(assignments))
	for _, as := range assignments {
		result = append(result, Assignment{
			Date:    as.Date,
			MediaID: as.MediaID,
		})
	}

	return result, nil
}

func (a *repositoryAdapter) SetAssignment(calendarID, date, mediaID string) error {
	return adaptError(a.repo.SetAssignment(calendarID, date, mediaID))
}

func (a *repositoryAdapter) DeleteAssignment(calendarID, date string) error {
	return adaptError(a.repo.DeleteAssignment(calendarID, date))
}

func (a *repositoryAdapter) ReplaceAssignments(calendarID string, assignments map[string]string) error {
	return adaptError(a.repo.ReplaceAssignments(calendarID, assignments))
}

func (a *repositoryAdapter) DayResolution(calendarID, date string) (DayResolution, error) {
	r, err := a.repo.DayResolution(calendarID, date)
	if err != nil {
		return DayResolution{}, adaptError(err)
	}

	return DayResolution{
		Entry: Entry{
			Date:     r.Entry.Date,
			MediaID:  r.Entry.MediaID,
			HasMedia: r.Entry.HasMedia,
			Message:  r.Entry.Message,
		},
		HasEntry: r.HasEntry,
		Assignment: Assignment{
			Date:    r.Assignment.Date,
			MediaID: r.Assignment.MediaID,
		},
		HasAssignment: r.HasAssignment,
		Pool:          r.Pool,
		HasPool:       r.HasPool,
		Used:          r.Used,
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

func (a *contentAdapter) StoredPaths(id string) (original, thumbnail string, err error) {
	return a.repo.StoredPaths(id)
}

func fromDB(c database.Calendar) Calendar {
	alarms := make([]Alarm, 0, len(c.Alarms))
	for _, a := range c.Alarms {
		alarms = append(alarms, Alarm{ID: a.ID, Name: a.Name})
	}

	return Calendar{
		ID:        c.ID,
		Name:      c.Name,
		Type:      c.Type,
		StartDate: c.StartDate,
		EndDate:   c.EndDate,
		Alarms:    alarms,
		Summary: Summary{
			PoolItems:   c.Summary.PoolItems,
			Entries:     c.Summary.Entries,
			Assignments: c.Summary.Assignments,
		},
	}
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
