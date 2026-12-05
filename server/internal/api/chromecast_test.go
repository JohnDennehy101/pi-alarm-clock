package api

import (
	"testing"
	"time"
)

func TestParseBoardSessionStart(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Time
		wantErr bool
	}{
		{name: "empty means now", value: "", want: time.Time{}},
		{
			name:  "clock time today",
			value: "07:00",
			want:  todayAt(7, 0, 0),
		},
		{
			name:  "clock time with seconds",
			value: "07:02:30",
			want:  todayAt(7, 2, 30),
		},
		{
			name:  "date and time",
			value: "2026-12-14 07:00",
			want: time.Date(
				2026, 12, 14, 7, 0, 0, 0, time.Local,
			),
		},
		{
			name:  "date and time with seconds",
			value: "2026-12-14 07:00:15",
			want: time.Date(
				2026, 12, 14, 7, 0, 15, 0, time.Local,
			),
		},
		{
			name:  "RFC3339",
			value: "2026-12-14T07:00:00Z",
			want: time.Date(
				2026, 12, 14, 7, 0, 0, 0, time.UTC,
			),
		},
		{name: "invalid", value: "yesterday", wantErr: true},
		{name: "date only rejected", value: "2026-12-14", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseBoardSessionStart(tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseBoardSessionStart(%q) = %v, want error", tt.value, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("parseBoardSessionStart(%q) failed: %v", tt.value, err)
			}

			if !got.Equal(tt.want) {
				t.Errorf("parseBoardSessionStart(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func todayAt(hour, minute, second int) time.Time {
	now := time.Now()

	return time.Date(
		now.Year(), now.Month(), now.Day(),
		hour, minute, second, 0, time.Local,
	)
}
