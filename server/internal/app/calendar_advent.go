package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"log"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

const adventDays = 24

type DayContent struct {
	Title   string
	Message string
	Image   image.Image
}

// addressedCalendar looks the addressed calendar up by ID. An empty or
// unknown reference resolves to no calendar: the panels render their
// off-season fallbacks.
func (s *CalendarService) addressedCalendar(calendarID string) (database.Calendar, bool) {
	if s.calendars == nil || calendarID == "" {
		return database.Calendar{}, false
	}

	calendar, err := s.calendars.Get(calendarID)
	if err != nil {
		if !errors.Is(err, database.ErrCalendarNotFound) {
			log.Printf("Calendar: reading calendar %q: %v", calendarID, err)
		}

		return database.Calendar{}, false
	}

	return calendar, true
}

// adventActive reports whether "now" falls inside the addressed
// calendar's range, so the doors grid frames the season. With no
// addressed calendar it keeps the historic December 1-24 default, so
// the doors grid still frames the season even before any calendar is
// addressed.
func (s *CalendarService) adventActive(calendarID string, now time.Time) bool {
	if calendar, ok := s.addressedCalendar(calendarID); ok {
		today := now.Format("2006-01-02")

		return today >= calendar.StartDate && today <= calendar.EndDate
	}

	return now.Month() == time.December && now.Day() <= adventDays
}

// DayContent resolves what the board panels show for "now" against the
// addressed calendar: its pinned entry first, then its recorded
// assignment, then a no-repeat shuffle draw from its pool recorded as
// an assignment row. A date outside the addressed calendar's range —
// or an empty or unknown reference — resolves to no content, so the
// panels render their off-season fallbacks.
func (s *CalendarService) DayContent(
	ctx context.Context,
	calendarID string,
	now time.Time,
) (*DayContent, error) {
	// The draw reads the used set, picks, and records in one step; the
	// mutex keeps concurrent renders from drawing the same date twice.
	s.drawMu.Lock()
	defer s.drawMu.Unlock()

	calendar, ok := s.addressedCalendar(calendarID)
	if !ok {
		return nil, nil
	}

	date := now.Format("2006-01-02")

	if date < calendar.StartDate || date > calendar.EndDate {
		return nil, nil
	}

	resolution, err := s.calendars.DayResolution(calendar.ID, date)
	if err != nil {
		return nil, fmt.Errorf(
			"resolving calendar %q day %s: %w", calendar.Name, date, err,
		)
	}

	if resolution.HasEntry {
		mediaID := ""
		if resolution.Entry.HasMedia {
			mediaID = resolution.Entry.MediaID
		}

		return s.contentFor(now, resolution.Entry.Message, mediaID)
	}

	if resolution.HasAssignment {
		return s.contentFor(now, "", resolution.Assignment.MediaID)
	}

	available := make([]string, 0, len(resolution.Pool))
	for _, mediaID := range resolution.Pool {
		if !resolution.Used[mediaID] {
			available = append(available, mediaID)
		}
	}

	if len(available) == 0 {
		log.Printf(
			"Calendar: content pool exhausted for calendar %q on %s; no content",
			calendar.Name, date,
		)

		return nil, nil
	}

	// Modulo in uint64 space: the hash of a calendar ID and date can
	// exceed the signed int range.
	chosen := available[int(sumHash(calendar.ID+date)%uint64(len(available)))]

	if err := s.calendars.SetAssignment(calendar.ID, date, chosen); err != nil {
		return nil, err
	}

	return s.contentFor(now, "", chosen)
}

// contentKeyFor reports the identity of the content a date resolves to
// against the addressed calendar, for the video cache key: the pinned
// entry's media and message, or the assignment's media. Call it after
// DayContent so any pool draw for the date is already recorded. Empty
// when the date resolves to no content.
func (s *CalendarService) contentKeyFor(calendarID, date string) string {
	calendar, ok := s.addressedCalendar(calendarID)
	if !ok {
		return ""
	}

	if date < calendar.StartDate || date > calendar.EndDate {
		return ""
	}

	resolution, err := s.calendars.DayResolution(calendar.ID, date)
	if err != nil {
		log.Printf(
			"Calendar: resolving content key for %s: %v", date, err,
		)

		return ""
	}

	switch {
	case resolution.HasEntry:
		return resolution.Entry.MediaID + "|" + resolution.Entry.Message
	case resolution.HasAssignment:
		return resolution.Assignment.MediaID
	default:
		return ""
	}
}

func (s *CalendarService) contentFor(
	now time.Time,
	message string,
	mediaID string,
) (*DayContent, error) {
	content := &DayContent{Title: ordinalDay(now), Message: message}

	if mediaID == "" {
		return content, nil
	}

	img, err := s.mediaImage(mediaID)
	if err != nil {
		return nil, err
	}

	content.Image = img

	return content, nil
}

// mediaImage decodes a library media item's stored original through the
// normalised board-canvas cache.
func (s *CalendarService) mediaImage(mediaID string) (image.Image, error) {
	original, _, err := s.media.StoredPaths(mediaID)
	if err != nil {
		return nil, fmt.Errorf("media item %q: %w", mediaID, err)
	}

	return s.normalisedImage(original)
}

// ordinalDay renders a date's day-of-month as its board title, with the
// English ordinal suffix ("December 7th").
func ordinalDay(now time.Time) string {
	day := now.Day()

	suffix := "th"
	switch {
	case day%10 == 1 && day != 11:
		suffix = "st"
	case day%10 == 2 && day != 12:
		suffix = "nd"
	case day%10 == 3 && day != 13:
		suffix = "rd"
	}

	return fmt.Sprintf("%s %d%s", now.Format("January"), day, suffix)
}

func sumHash(value string) uint64 {
	var sum uint64

	for i := 0; i < len(value); i++ {
		sum = sum*31 + uint64(value[i])
	}

	return sum
}
