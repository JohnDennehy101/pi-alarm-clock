package chromecastapp

import (
	"testing"
	"time"
)

func TestBoardSessionStart(t *testing.T) {
	got := boardSessionStart(time.Time{})
	now := time.Now()
	if got.Before(now.Truncate(time.Minute)) || got.After(now.Add(time.Minute)) {
		t.Errorf("boardSessionStart(zero) = %v, want the current minute %v", got, now)
	}

	sessionStart := time.Date(2026, 12, 14, 7, 0, 17, 0, time.UTC)
	if got := boardSessionStart(sessionStart); !got.Equal(sessionStart.Truncate(time.Minute)) {
		t.Errorf("boardSessionStart(%v) = %v, want %v", sessionStart, got, sessionStart.Truncate(time.Minute))
	}
}
