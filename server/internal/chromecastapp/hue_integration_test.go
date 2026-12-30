package chromecastapp

import (
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// TestTimelineHasCalendarIntro verifies that the chromecast service
// detects calendar steps in a timeline intro. This is an integration
// test because timelineHasCalendarIntro lives in chromecast.go and
// operates on Timeline types from timeline.go.
func TestTimelineHasCalendarIntro(t *testing.T) {
	withCalendar := &board.Timeline{Intro: []board.TimelineStep{
		{Panel: display.PanelCalendarCountdown, Kind: board.StepKindVideo},
		{Panel: display.PanelWeather},
	}}
	if !TimelineHasCalendarIntro(withCalendar) {
		t.Fatal("intro with a calendar step not detected")
	}

	without := &board.Timeline{Intro: []board.TimelineStep{
		{Panel: display.PanelWeather},
	}}
	if TimelineHasCalendarIntro(without) {
		t.Fatal("intro without calendar steps reported as calendar intro")
	}

	if TimelineHasCalendarIntro(nil) {
		t.Fatal("nil timeline reported as calendar intro")
	}
}
