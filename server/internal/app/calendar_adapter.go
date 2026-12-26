package app

import (
	"errors"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// calendarRepositoryAdapter bridges the concrete database.CalendarRepository
// to the calendar.Repository port, converting between database and calendar
// types. This is a temporary facade during the migration to the calendar
// package.
type calendarRepositoryAdapter struct {
	repo *database.CalendarRepository
}

// NewCalendarRepositoryPort adapts a concrete database.CalendarRepository
// to the calendar.Repository port.
func NewCalendarRepositoryPort(repo *database.CalendarRepository) calendar.Repository {
	return &calendarRepositoryAdapter{repo: repo}
}

func (a *calendarRepositoryAdapter) List() ([]calendar.Calendar, error) {
	cals, err := a.repo.List()
	if err != nil {
		return nil, adaptCalendarError(err)
	}

	result := make([]calendar.Calendar, 0, len(cals))
	for _, c := range cals {
		result = append(result, calendarFromDB(c))
	}

	return result, nil
}

func (a *calendarRepositoryAdapter) Get(id string) (calendar.Calendar, error) {
	c, err := a.repo.Get(id)
	if err != nil {
		return calendar.Calendar{}, adaptCalendarError(err)
	}

	return calendarFromDB(c), nil
}

func (a *calendarRepositoryAdapter) Create(
	name, calendarType, startDate, endDate string,
	pool []string,
) (calendar.Calendar, error) {
	c, err := a.repo.Create(name, calendarType, startDate, endDate, pool)
	if err != nil {
		return calendar.Calendar{}, adaptCalendarError(err)
	}

	return calendarFromDB(c), nil
}

func (a *calendarRepositoryAdapter) Update(
	id, name, calendarType, startDate, endDate string,
	pool []string,
) (calendar.Calendar, error) {
	c, err := a.repo.Update(id, name, calendarType, startDate, endDate, pool)
	if err != nil {
		return calendar.Calendar{}, adaptCalendarError(err)
	}

	return calendarFromDB(c), nil
}

func (a *calendarRepositoryAdapter) Delete(id string) error {
	return adaptCalendarError(a.repo.Delete(id))
}

func (a *calendarRepositoryAdapter) Pool(calendarID string) ([]string, error) {
	pool, err := a.repo.Pool(calendarID)
	if err != nil {
		return nil, adaptCalendarError(err)
	}

	return pool, nil
}

func (a *calendarRepositoryAdapter) ListEntries(calendarID string) ([]calendar.Entry, error) {
	entries, err := a.repo.ListEntries(calendarID)
	if err != nil {
		return nil, adaptCalendarError(err)
	}

	result := make([]calendar.Entry, 0, len(entries))
	for _, e := range entries {
		result = append(result, calendar.Entry{
			Date:     e.Date,
			MediaID:  e.MediaID,
			HasMedia: e.HasMedia,
			Message:  e.Message,
		})
	}

	return result, nil
}

func (a *calendarRepositoryAdapter) SetEntry(calendarID, date, mediaID, message string) error {
	return adaptCalendarError(a.repo.SetEntry(calendarID, date, mediaID, message))
}

func (a *calendarRepositoryAdapter) DeleteEntry(calendarID, date string) error {
	return adaptCalendarError(a.repo.DeleteEntry(calendarID, date))
}

func (a *calendarRepositoryAdapter) ListAssignments(calendarID string) ([]calendar.Assignment, error) {
	assignments, err := a.repo.ListAssignments(calendarID)
	if err != nil {
		return nil, adaptCalendarError(err)
	}

	result := make([]calendar.Assignment, 0, len(assignments))
	for _, as := range assignments {
		result = append(result, calendar.Assignment{
			Date:    as.Date,
			MediaID: as.MediaID,
		})
	}

	return result, nil
}

func (a *calendarRepositoryAdapter) SetAssignment(calendarID, date, mediaID string) error {
	return adaptCalendarError(a.repo.SetAssignment(calendarID, date, mediaID))
}

func (a *calendarRepositoryAdapter) DeleteAssignment(calendarID, date string) error {
	return adaptCalendarError(a.repo.DeleteAssignment(calendarID, date))
}

func (a *calendarRepositoryAdapter) ReplaceAssignments(calendarID string, assignments map[string]string) error {
	return adaptCalendarError(a.repo.ReplaceAssignments(calendarID, assignments))
}

func (a *calendarRepositoryAdapter) DayResolution(calendarID, date string) (calendar.DayResolution, error) {
	r, err := a.repo.DayResolution(calendarID, date)
	if err != nil {
		return calendar.DayResolution{}, adaptCalendarError(err)
	}

	return calendar.DayResolution{
		Entry: calendar.Entry{
			Date:     r.Entry.Date,
			MediaID:  r.Entry.MediaID,
			HasMedia: r.Entry.HasMedia,
			Message:  r.Entry.Message,
		},
		HasEntry: r.HasEntry,
		Assignment: calendar.Assignment{
			Date:    r.Assignment.Date,
			MediaID: r.Assignment.MediaID,
		},
		HasAssignment: r.HasAssignment,
		Pool:          r.Pool,
		HasPool:       r.HasPool,
		Used:          r.Used,
	}, nil
}

// calendarContentAdapter bridges the concrete database.MediaRepository
// to the calendar.ContentStore port.
type calendarContentAdapter struct {
	repo *database.MediaRepository
}

// NewCalendarContentPort adapts a concrete database.MediaRepository to
// the calendar.ContentStore port.
func NewCalendarContentPort(repo *database.MediaRepository) calendar.ContentStore {
	return &calendarContentAdapter{repo: repo}
}

func (a *calendarContentAdapter) StoredPaths(id string) (original, thumbnail string, err error) {
	return a.repo.StoredPaths(id)
}

func calendarFromDB(c database.Calendar) calendar.Calendar {
	alarms := make([]calendar.Alarm, 0, len(c.Alarms))
	for _, a := range c.Alarms {
		alarms = append(alarms, calendar.Alarm{ID: a.ID, Name: a.Name})
	}

	return calendar.Calendar{
		ID:        c.ID,
		Name:      c.Name,
		Type:      c.Type,
		StartDate: c.StartDate,
		EndDate:   c.EndDate,
		Alarms:    alarms,
		Summary: calendar.Summary{
			PoolItems:   c.Summary.PoolItems,
			Entries:     c.Summary.Entries,
			Assignments: c.Summary.Assignments,
		},
	}
}

func adaptCalendarError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, database.ErrCalendarNotFound):
		return calendar.ErrNotFound
	case errors.Is(err, database.ErrCalendarNameTaken):
		return calendar.ErrNameTaken
	case errors.Is(err, database.ErrCalendarEmptyName):
		return calendar.ErrEmptyName
	case errors.Is(err, database.ErrCalendarInvalidRange):
		return calendar.ErrInvalidRange
	case errors.Is(err, database.ErrCalendarInvalidType):
		return calendar.ErrInvalidType
	case errors.Is(err, database.ErrCalendarReferenced):
		return calendar.ErrReferenced
	case errors.Is(err, database.ErrCalendarUnknownMedia):
		return calendar.ErrUnknownMedia
	case errors.Is(err, database.ErrCalendarEntryNotFound):
		return calendar.ErrEntryNotFound
	case errors.Is(err, database.ErrCalendarAssignmentNotFound):
		return calendar.ErrAssignmentNotFound
	default:
		return err
	}
}
