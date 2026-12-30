package alarmapp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// Executor fires alarms by orchestrating the device service ports. Each
// port is optional: a nil port with the corresponding alarm setting
// enabled produces a configuration error; a nil port with the setting
// disabled is a no-op.
type Executor struct {
	sonos      SonosPlayer
	hue        HueLighting
	kasa       KasaPlugControl
	chromecast ChromecastBoardCast
}

// NewExecutor builds the alarm executor around the device service ports.
func NewExecutor(
	sonos SonosPlayer,
	hue HueLighting,
	kasa KasaPlugControl,
	chromecast ChromecastBoardCast,
) *Executor {
	return &Executor{
		sonos:      sonos,
		hue:        hue,
		kasa:       kasa,
		chromecast: chromecast,
	}
}

// StartLighting begins the Hue wake-up lighting ramp in the background.
func (e *Executor) StartLighting(
	ctx context.Context,
	a alarm.Alarm,
) error {
	if !a.Hue.Enabled {
		return nil
	}

	if e.hue == nil {
		return errors.New("hue is enabled but Hue service is not configured")
	}

	go func() {
		if err := e.hue.RunWakeUpLighting(ctx, a.Hue); err != nil {
			log.Printf(
				"alarm %s: Hue wake-up lighting failed: %v",
				a.ID,
				err,
			)
		}
	}()

	return nil
}

// StartPlugControl switches every plug selected on the alarm on when
// it fires. Plugs are switched sequentially in the background so slow
// or unreachable plugs never block the scheduler or the alarm's other
// actions; per-plug failures are logged and the remaining plugs are
// still switched.
func (e *Executor) StartPlugControl(
	ctx context.Context,
	a alarm.Alarm,
) error {
	if !a.Kasa.Enabled {
		return nil
	}

	if e.kasa == nil {
		return errors.New("kasa is enabled but Kasa service is not configured")
	}

	go func() {
		for _, plugID := range a.Kasa.PlugIDs {
			if err := e.kasa.SwitchOn(ctx, plugID); err != nil {
				log.Printf(
					"alarm %s: switching Kasa plug %s on failed: %v",
					a.ID,
					plugID,
					err,
				)
			}
		}
	}()

	return nil
}

// StartBoardDisplay begins the Chromecast board cast in the background.
func (e *Executor) StartBoardDisplay(
	ctx context.Context,
	a alarm.Alarm,
) error {
	if !a.Chromecast.Enabled {
		return nil
	}

	if e.chromecast == nil {
		return errors.New("chromecast is enabled but Chromecast service is not configured")
	}

	go func() {
		// A panic inside the cast client must never take down the API
		// server; log and let the alarm board end instead.
		defer recoverCastPanic("alarm board display")

		if err := e.chromecast.RunBoardCast(ctx, BoardCastParams{
			DeviceID:      a.Chromecast.DeviceID,
			WindowMinutes: a.Chromecast.DisplayDurationMinutes,
			Preset:        a.Chromecast.BoardTimelinePreset,
			Order:         a.Chromecast.BoardTimeline,
			Intro:         a.Chromecast.BoardIntro,
			IntroDuration: BoardIntroDuration(a.Chromecast),
			CalendarID:    a.Chromecast.CalendarID,
		}); err != nil {
			log.Printf(
				"alarm %s: displaying Chromecast board failed: %v",
				a.ID,
				err,
			)
		}
	}()

	return nil
}

// StartAudio begins Sonos playback, setting the initial volume and
// optionally ramping to the target volume in the background.
func (e *Executor) StartAudio(
	ctx context.Context,
	a alarm.Alarm,
) error {
	if !a.Sonos.Enabled {
		return nil
	}

	if e.sonos == nil {
		return errors.New("sonos service is not configured")
	}

	if err := e.setInitialVolume(ctx, a); err != nil {
		return err
	}

	if err := e.playAlarmSource(ctx, a); err != nil {
		return fmt.Errorf("starting Sonos playback: %w", err)
	}

	e.startGradualVolume(ctx, a)

	return nil
}

// setInitialVolume sets the volume playback starts at: the start volume
// when a gradual ramp is configured, otherwise the target volume.
func (e *Executor) setInitialVolume(
	ctx context.Context,
	a alarm.Alarm,
) error {
	volume := a.Sonos.Volume
	if a.Sonos.GradualVolume {
		volume = a.Sonos.StartVolume
	}

	if err := e.sonos.SetTargetVolume(
		ctx,
		a.Sonos.Target,
		volume,
	); err != nil {
		return fmt.Errorf("setting Sonos volume: %w", err)
	}

	return nil
}

// startGradualVolume ramps the volume from the start volume to the
// target volume in the background when the alarm configures a gradual
// ramp; otherwise it is a no-op.
func (e *Executor) startGradualVolume(
	ctx context.Context,
	a alarm.Alarm,
) {
	if !a.Sonos.GradualVolume {
		return
	}

	go func() {
		duration := time.Duration(a.Sonos.VolumeDuration) * time.Minute

		if err := e.sonos.RunGradualVolume(
			ctx,
			GradualVolumeParams{
				Target:       a.Sonos.Target,
				StartVolume:  a.Sonos.StartVolume,
				TargetVolume: a.Sonos.Volume,
				Duration:     duration,
			},
		); err != nil {
			log.Printf(
				"alarm %s: gradual Sonos volume failed: %v",
				a.ID,
				err,
			)
		}
	}()
}

func (e *Executor) playAlarmSource(
	ctx context.Context,
	a alarm.Alarm,
) error {
	switch a.Sonos.Target.Type {
	case alarm.TargetSpeaker:
		switch a.Sonos.Source.Type {
		case alarm.SourceRadio:
			return e.sonos.PlaySpeakerRadioStation(
				ctx,
				a.Sonos.Target.ID,
				a.Sonos.Source.Name,
			)

		case alarm.SourceAudio:
			return e.sonos.PlaySpeakerURI(
				ctx,
				a.Sonos.Target.ID,
				a.Sonos.Source.URI,
				"",
			)

		default:
			return fmt.Errorf(
				"unsupported audio source type %q",
				a.Sonos.Source.Type,
			)
		}

	case alarm.TargetGroup:
		switch a.Sonos.Source.Type {
		case alarm.SourceRadio:
			return e.sonos.PlayGroupRadioStation(
				ctx,
				a.Sonos.Target.ID,
				a.Sonos.Source.Name,
			)

		case alarm.SourceAudio:
			return e.sonos.PlayGroupURI(
				ctx,
				a.Sonos.Target.ID,
				a.Sonos.Source.URI,
				"",
			)

		default:
			return fmt.Errorf(
				"unsupported audio source type %q",
				a.Sonos.Source.Type,
			)
		}

	default:
		return fmt.Errorf(
			"unsupported Sonos target type %q",
			a.Sonos.Target.Type,
		)
	}
}

// recoverCastPanic logs a recovered panic from the cast client. The stack
// is the only way to localise a cast panic: the cast client and the forked
// go-chromecast library both hide failures behind a bare recovered error
// otherwise.
func recoverCastPanic(scope string) {
	if r := recover(); r != nil {
		log.Printf("Chromecast: recovered from panic in %s: %v\n%s", scope, r, debug.Stack())
	}
}
