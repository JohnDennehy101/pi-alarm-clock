package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var (
	ErrCalendarNotFound           = errors.New("calendar not found")
	ErrCalendarNameTaken          = errors.New("calendar name already taken")
	ErrCalendarEmptyName          = errors.New("calendar name cannot be empty")
	ErrCalendarInvalidRange       = errors.New("calendar end date precedes start date")
	ErrCalendarInvalidType        = errors.New("calendar type must be advent or standard")
	ErrCalendarReferenced         = errors.New("calendar is referenced by an alarm")
	ErrCalendarUnknownMedia       = errors.New("calendar references an unknown media item")
	ErrCalendarEntryNotFound      = errors.New("calendar entry not found")
	ErrCalendarAssignmentNotFound = errors.New("calendar assignment not found")
)

// The two calendar types the type column's CHECK accepts.
const (
	CalendarTypeAdvent   = "advent"
	CalendarTypeStandard = "standard"
)

// CalendarSummary counts the content a calendar holds; the list surface
// shows it so a calendar with no pool or entries reports empty rather
// than failing.
type CalendarSummary struct {
	PoolItems   int
	Entries     int
	Assignments int
}

// CalendarAlarm is an alarm whose board cast references a calendar.
type CalendarAlarm struct {
	ID   string
	Name string
}

// Calendar is a stored calendar row. Alarms lists the alarms whose
// board cast references it.
type Calendar struct {
	ID        string
	Name      string
	Type      string
	StartDate string
	EndDate   string
	Alarms    []CalendarAlarm
	Summary   CalendarSummary
}

// CalendarDraft is the writable content of a calendar: its name, type,
// date range, and ordered media pool. Create and Update carry it as one
// value instead of a long argument list.
type CalendarDraft struct {
	Name      string
	Type      string
	StartDate string
	EndDate   string
	Pool      []string
}

// CalendarEntry is a pinned entry for one date. An entry's media link
// is optional: an entry naming a missing image keeps its message with
// no media.
type CalendarEntry struct {
	Date     string
	MediaID  string
	HasMedia bool
	Message  string
}

// CalendarAssignment maps one date to a media item.
type CalendarAssignment struct {
	Date    string
	MediaID string
}

// DayResolution is the per-calendar input the content resolution
// derives a date's content from: the pinned entry, the existing
// assignment, and the calendar's pool with the media already drawn into
// assignments (the no-repeat draw's used set).
type DayResolution struct {
	Entry         CalendarEntry
	HasEntry      bool
	Assignment    CalendarAssignment
	HasAssignment bool
	Pool          []string
	HasPool       bool
	Used          map[string]bool
}

// CalendarRepository CRUDs the calendars table and the per-calendar
// content tables (pool, entries, assignments). Calendar-scoped content
// deletes cascade; media references use ON DELETE RESTRICT so content
// mutations naming an unknown media item are refused. Alarms reference
// calendars the same way, so the database refuses deleting a calendar
// an alarm still references.
type CalendarRepository struct {
	db *sql.DB
}

func NewCalendarRepository(db *sql.DB) *CalendarRepository {
	return &CalendarRepository{db: db}
}

