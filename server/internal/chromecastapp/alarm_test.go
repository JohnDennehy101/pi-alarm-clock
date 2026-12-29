package chromecastapp

import (
	"context"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
)

// fakeAlarmRepository records the alarm handed to Create.
type fakeAlarmRepository struct {
	created *alarm.Alarm
}

func (r *fakeAlarmRepository) Create(
	ctx context.Context,
	a *alarm.Alarm,
) error {
	r.created = a
	return nil
}

func (r *fakeAlarmRepository) Get(
	ctx context.Context,
	id string,
) (*alarm.Alarm, error) {
	return nil, alarm.ErrNotFound
}

func (r *fakeAlarmRepository) List(
	ctx context.Context,
) ([]alarm.Alarm, error) {
	return nil, nil
}

func (r *fakeAlarmRepository) Update(
	ctx context.Context,
	a *alarm.Alarm,
) error {
	r.created = a
	return nil
}

func (r *fakeAlarmRepository) Delete(
	ctx context.Context,
	id string,
) error {
	return nil
}

type sonosOptionalCase struct {
	name    string
	sonos   alarm.SonosSettings
	wantErr string
}

func TestAlarmServiceCreateSonosOptional(t *testing.T) {
	tests := []sonosOptionalCase{
		{
			name:  "disabled sonos saves without a target or station",
			sonos: alarm.SonosSettings{Enabled: false},
		},
		{
			name:  "disabled sonos skips all sonos validation",
			sonos: alarm.SonosSettings{Enabled: false, Volume: 200},
		},
		{
			name: "enabled sonos still requires a target ID",
			sonos: alarm.SonosSettings{
				Enabled: true,
				Target:  alarm.SonosTarget{Type: alarm.TargetSpeaker},
				Source:  alarm.AudioSource{Type: alarm.SourceRadio, URI: "http://x"},
			},
			wantErr: "sonos target ID is required",
		},
		{
			name: "enabled sonos still requires a station",
			sonos: alarm.SonosSettings{
				Enabled: true,
				Target:  alarm.SonosTarget{Type: alarm.TargetGroup, ID: "group-1"},
				Source:  alarm.AudioSource{Type: alarm.SourceRadio},
			},
			wantErr: "radio source URI is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertSonosOptionalCreate(t, tt)
		})
	}
}

func assertSonosOptionalCreate(t *testing.T, tt sonosOptionalCase) {
	t.Helper()

	repo := &fakeAlarmRepository{}
	service := alarmapp.NewService(repo, nil, nil)

	a := &alarm.Alarm{
		Name:    "test",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Sonos:   tt.sonos,
	}

	err := service.Create(context.Background(), a)

	if tt.wantErr != "" {
		if err == nil || err.Error() != tt.wantErr {
			t.Fatalf("Create error = %v, want %q", err, tt.wantErr)
		}

		if repo.created != nil {
			t.Error("the repository should not receive an invalid alarm")
		}

		return
	}

	if err != nil {
		t.Fatalf("Create error = %v, want nil", err)
	}

	if repo.created == nil {
		t.Fatal("the repository did not receive the alarm")
	}
}
