package scheduler

import (
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// testLocation is a fixed UTC-offset zone; tests never use time.Local so
// results are deterministic regardless of the host's timezone.
func testLocation() *time.Location {
	return time.FixedZone("TEST", 0)
}

// nextOccurrenceCase is one NextOccurrence scenario: the alarm and
// reference moment in, the expected occurrence out.
type nextOccurrenceCase struct {
	name     string
	alarm    alarm.Alarm
	now      time.Time
	wantTime time.Time
	wantOK   bool
}

// nextOccurrenceRefusedCases answers the scenarios where no occurrence
// is ever returned: disabled alarms, malformed times, dates already
// past, and alarms with no matching days. Reference times are UTC (the
// TEST zone has zero offset, so they match).
func nextOccurrenceRefusedCases() []nextOccurrenceCase {
	wedNoon := time.Date(2024, 6, 5, 12, 0, 0, 0, time.UTC) // Wednesday
	pastDate := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

	return []nextOccurrenceCase{
		{
			name:   "disabled alarm never fires",
			alarm:  alarm.Alarm{Enabled: false, Time: "07:00"},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name:   "nil location never fires",
			alarm:  alarm.Alarm{Enabled: true, Time: "07:00"},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name:   "invalid time hour out of range",
			alarm:  alarm.Alarm{Enabled: true, Time: "25:00"},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name:   "invalid time missing minutes component",
			alarm:  alarm.Alarm{Enabled: true, Time: "7"},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name:   "invalid time empty string",
			alarm:  alarm.Alarm{Enabled: true, Time: ""},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name:   "invalid time minute out of range",
			alarm:  alarm.Alarm{Enabled: true, Time: "07:60"},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name: "date in the past never fires",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "07:00",
				Date:    &pastDate,
			},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name: "no matching days (empty list) never fires",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "07:00",
			},
			now:    wedNoon,
			wantOK: false,
		},
	}
}

// nextOccurrenceDateCases answers the one-shot date scenarios: a date
// today whose time is still ahead fires today, one already past does
// not, and a future date fires on its own date.
func nextOccurrenceDateCases(loc *time.Location) []nextOccurrenceCase {
	wedNoon := time.Date(2024, 6, 5, 12, 0, 0, 0, time.UTC) // Wednesday
	tomorrow := time.Date(2024, 6, 6, 0, 0, 0, 0, time.UTC)
	todayDate := time.Date(2024, 6, 5, 0, 0, 0, 0, time.UTC)

	return []nextOccurrenceCase{
		{
			name: "date today with time later than now fires today",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "18:30",
				Date:    &todayDate,
			},
			now:      wedNoon,
			wantTime: time.Date(2024, 6, 5, 18, 30, 0, 0, loc),
			wantOK:   true,
		},
		{
			name: "date today with time earlier than now does not fire",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "09:00",
				Date:    &todayDate,
			},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name: "date in the future fires on its own date",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "05:30",
				Date:    &tomorrow,
			},
			now:      wedNoon,
			wantTime: time.Date(2024, 6, 6, 5, 30, 0, 0, loc),
			wantOK:   true,
		},
	}
}

// nextOccurrenceWeekdayCases answers the repeating weekday scenarios.
func nextOccurrenceWeekdayCases(loc *time.Location) []nextOccurrenceCase {
	wedNoon := time.Date(2024, 6, 5, 12, 0, 0, 0, time.UTC) // Wednesday

	return []nextOccurrenceCase{
		{
			// now is Wednesday 2024-06-05 12:00 UTC. This week's Monday
			// (June 3) 07:00 is already past, so the occurrence must roll
			// over to next Monday, June 10.
			// NOTE: Days must use the full lowercase weekday name; see the
			// "abbreviated weekday" case below for the current (buggy)
			// behavior with short names like "mon".
			name: "weekday alarm rolls to next week when this week passed",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "07:00",
				Days:    []alarm.Weekday{"monday"},
			},
			now:      wedNoon,
			wantTime: time.Date(2024, 6, 10, 7, 0, 0, 0, loc),
			wantOK:   true,
		},
		{
			// now is Wednesday noon; a Wednesday 18:00 alarm is later the
			// same day and fires today.
			name: "weekday alarm fires today when time is still ahead",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "18:00",
				Days:    []alarm.Weekday{"wednesday"},
			},
			now:      wedNoon,
			wantTime: time.Date(2024, 6, 5, 18, 0, 0, 0, loc),
			wantOK:   true,
		},
		{
			// Exact-match boundary: NextOccurrence skips candidates with
			// occurrence.Before(now), so an occurrence exactly equal to now
			// is NOT considered in the past and IS returned. This test
			// pins the current behavior (the alarm fires again on the same
			// minute it is already due).
			name: "alarm exactly at now is returned, not treated as past",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "12:00",
				Days:    []alarm.Weekday{"wednesday"},
			},
			now:      wedNoon,
			wantTime: time.Date(2024, 6, 5, 12, 0, 0, 0, loc),
			wantOK:   true,
		},
		{
			// BUG (pinned as current behavior): NextOccurrence keys the
			// weekday map with strings.ToLower(string(day)) — the raw
			// Days value — but compares against occurrence.Weekday().String()
			// ("monday", "tuesday", ...). Abbreviated names like "mon"
			// therefore NEVER match and the alarm never fires.
			name: "abbreviated weekday names never match (current behavior)",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "07:00",
				Days:    []alarm.Weekday{"mon"},
			},
			now:    wedNoon,
			wantOK: false,
		},
		{
			name: "tomorrow morning weekday alarm",
			alarm: alarm.Alarm{
				Enabled: true,
				Time:    "06:45",
				Days:    []alarm.Weekday{"thursday"},
			},
			now:      wedNoon,
			wantTime: time.Date(2024, 6, 6, 6, 45, 0, 0, loc),
			wantOK:   true,
		},
	}
}

func TestNextOccurrence(t *testing.T) {
	loc := testLocation()

	cases := append(nextOccurrenceRefusedCases(), nextOccurrenceDateCases(loc)...)
	cases = append(cases, nextOccurrenceWeekdayCases(loc)...)

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := NextOccurrence(tt.alarm, tt.now, loc)

			if ok != tt.wantOK {
				t.Fatalf("NextOccurrence() ok = %v, want %v", ok, tt.wantOK)
			}
			if !ok {
				if !got.IsZero() {
					t.Errorf("NextOccurrence() returned non-zero time on !ok: %v", got)
				}

				return
			}
			if !got.Equal(tt.wantTime) {
				t.Errorf("NextOccurrence() = %v, want %v", got, tt.wantTime)
			}
		})
	}
}