// List returns every calendar ordered by name, each with its type,
// the alarms whose board cast references it, and its content summary.
func (r *CalendarRepository) List(ctx context.Context) ([]Calendar, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT c.id, c.name, c.type, c.start_date, c.end_date,
		        (SELECT COUNT(*) FROM calendar_pool p WHERE p.calendar_id = c.id),
		        (SELECT COUNT(*) FROM calendar_entries e WHERE e.calendar_id = c.id),
		        (SELECT COUNT(*) FROM calendar_assignments a WHERE a.calendar_id = c.id)
		 FROM calendars c ORDER BY c.name`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing calendars: %w", err)
	}
	defer func() { _ = rows.Close() }()

	calendars := make([]Calendar, 0)

	for rows.Next() {
		var calendar Calendar

		if err := rows.Scan(
			&calendar.ID, &calendar.Name, &calendar.Type,
			&calendar.StartDate, &calendar.EndDate,
			&calendar.Summary.PoolItems, &calendar.Summary.Entries, &calendar.Summary.Assignments,
		); err != nil {
			return nil, fmt.Errorf("scanning calendar: %w", err)
		}

		calendars = append(calendars, calendar)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating calendars: %w", err)
	}

	alarms, err := r.referencingAlarms(ctx)
	if err != nil {
		return nil, err
	}

	for i := range calendars {
		calendars[i].Alarms = alarms[calendars[i].ID]
	}

	return calendars, nil
}

// referencingAlarms groups the alarms whose board cast references each
// calendar, keyed by calendar ID. Alarms come back ordered by name.
func (r *CalendarRepository) referencingAlarms(ctx context.Context) (map[string][]CalendarAlarm, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT chromecast_calendar_id, id, name FROM alarms
		 WHERE chromecast_calendar_id IS NOT NULL ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing calendar references: %w", err)
	}
	defer func() { _ = rows.Close() }()

	alarms := map[string][]CalendarAlarm{}

	for rows.Next() {
		var (
			calendarID string
			alarm      CalendarAlarm
		)

		if err := rows.Scan(&calendarID, &alarm.ID, &alarm.Name); err != nil {
			return nil, fmt.Errorf("scanning calendar reference: %w", err)
		}

		alarms[calendarID] = append(alarms[calendarID], alarm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating calendar references: %w", err)
	}

	return alarms, nil
}

// Get returns one calendar by ID with the alarms whose board cast
// references it, refusing an unknown id with ErrCalendarNotFound.
func (r *CalendarRepository) Get(ctx context.Context, id string) (Calendar, error) {
	calendar, err := r.get(ctx, id)
	if err != nil {
		return Calendar{}, err
	}

	alarms, err := r.referencingAlarms(ctx)
	if err != nil {
		return Calendar{}, err
	}

	calendar.Alarms = alarms[calendar.ID]

	return calendar, nil
}

// Create inserts a calendar of the draft's type with its ordered media
// pool.
func (r *CalendarRepository) Create(ctx context.Context, draft CalendarDraft) (Calendar, error) {
	normalized, err := normalizeCalendar(draft)
	if err != nil {
		return Calendar{}, err
	}

	id, err := newID()
	if err != nil {
		return Calendar{}, fmt.Errorf("generating calendar id: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Calendar{}, fmt.Errorf("beginning calendar create: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := insertCalendar(ctx, tx, id, normalized); err != nil {
		return Calendar{}, err
	}

	if err := replacePool(ctx, tx, id, normalized.Pool); err != nil {
		return Calendar{}, err
	}

	if err := tx.Commit(); err != nil {
		return Calendar{}, fmt.Errorf("committing calendar create: %w", err)
	}

	calendar, err := r.get(ctx, id)
	if err != nil {
		return Calendar{}, err
	}

	return r.withSummary(ctx, calendar)
}

// Update replaces a calendar's name, type, range, and pool.
func (r *CalendarRepository) Update(ctx context.Context, id string, draft CalendarDraft) (Calendar, error) {
	if _, err := r.get(ctx, id); err != nil {
		return Calendar{}, err
	}

	normalized, err := normalizeCalendar(draft)
	if err != nil {
		return Calendar{}, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Calendar{}, fmt.Errorf("beginning calendar update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`UPDATE calendars SET name = ?, type = ?, start_date = ?, end_date = ? WHERE id = ?`,
		normalized.Name, normalized.Type, normalized.StartDate, normalized.EndDate, id,
	); err != nil {
		return Calendar{}, calendarWriteError(err, "updating calendar")
	}

	if err := replacePool(ctx, tx, id, normalized.Pool); err != nil {
		return Calendar{}, err
	}

	if err := tx.Commit(); err != nil {
		return Calendar{}, fmt.Errorf("committing calendar update: %w", err)
	}

	calendar, err := r.get(ctx, id)
	if err != nil {
		return Calendar{}, err
	}

	return r.withSummary(ctx, calendar)
}

// Delete removes a calendar and cascades its pool, entries, and
// assignments. The media it referenced remains in the library. The
// database refuses the delete while an alarm references the calendar.
func (r *CalendarRepository) Delete(ctx context.Context, id string) error {
	if _, err := r.get(ctx, id); err != nil {
		return err
	}

	result, err := r.db.ExecContext(ctx, `DELETE FROM calendars WHERE id = ?`, id)
	if err != nil {
		// The ON DELETE RESTRICT reference from alarms also refuses
		// deleting a referenced calendar; surface that as a typed error
		// instead of an opaque constraint failure.
		if strings.Contains(err.Error(), foreignKeyViolation) {
			return ErrCalendarReferenced
		}

		return fmt.Errorf("deleting calendar: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted calendar: %w", err)
	}

	if affected == 0 {
		return ErrCalendarNotFound
	}

	return nil
}

// calendarListQuery describes one calendar-scoped list query for
// listCalendarContent: its SQL and the nouns its error messages use —
// listing and iterating name the rows collectively, scanning names one
// row.
type calendarListQuery struct {
	sql      string
	noun     string
	scanNoun string
}

var (
	entriesListQuery = calendarListQuery{
		sql: `SELECT date, media_id, message FROM calendar_entries
			 WHERE calendar_id = ? ORDER BY date`,
		noun:     "entries",
		scanNoun: "entry",
	}
	assignmentsListQuery = calendarListQuery{
		sql: `SELECT date, media_id FROM calendar_assignments
			 WHERE calendar_id = ? ORDER BY date`,
		noun:     "assignments",
		scanNoun: "assignment",
	}
	poolListQuery = calendarListQuery{
		sql: `SELECT media_id FROM calendar_pool
			 WHERE calendar_id = ? ORDER BY position`,
		noun:     "pool",
		scanNoun: "pool",
	}
)

// listCalendarContent runs one calendar-scoped list query: it verifies
// the calendar exists, queries the rows, and scans each into an item
// built by the scan closure, wrapping failures with the query's nouns.
func listCalendarContent[T any](
	ctx context.Context,
	r *CalendarRepository,
	calendarID string,
	list calendarListQuery,
	scan func(rows *sql.Rows, item *T) error,
) ([]T, error) {
	if err := r.ensureExists(ctx, calendarID); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, list.sql, calendarID)
	if err != nil {
		return nil, fmt.Errorf("listing calendar %s: %w", list.noun, err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]T, 0)

	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, fmt.Errorf("scanning calendar %s: %w", list.scanNoun, err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating calendar %s: %w", list.noun, err)
	}

	return items, nil
}

// ListEntries returns a calendar's entries ordered by date.
func (r *CalendarRepository) ListEntries(ctx context.Context, calendarID string) ([]CalendarEntry, error) {
	return listCalendarContent(ctx, r, calendarID, entriesListQuery, func(rows *sql.Rows, entry *CalendarEntry) error {
		var mediaID sql.NullString

		if err := rows.Scan(&entry.Date, &mediaID, &entry.Message); err != nil {
			return err
		}

		entry.MediaID = mediaID.String
		entry.HasMedia = mediaID.Valid

		return nil
	})
}

// calendarContentKind names one kind of dated calendar content — an
// entry or an assignment — for the shared write and delete paths: its
// name in error messages and its not-found sentinel.
type calendarContentKind struct {
	name     string
	notFound error
}

var (
	entryContent      = calendarContentKind{name: "entry", notFound: ErrCalendarEntryNotFound}
	assignmentContent = calendarContentKind{name: "assignment", notFound: ErrCalendarAssignmentNotFound}
)

// SetEntry pins (or re-pins) the entry for a date. An empty mediaID
// stores the entry with no media link.
func (r *CalendarRepository) SetEntry(ctx context.Context, calendarID, date, mediaID, message string) error {
	return r.setCalendarContent(ctx, calendarID, date, entryContent, func(normalized string) error {
		var media any
		if mediaID != "" {
			media = mediaID
		}

		_, err := r.db.ExecContext(ctx,
			`INSERT INTO calendar_entries (calendar_id, date, media_id, message)
			 VALUES (?, ?, ?, ?)
			 ON CONFLICT(calendar_id, date) DO UPDATE SET media_id = excluded.media_id, message = excluded.message`,
			calendarID, normalized, media, message,
		)

		return err
	})
}

// DeleteEntry unpins the entry for a date.
func (r *CalendarRepository) DeleteEntry(ctx context.Context, calendarID, date string) error {
	return r.deleteCalendarContent(
		ctx, calendarID, date,
		`DELETE FROM calendar_entries WHERE calendar_id = ? AND date = ?`,
		entryContent,
	)
}

// ListAssignments returns a calendar's assignments ordered by date.
func (r *CalendarRepository) ListAssignments(ctx context.Context, calendarID string) ([]CalendarAssignment, error) {
	return listCalendarContent(ctx, r, calendarID, assignmentsListQuery, func(rows *sql.Rows, assignment *CalendarAssignment) error {
		return rows.Scan(&assignment.Date, &assignment.MediaID)
	})
}

// SetAssignment records (or replaces) the assignment for a date.
func (r *CalendarRepository) SetAssignment(ctx context.Context, calendarID, date, mediaID string) error {
	return r.setCalendarContent(ctx, calendarID, date, assignmentContent, func(normalized string) error {
		_, err := r.db.ExecContext(ctx,
			`INSERT INTO calendar_assignments (calendar_id, date, media_id)
			 VALUES (?, ?, ?)
			 ON CONFLICT(calendar_id, date) DO UPDATE SET media_id = excluded.media_id`,
			calendarID, normalized, mediaID,
		)

		return err
	})
}

// setCalendarContent runs one dated content write — an entry or an
// assignment upsert — after verifying the calendar exists and
// normalizing the date. The write closure receives the normalized date;
// a failure maps through calendarWriteError naming the content kind.
func (r *CalendarRepository) setCalendarContent(
	ctx context.Context,
	calendarID, date string,
	kind calendarContentKind,
	write func(normalizedDate string) error,
) error {
	if err := r.ensureExists(ctx, calendarID); err != nil {
		return err
	}

	normalized, err := normalizeCalendarDate("date", date)
	if err != nil {
		return err
	}

	if err := write(normalized); err != nil {
		return calendarWriteError(err, fmt.Sprintf("setting calendar %s %s", kind.name, normalized))
	}

	return nil
}

// DeleteAssignment removes the assignment for a date.
func (r *CalendarRepository) DeleteAssignment(ctx context.Context, calendarID, date string) error {
	return r.deleteCalendarContent(
		ctx, calendarID, date,
		`DELETE FROM calendar_assignments WHERE calendar_id = ? AND date = ?`,
		assignmentContent,
	)
}

// deleteCalendarContent removes one dated content row after verifying
// the calendar exists, mapping a write failure and an empty result to
// the content kind's error and not-found sentinel.
func (r *CalendarRepository) deleteCalendarContent(
	ctx context.Context,
	calendarID, date, query string,
	kind calendarContentKind,
) error {
	if err := r.ensureExists(ctx, calendarID); err != nil {
		return err
	}

	result, err := r.db.ExecContext(ctx, query, calendarID, date)
	if err != nil {
		return fmt.Errorf("deleting calendar %s: %w", kind.name, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted calendar %s: %w", kind.name, err)
	}

	if affected == 0 {
		return kind.notFound
	}

	return nil
}

// ReplaceAssignments swaps a calendar's whole assignment set, keyed by
// date to media ID, in one transaction.
func (r *CalendarRepository) ReplaceAssignments(ctx context.Context, calendarID string, assignments map[string]string) error {
	if err := r.ensureExists(ctx, calendarID); err != nil {
		return err
	}

	dates, err := normalizedAssignmentDates(assignments)
	if err != nil {
		return err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning calendar assignment replace: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := replaceAssignmentRows(ctx, tx, calendarID, dates, assignments); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing calendar assignment replace: %w", err)
	}

	return nil
}

// normalizedAssignmentDates normalizes and sorts the assignment map's
// dates, refusing a malformed one.
func normalizedAssignmentDates(assignments map[string]string) ([]string, error) {
	dates := make([]string, 0, len(assignments))
	for date := range assignments {
		normalized, err := normalizeCalendarDate("date", date)
		if err != nil {
			return nil, err
		}

		dates = append(dates, normalized)
	}
	sort.Strings(dates)

	return dates, nil
}

// replaceAssignmentRows clears a calendar's assignments and inserts the
// given dates back in order, looking each date's media ID up in the
// original map by its normalized date.
func replaceAssignmentRows(
	ctx context.Context,
	tx *sql.Tx,
	calendarID string,
	dates []string,
	assignments map[string]string,
) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM calendar_assignments WHERE calendar_id = ?`,
		calendarID,
	); err != nil {
		return fmt.Errorf("clearing calendar assignments: %w", err)
	}

	for _, date := range dates {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO calendar_assignments (calendar_id, date, media_id) VALUES (?, ?, ?)`,
			calendarID, date, assignments[date],
		); err != nil {
			return calendarWriteError(err, fmt.Sprintf("setting calendar assignment %s", date))
		}
	}

	return nil
}

// Pool returns a calendar's pool media IDs in position order.
func (r *CalendarRepository) Pool(ctx context.Context, calendarID string) ([]string, error) {
	return listCalendarContent(ctx, r, calendarID, poolListQuery, func(rows *sql.Rows, mediaID *string) error {
		return rows.Scan(mediaID)
	})
}

// DayResolution gathers the rows the content resolution derives a date's
// content from: the pinned entry, the existing assignment, the ordered
// pool, and the set of media already drawn into assignments.
func (r *CalendarRepository) DayResolution(ctx context.Context, calendarID, date string) (DayResolution, error) {
	if _, err := r.get(ctx, calendarID); err != nil {
		return DayResolution{}, err
	}

	resolution := DayResolution{Used: map[string]bool{}}

	if err := r.readEntry(ctx, calendarID, date, &resolution); err != nil {
		return DayResolution{}, err
	}

	if err := r.readAssignment(ctx, calendarID, date, &resolution); err != nil {
		return DayResolution{}, err
	}

	if err := r.readPool(ctx, calendarID, &resolution); err != nil {
		return DayResolution{}, err
	}

	if err := r.readUsedMedia(ctx, calendarID, &resolution); err != nil {
		return DayResolution{}, err
	}

	return resolution, nil
}

// readEntry loads the pinned entry for a date into the resolution,
// leaving HasEntry false when no entry is pinned.
func (r *CalendarRepository) readEntry(ctx context.Context, calendarID, date string, resolution *DayResolution) error {
	var mediaID sql.NullString
	var message string

	err := r.db.QueryRowContext(ctx,
		`SELECT media_id, message FROM calendar_entries WHERE calendar_id = ? AND date = ?`,
		calendarID, date,
	).Scan(&mediaID, &message)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading calendar entry %s: %w", date, err)
	}

	resolution.Entry = CalendarEntry{
		Date:     date,
		MediaID:  mediaID.String,
		HasMedia: mediaID.Valid,
		Message:  message,
	}
	resolution.HasEntry = true

	return nil
}

// readAssignment loads the existing assignment for a date into the
// resolution, leaving HasAssignment false when none exists.
func (r *CalendarRepository) readAssignment(ctx context.Context, calendarID, date string, resolution *DayResolution) error {
	var mediaID sql.NullString

	err := r.db.QueryRowContext(ctx,
		`SELECT media_id FROM calendar_assignments WHERE calendar_id = ? AND date = ?`,
		calendarID, date,
	).Scan(&mediaID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading calendar assignment %s: %w", date, err)
	}

	resolution.Assignment = CalendarAssignment{Date: date, MediaID: mediaID.String}
	resolution.HasAssignment = true

	return nil
}

// readPool loads the calendar's ordered pool into the resolution.
func (r *CalendarRepository) readPool(ctx context.Context, calendarID string, resolution *DayResolution) error {
	pool, err := r.Pool(ctx, calendarID)
	if err != nil {
		return err
	}

	resolution.Pool = pool
	resolution.HasPool = len(pool) > 0

	return nil
}

// readUsedMedia loads the set of media already drawn into assignments.
func (r *CalendarRepository) readUsedMedia(ctx context.Context, calendarID string, resolution *DayResolution) error {
	assignments, err := r.ListAssignments(ctx, calendarID)
	if err != nil {
		return err
	}

	for _, assignment := range assignments {
		resolution.Used[assignment.MediaID] = true
	}

	return nil
}

func (r *CalendarRepository) get(ctx context.Context, id string) (Calendar, error) {
	var calendar Calendar

	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, type, start_date, end_date FROM calendars WHERE id = ?`,
		id,
	).Scan(&calendar.ID, &calendar.Name, &calendar.Type, &calendar.StartDate, &calendar.EndDate)
	if errors.Is(err, sql.ErrNoRows) {
		return Calendar{}, ErrCalendarNotFound
	}
	if err != nil {
		return Calendar{}, fmt.Errorf("getting calendar: %w", err)
	}

	return calendar, nil
}

