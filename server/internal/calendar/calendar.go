// Package calendar provides the calendar application service: CRUD,
// day-content resolution, validation, and view construction. It defines
// consumer-owned ports for storage and content, keeping the application
// logic decoupled from concrete infrastructure.
package calendar

import (
	"context"
	"errors"
	"image"
	"time"
)

// Sentinel errors for calendar operations. Infrastructure adapters map
// their own errors to these.
var (
	ErrNotFound           = errors.New("calendar not found")
	ErrNameTaken          = errors.New("calendar name already taken")
	ErrEmptyName          = errors.New("calendar name cannot be empty")
	ErrInvalidRange       = errors.New("calendar end date precedes start date")
	ErrInvalidType        = errors.New("calendar type must be advent or standard")
	ErrReferenced         = errors.New("calendar is referenced by an alarm")
	ErrUnknownMedia       = errors.New("calendar references an unknown media item")
	ErrEntryNotFound      = errors.New("calendar entry not found")
	ErrAssignmentNotFound = errors.New("calendar assignment not found")
	ErrStoreUnavailable   = errors.New("calendar store unavailable")
)

// Calendar types.
const (
	TypeAdvent   CalendarType = "advent"
	TypeStandard CalendarType = "standard"
)

// CalendarID addresses a stored calendar.
type CalendarID string

// MediaID addresses a library media item.
type MediaID string

// CalendarType is a calendar's kind: advent or standard.
type CalendarType string

// CalendarDate is a calendar day in YYYY-MM-DD form. Dates compare
// lexically, so range checks read as plain inequalities.
type CalendarDate string

// Summary counts the content a calendar holds.
type Summary struct {
	PoolItems   int
	Entries     int
	Assignments int
}

// Alarm is an alarm whose board cast references a calendar.
type Alarm struct {
	ID   string
	Name string
}

// CalendarDraft is the writable content of a calendar: its name, type,
// date range, and ordered media pool. Create and Update carry it as one
// value instead of a long argument list.
type CalendarDraft struct {
	Name      string
	Type      CalendarType
	StartDate CalendarDate
	EndDate   CalendarDate
	Pool      []MediaID
}

// Calendar is a stored calendar with its referencing alarms and content
// summary.
type Calendar struct {
	ID        CalendarID
	Name      string
	Type      CalendarType
	StartDate CalendarDate
	EndDate   CalendarDate
	Alarms    []Alarm
	Summary   Summary
}

// Entry is a pinned entry for one date. An entry's media link is
// optional: an entry naming no media item carries only its message.
type Entry struct {
	Date     CalendarDate
	MediaID  MediaID
	HasMedia bool
	Message  string
}

// Assignment maps one date to a media item.
type Assignment struct {
	Date    CalendarDate
	MediaID MediaID
}

// DayResolution is the per-calendar input the content resolution derives
// a date's content from: the pinned entry, the existing assignment, and
// the calendar's pool with the media already drawn into assignments.
type DayResolution struct {
	Entry         Entry
	HasEntry      bool
	Assignment    Assignment
	HasAssignment bool
	Pool          []MediaID
	HasPool       bool
	Used          map[MediaID]bool
}

// Repository is the consumer-owned port for calendar storage.
// Infrastructure adapters (for example the SQLite-backed repository)
// implement this interface.
type Repository interface {
	List(ctx context.Context) ([]Calendar, error)
	Get(ctx context.Context, id CalendarID) (Calendar, error)
	Create(ctx context.Context, draft CalendarDraft) (Calendar, error)
	Update(ctx context.Context, id CalendarID, draft CalendarDraft) (Calendar, error)
	Delete(ctx context.Context, id CalendarID) error
	Pool(ctx context.Context, calendarID CalendarID) ([]MediaID, error)
	ListEntries(ctx context.Context, calendarID CalendarID) ([]Entry, error)
	SetEntry(ctx context.Context, calendarID CalendarID, date CalendarDate, mediaID MediaID, message string) error
	DeleteEntry(ctx context.Context, calendarID CalendarID, date CalendarDate) error
	ListAssignments(ctx context.Context, calendarID CalendarID) ([]Assignment, error)
	SetAssignment(ctx context.Context, calendarID CalendarID, date CalendarDate, mediaID MediaID) error
	DeleteAssignment(ctx context.Context, calendarID CalendarID, date CalendarDate) error
	ReplaceAssignments(ctx context.Context, calendarID CalendarID, assignments map[CalendarDate]MediaID) error
	DayResolution(ctx context.Context, calendarID CalendarID, date CalendarDate) (DayResolution, error)
}

// ContentStore is the consumer-owned port for loading media content
// (images) referenced by calendar entries and assignments.
type ContentStore interface {
	StoredPaths(ctx context.Context, id MediaID) (original, thumbnail string, err error)
}

// DayContent is the resolved content for one calendar day: the display
// title, optional message, and optional image.
type DayContent struct {
	Title   string
	Message string
	Image   image.Image
}

// DayResult is the application-layer answer for one calendar day: the
// calendar's range, the pinned entry, the recorded assignment, and the
// transient would-draw.
type DayResult struct {
	CalendarID CalendarID
	Date       CalendarDate
	StartDate  CalendarDate
	EndDate    CalendarDate
	Entry      *DayEntry
	Assignment *DayAssignment
	WouldDraw  *DayAssignment
}

// DayEntry is a pinned entry on a calendar day.
type DayEntry struct {
	MediaID MediaID
	Message string
}

// DayAssignment maps a date to a media item, used for both recorded
// assignments and the transient would-draw.
type DayAssignment struct {
	MediaID MediaID
}

// ValidateRange checks that startDate does not precede endDate,
// returning an error naming the problem.
func ValidateRange(startDate, endDate CalendarDate) error {
	start, err := time.Parse("2006-01-02", string(startDate))
	if err != nil {
		return errors.New("startDate: expected date YYYY-MM-DD")
	}

	end, err := time.Parse("2006-01-02", string(endDate))
	if err != nil {
		return errors.New("endDate: expected date YYYY-MM-DD")
	}

	if start.After(end) {
		return ErrInvalidRange
	}

	return nil
}

// NormalizeDate parses and reformats a date string to YYYY-MM-DD form.
func NormalizeDate(value string) (CalendarDate, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return "", errors.New("expected date YYYY-MM-DD")
	}

	return CalendarDate(parsed.Format("2006-01-02")), nil
}
