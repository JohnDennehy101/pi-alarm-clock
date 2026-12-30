package board

import (
	"errors"
	"fmt"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

const (
	timelineRefreshFloor = 10 * time.Second
	degradedVideoRefresh = 10 * time.Second
)

type StepKind int

const (
	StepKindFrames StepKind = iota
	StepKindVideo
)

type TimelineStep struct {
	Panel    display.Panel
	Duration time.Duration
	Refresh  time.Duration
	Kind     StepKind
}

type Timeline struct {
	Intro []TimelineStep
	Steps []TimelineStep
}

type BoardSlot struct {
	Panel display.Panel
	Step  int
	Tick  int
	Kind  StepKind
}

func (tl *Timeline) At(start, t time.Time) BoardSlot {
	elapsed := max(t.Sub(start), 0)

	introTotal := tl.IntroTotal()
	if elapsed < introTotal {
		return slotAtOffset(tl.Intro, elapsed, 0, BoardSlot{})
	}

	total := tl.Total()
	if total <= 0 {
		return BoardSlot{}
	}

	offset := (elapsed - introTotal) % total
	if offset < 0 {
		offset += total
	}

	fallback := BoardSlot{}
	if len(tl.Steps) > 0 {
		fallback = BoardSlot{Panel: tl.Steps[len(tl.Steps)-1].Panel}
	}

	return slotAtOffset(tl.Steps, offset, len(tl.Intro), fallback)
}

func slotAtOffset(
	steps []TimelineStep,
	offset time.Duration,
	stepOffset int,
	fallback BoardSlot,
) BoardSlot {
	remaining := offset

	for idx, step := range steps {
		if remaining < step.Duration {
			tick := 0
			if step.Refresh > 0 {
				tick = int(remaining / step.Refresh)
			}

			return BoardSlot{
				Panel: step.Panel,
				Step:  stepOffset + idx,
				Tick:  tick,
				Kind:  step.Kind,
			}
		}

		remaining -= step.Duration
	}

	return fallback
}

func (tl *Timeline) Total() time.Duration {
	var total time.Duration

	for _, step := range tl.Steps {
		total += step.Duration
	}

	return total
}

func (tl *Timeline) IntroTotal() time.Duration {
	var total time.Duration

	for _, step := range tl.Intro {
		total += step.Duration
	}

	return total
}

// scaleIntroToDuration rescales the intro steps so their durations
// total the given duration, sharing it proportionally across the steps
// with any rounding remainder landing on the last step. A frames step's
// refresh is capped at its new duration. The scaled timeline is
// validated: an override that cannot produce a legal intro fails with
// an error the cast path adapts from.
func (tl *Timeline) scaleIntroToDuration(total time.Duration) error {
	if len(tl.Intro) == 0 {
		return nil
	}

	defaultSec, err := tl.introBaseSeconds(total)
	if err != nil {
		return err
	}

	if total == tl.IntroTotal() {
		return nil
	}

	targetSec, err := introTargetSeconds(total)
	if err != nil {
		return err
	}

	tl.scaleIntroSteps(defaultSec, targetSec)

	if err := tl.validate(); err != nil {
		return fmt.Errorf("board intro duration %s: %w", total, err)
	}

	return nil
}

// introBaseSeconds returns the intro's current total in whole seconds,
// rejecting intros whose steps are shorter than the 1s step minimum.
func (tl *Timeline) introBaseSeconds(total time.Duration) (int64, error) {
	defaultSec := int64(tl.IntroTotal() / time.Second)
	if defaultSec <= 0 {
		return 0, fmt.Errorf(
			"board intro duration %s: intro steps are shorter than 1s",
			total,
		)
	}

	return defaultSec, nil
}

// introTargetSeconds converts the requested intro duration to whole
// seconds, rejecting anything below the 1s step minimum.
func introTargetSeconds(total time.Duration) (int64, error) {
	targetSec := int64(total / time.Second)
	if targetSec <= 0 {
		return 0, fmt.Errorf(
			"board intro duration %s is below the 1s step minimum",
			total,
		)
	}

	return targetSec, nil
}

// scaleIntroSteps rescales the intro steps proportionally to targetSec
// seconds out of defaultSec, with any rounding remainder landing on the
// last step. A frames step's refresh is capped at its new duration.
func (tl *Timeline) scaleIntroSteps(defaultSec, targetSec int64) {
	var assigned int64

	for i := range tl.Intro {
		step := &tl.Intro[i]

		scaled := int64(step.Duration/time.Second) * targetSec / defaultSec
		if i == len(tl.Intro)-1 {
			scaled = targetSec - assigned
		}

		assigned += scaled
		step.Duration = time.Duration(scaled) * time.Second

		if step.Kind == StepKindFrames && step.Refresh > step.Duration {
			step.Refresh = step.Duration
		}
	}
}

func (tl *Timeline) Duration(slot BoardSlot) time.Duration {
	if slot.Step < 0 {
		return 0
	}

	introLen := len(tl.Intro)

	if slot.Step < introLen {
		return tl.Intro[slot.Step].Duration
	}

	if slot.Step >= introLen+len(tl.Steps) {
		return 0
	}

	return tl.Steps[slot.Step-introLen].Duration
}

func (tl *Timeline) StepElapsed(start, t time.Time, slot BoardSlot) time.Duration {
	if t.Before(start) || slot.Step < 0 {
		return 0
	}

	elapsed := t.Sub(start)
	introLen := len(tl.Intro)

	if slot.Step < introLen {
		return elapsedWithinSteps(tl.Intro, slot.Step, elapsed)
	}

	return tl.loopStepElapsed(slot.Step-introLen, elapsed)
}

// loopStepElapsed returns how far the loop is inside the step at
// loopStep, wrapping elapsed around the loop total after the intro.
func (tl *Timeline) loopStepElapsed(loopStep int, elapsed time.Duration) time.Duration {
	if loopStep < 0 || loopStep >= len(tl.Steps) {
		return 0
	}

	total := tl.Total()
	if total <= 0 {
		return 0
	}

	loopElapsed := max(elapsed-tl.IntroTotal(), 0)
	offset := loopElapsed % total

	return elapsedWithinSteps(tl.Steps, loopStep, offset)
}

// elapsedWithinSteps returns how far elapsed sits inside the step at
// index: the preceding steps' durations subtracted from elapsed,
// floored at 0 and capped at the step's duration.
func elapsedWithinSteps(steps []TimelineStep, index int, elapsed time.Duration) time.Duration {
	var stepStart time.Duration
	for i := range index {
		stepStart += steps[i].Duration
	}

	within := elapsed - stepStart
	if within <= 0 {
		return 0
	}

	return min(within, steps[index].Duration)
}

func (tl *Timeline) StepRemaining(start, t time.Time, slot BoardSlot) time.Duration {
	remaining := tl.Duration(slot) - tl.StepElapsed(start, t, slot)
	if remaining < 0 {
		return 0
	}

	return remaining
}

func (tl *Timeline) NextBoundary(start, t time.Time) time.Time {
	introTotal := tl.IntroTotal()
	total := tl.Total()

	if introTotal <= 0 && total <= 0 {
		return t.Add(time.Minute)
	}

	elapsed := max(t.Sub(start), 0)

	if elapsed < introTotal {
		delta := nextBoundaryInSteps(tl.Intro, elapsed, introTotal)
		return start.Add(delta)
	}

	if total <= 0 {
		return t.Add(time.Minute)
	}

	loopElapsed := elapsed - introTotal
	cycleBase := loopElapsed - loopElapsed%total
	offset := loopElapsed % total
	delta := nextBoundaryInSteps(tl.Steps, offset, total)

	return start.Add(introTotal + cycleBase + delta)
}

func nextBoundaryInSteps(
	steps []TimelineStep,
	offset time.Duration,
	sectionTotal time.Duration,
) time.Duration {
	remaining := offset
	stepStart := time.Duration(0)

	for _, step := range steps {
		if remaining >= step.Duration {
			remaining -= step.Duration
			stepStart += step.Duration

			continue
		}

		if step.Refresh <= 0 {
			return stepStart + step.Duration
		}

		// Round remaining up to the next refresh tick. The quotient is
		// a dimensionless tick count, so the multiply is done in int64
		// rather than as a duration times a duration.
		ticks := int64(remaining/step.Refresh) + 1
		nextTick := time.Duration(ticks * int64(step.Refresh))
		if nextTick < step.Duration {
			return stepStart + nextTick
		}

		return stepStart + step.Duration
	}

	return sectionTotal
}

const timelineMaxVideoDuration = 5 * time.Minute

func (tl *Timeline) validate() error {
	if len(tl.Steps) == 0 {
		return errors.New("board timeline is empty")
	}

	for _, steps := range [][]TimelineStep{tl.Intro, tl.Steps} {
		for i, step := range steps {
			if err := validateStep(step, i); err != nil {
				return err
			}
		}
	}

	return nil
}

func validateStep(step TimelineStep, i int) error {
	if step.Duration < time.Second {
		return fmt.Errorf(
			"timeline step %d (%s) duration %s is below 1s",
			i,
			step.Panel,
			step.Duration,
		)
	}

	if step.Kind == StepKindVideo {
		if step.Refresh != 0 {
			return fmt.Errorf(
				"timeline step %d (%s) is a video step and cannot set a refresh",
				i,
				step.Panel,
			)
		}

		if step.Duration > timelineMaxVideoDuration {
			return fmt.Errorf(
				"timeline step %d (%s) duration %s exceeds the video clip maximum %s",
				i,
				step.Panel,
				step.Duration,
				timelineMaxVideoDuration,
			)
		}

		return nil
	}

	if step.Refresh < timelineRefreshFloor {
		return fmt.Errorf(
			"timeline step %d (%s) refresh %s is below %s",
			i,
			step.Panel,
			step.Refresh,
			timelineRefreshFloor,
		)
	}

	if step.Refresh > step.Duration {
		return fmt.Errorf(
			"timeline step %d (%s) refresh %s exceeds duration %s",
			i,
			step.Panel,
			step.Refresh,
			step.Duration,
		)
	}

	return nil
}

func defaultViewSettings(panel display.Panel) TimelineStep {
	switch panel {
	case display.PanelBusProgress:
		return TimelineStep{
			Duration: 2 * time.Minute,
			Refresh:  25 * time.Second,
		}
	case display.PanelCalendarCountdown:
		return TimelineStep{
			Duration: 2 * time.Minute,
			Kind:     StepKindVideo,
		}
	case display.PanelCalendarReveal:
		return TimelineStep{
			Duration: 25 * time.Second,
			Kind:     StepKindVideo,
		}
	case display.PanelCalendarGrid:
		return TimelineStep{
			Duration: 2 * time.Minute,
			Refresh:  60 * time.Second,
		}
	case display.PanelCalendarContent:
		return TimelineStep{
			Duration: 5 * time.Minute,
			Refresh:  60 * time.Second,
		}
	default:
		return TimelineStep{
			Duration: 2 * time.Minute,
			Refresh:  60 * time.Second,
		}
	}
}