// withSummary fills a calendar's content summary with the same counts
// the list reports, so a create or update answer describes the stored
// calendar completely.
func (r *CalendarRepository) withSummary(ctx context.Context, calendar Calendar) (Calendar, error) {
	err := r.db.QueryRowContext(ctx,
		`SELECT (SELECT COUNT(*) FROM calendar_pool p WHERE p.calendar_id = ?),
		        (SELECT COUNT(*) FROM calendar_entries e WHERE e.calendar_id = ?),
		        (SELECT COUNT(*) FROM calendar_assignments a WHERE a.calendar_id = ?)`,
		calendar.ID, calendar.ID, calendar.ID,
	).Scan(
		&calendar.Summary.PoolItems,
		&calendar.Summary.Entries,
		&calendar.Summary.Assignments,
	)
	if err != nil {
		return Calendar{}, fmt.Errorf("summarizing calendar: %w", err)
	}

	return calendar, nil
}

func (r *CalendarRepository) ensureExists(ctx context.Context, id string) error {
	_, err := r.get(ctx, id)

	return err
}

// insertCalendar inserts one calendar row, mapping a duplicate name to
// ErrCalendarNameTaken.
func insertCalendar(ctx context.Context, tx *sql.Tx, id string, draft CalendarDraft) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO calendars (id, name, type, start_date, end_date) VALUES (?, ?, ?, ?, ?)`,
		id, draft.Name, draft.Type, draft.StartDate, draft.EndDate,
	); err != nil {
		return calendarWriteError(err, "creating calendar")
	}

	return nil
}

// replacePool swaps a calendar's pool for the given ordered media IDs.
func replacePool(ctx context.Context, tx *sql.Tx, calendarID string, pool []string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM calendar_pool WHERE calendar_id = ?`,
		calendarID,
	); err != nil {
		return fmt.Errorf("clearing calendar pool: %w", err)
	}

	for position, mediaID := range pool {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO calendar_pool (calendar_id, media_id, position) VALUES (?, ?, ?)`,
			calendarID, mediaID, position,
		); err != nil {
			return calendarWriteError(err, fmt.Sprintf("setting calendar pool position %d", position))
		}
	}

	return nil
}

// calendarWriteError maps a failed calendar or content write: the
// RESTRICT media references refuse rows naming an unknown media item,
// and the calendars.name uniqueness refuses a taken name.
func calendarWriteError(err error, what string) error {
	switch {
	case strings.Contains(err.Error(), foreignKeyViolation):
		return ErrCalendarUnknownMedia
	case strings.Contains(err.Error(), "UNIQUE constraint failed"):
		return ErrCalendarNameTaken
	default:
		return fmt.Errorf("%s: %w", what, err)
	}
}

// normalizeCalendar trims and validates a draft's name, type, and
// range, passing the pool through unchanged.
func normalizeCalendar(draft CalendarDraft) (CalendarDraft, error) {
	draft.Name = strings.TrimSpace(draft.Name)
	if draft.Name == "" {
		return CalendarDraft{}, ErrCalendarEmptyName
	}

	switch draft.Type {
	case CalendarTypeAdvent, CalendarTypeStandard:
	default:
		return CalendarDraft{}, ErrCalendarInvalidType
	}

	start, err := normalizeCalendarDate("start date", draft.StartDate)
	if err != nil {
		return CalendarDraft{}, err
	}

	end, err := normalizeCalendarDate("end date", draft.EndDate)
	if err != nil {
		return CalendarDraft{}, err
	}

	if start > end {
		return CalendarDraft{}, ErrCalendarInvalidRange
	}

	draft.StartDate = start
	draft.EndDate = end

	return draft, nil
}

func normalizeCalendarDate(what, value string) (string, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return "", fmt.Errorf("calendar: %s %q: expected date YYYY-MM-DD", what, value)
	}

	return parsed.Format("2006-01-02"), nil
}
