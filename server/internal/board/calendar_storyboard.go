package board

import (
	"fmt"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// storyboardFPS is the uniform frame rate animated clips render at. 12 was
// chosen on the Pi 3: it halves both the render and x264 cost of the
// reveal clip versus 24 fps while the door beats still read smoothly
// (the plan's stated fallback if the encode spike was miserable).
const storyboardFPS = 12

// storyboardRevealAnimated is the animated budget of the reveal clip: the
// 10-to-1 count plus the door beat. The settle scene absorbs the remainder of
// the step duration and is not animated.
const storyboardRevealAnimated = 15 * time.Second

// storyboardSceneDurations splits the animated reveal budget across scenes.
var storyboardSceneDurations = map[display.CalendarScene]time.Duration{
	display.CalendarSceneFinalCount: 10 * time.Second,
	display.CalendarSceneDoorsFocus: 2 * time.Second,
	display.CalendarSceneDoorsOpen:  3 * time.Second,
}

// countdownClipAllowance is subtracted from the countdown step's duration
// when building its clip. The receiver's first video load of a session
// takes several seconds to surface (cold receiver start), and the clip is
// keyed to the step start — without the allowance, the reveal step would
// cut the countdown mid-tick. With it, the visible countdown reaches zero
// just as the reveal loads.
const countdownClipAllowance = 15 * time.Second

// countdownClipMinimum bounds the trimmed clip so absurdly short countdown
// steps are rejected instead of rendering a two-second clip.
const countdownClipMinimum = 15 * time.Second

// FrameSpec describes one frame of a storyboard clip.
type FrameSpec struct {
	Scene    display.CalendarScene
	Progress float64
	Seconds  int
	// Phase is the frame's decoration clock in clip-elapsed seconds; themed
	// decorations (twinkle, snowfall) animate with it.
	Phase float64
}

// StoryboardClip is an ordered frame list plus the uniform clip frame rate.
type StoryboardClip struct {
	FPS    int
	Frames []FrameSpec
}

// playable reports whether the clip can be encoded: it exists, has at
// least one frame, and has a positive frame rate. Safe on a nil clip.
func (c *StoryboardClip) playable() bool {
	if c == nil {
		return false
	}

	return len(c.Frames) > 0 && c.FPS > 0
}

func (c *StoryboardClip) Duration() time.Duration {
	if c.FPS <= 0 || len(c.Frames) == 0 {
		return 0
	}

	return time.Duration(float64(len(c.Frames)) / float64(c.FPS) * float64(time.Second))
}

// CountdownStoryboardClip renders one frame per second of ticking countdown.
// The clip is shorter than the step by the cast start allowance (see
// countdownClipAllowance) so the countdown lands on zero at the reveal.
func CountdownStoryboardClip(duration time.Duration) (*StoryboardClip, error) {
	clipDuration := duration - countdownClipAllowance

	seconds := int(clipDuration / time.Second)
	if clipDuration < countdownClipMinimum || clipDuration%time.Second != 0 {
		return nil, fmt.Errorf(
			"countdown storyboard requires a whole-second duration of at least %s (after the %s cast start allowance), got %s",
			countdownClipMinimum+countdownClipAllowance,
			countdownClipAllowance,
			duration,
		)
	}

	if duration > timelineMaxVideoDuration {
		return nil, fmt.Errorf(
			"countdown storyboard duration %s exceeds the video clip maximum %s",
			duration,
			timelineMaxVideoDuration,
		)
	}

	clip := &StoryboardClip{FPS: 1, Frames: make([]FrameSpec, 0, seconds)}

	for second := 0; second < seconds; second++ {
		clip.Frames = append(clip.Frames, FrameSpec{
			Scene:   display.CalendarSceneCountdownTick,
			Seconds: seconds - second,
			Phase:   float64(second),
		})
	}

	return clip, nil
}

// RevealStoryboardClip builds the 10-to-1 count and the opening doors, then
// settles on the content frame for the remainder of the step duration.
func RevealStoryboardClip(duration time.Duration) (*StoryboardClip, error) {
	if duration < storyboardRevealAnimated {
		return nil, fmt.Errorf(
			"reveal storyboard requires a duration of at least %s, got %s",
			storyboardRevealAnimated,
			duration,
		)
	}

	if duration > timelineMaxVideoDuration {
		return nil, fmt.Errorf(
			"reveal storyboard duration %s exceeds the video clip maximum %s",
			duration,
			timelineMaxVideoDuration,
		)
	}

	clip := &StoryboardClip{
		FPS:    storyboardFPS,
		Frames: make([]FrameSpec, 0, duration/time.Second*storyboardFPS),
	}

	elapsed := 0.0

	appender := func(scene display.CalendarScene, span time.Duration) {
		frames := int(span/time.Second) * storyboardFPS

		for i := range frames {
			clip.Frames = append(clip.Frames, FrameSpec{
				Scene:    scene,
				Progress: float64(i) / float64(frames),
				Phase:    elapsed + float64(i)/storyboardFPS,
			})
		}

		elapsed += span.Seconds()
	}

	for digit := 10; digit >= 1; digit-- {
		frames := int(storyboardSceneDurations[display.CalendarSceneFinalCount]/time.Second) *
			storyboardFPS / 10

		for i := range frames {
			clip.Frames = append(clip.Frames, FrameSpec{
				Scene:    display.CalendarSceneFinalCount,
				Progress: float64(i) / float64(frames),
				Seconds:  digit,
				Phase:    elapsed + float64(i)/storyboardFPS,
			})
		}

		elapsed += storyboardSceneDurations[display.CalendarSceneFinalCount].Seconds() / 10
	}

	appender(display.CalendarSceneDoorsFocus, storyboardSceneDurations[display.CalendarSceneDoorsFocus])
	appender(display.CalendarSceneDoorsOpen, storyboardSceneDurations[display.CalendarSceneDoorsOpen])
	appender(display.CalendarSceneSettle, duration-storyboardRevealAnimated)

	return clip, nil
}

// storyboardForSlot maps a video slot to its storyboard for a step duration.
func storyboardForSlot(slot BoardSlot, duration time.Duration) (*StoryboardClip, error) {
	switch slot.Panel {
	case display.PanelCalendarCountdown:
		return CountdownStoryboardClip(duration)
	case display.PanelCalendarReveal:
		return RevealStoryboardClip(duration)
	default:
		return nil, fmt.Errorf(
			"panel %s does not render a storyboard clip",
			slot.Panel,
		)
	}
}
