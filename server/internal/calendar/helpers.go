package calendar

import (
	"fmt"
	"time"
)

// SumHash computes a simple string hash used for deterministic pool draws
// and cache keys. Exported for the board video pipeline and festive lighting.
func SumHash(value string) uint64 {
	return sumHash(value)
}

func sumHash(value string) uint64 {
	var sum uint64

	for i := 0; i < len(value); i++ {
		sum = sum*31 + uint64(value[i])
	}

	return sum
}

// --- Pure helpers ---

// datesInRange lists every date from start to end inclusive, one per
// day, in "2006-01-02" form.
func datesInRange(start, end CalendarDate) ([]CalendarDate, error) {
	from, err := time.Parse("2006-01-02", string(start))
	if err != nil {
		return nil, fmt.Errorf("parsing start date %q: %w", start, err)
	}

	to, err := time.Parse("2006-01-02", string(end))
	if err != nil {
		return nil, fmt.Errorf("parsing end date %q: %w", end, err)
	}

	var dates []CalendarDate
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		dates = append(dates, CalendarDate(day.Format("2006-01-02")))
	}

	return dates, nil
}

func seedUint64(seed []byte) uint64 {
	var value uint64
	for _, b := range seed {
		value = value<<8 | uint64(b)
	}

	return value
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
