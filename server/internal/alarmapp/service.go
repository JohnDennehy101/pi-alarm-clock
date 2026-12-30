package alarmapp

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// Service provides alarm CRUD orchestration and validation. It depends on
// the alarm.Repository port (from the alarm domain package) and
// consumer-owned ports for preset and calendar reference checks.
type Service struct {
	repository alarm.Repository
	presets    BoardPresetStore
	calendars  CalendarStore
}

// NewService builds the alarm application service.
func NewService(
	repository alarm.Repository,
	presets BoardPresetStore,
	calendars CalendarStore,
) *Service {
	return &Service{
		repository: repository,
		presets:    presets,
		calendars:  calendars,
	}
}

// Create validates and stores a new alarm.
func (s *Service) Create(
	ctx context.Context,
	a *alarm.Alarm,
) error {
	if err := validateAlarm(a); err != nil {
		return err
	}

	if err := s.validateBoardTimelinePreset(ctx, a); err != nil {
		return err
	}

	if err := s.validateCalendarReference(ctx, a); err != nil {
		return err
	}

	return s.repository.Create(ctx, a)
}

// Get returns one alarm by ID.
func (s *Service) Get(
	ctx context.Context,
	id string,
) (*alarm.Alarm, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("alarm ID is required")
	}

	return s.repository.Get(ctx, id)
}

// List returns every alarm.
func (s *Service) List(
	ctx context.Context,
) ([]alarm.Alarm, error) {
	return s.repository.List(ctx)
}

// Update validates and replaces an existing alarm.
func (s *Service) Update(
	ctx context.Context,
	a *alarm.Alarm,
) error {
	if a == nil {
		return errors.New("alarm is required")
	}

	if strings.TrimSpace(a.ID) == "" {
		return errors.New("alarm ID is required")
	}

	if err := validateAlarm(a); err != nil {
		return err
	}

	if err := s.validateBoardTimelinePreset(ctx, a); err != nil {
		return err
	}

	if err := s.validateCalendarReference(ctx, a); err != nil {
		return err
	}

	return s.repository.Update(ctx, a)
}

// Delete removes an alarm by ID.
func (s *Service) Delete(
	ctx context.Context,
	id string,
) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("alarm ID is required")
	}

	return s.repository.Delete(ctx, id)
}

var alarmTimePattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// ValidateAlarm checks an alarm's full settings for validity. Exported for
// test coverage of individual validation rules.
func ValidateAlarm(a *alarm.Alarm) error {
	return validateAlarm(a)
}

// ValidateChromecast checks an alarm's Chromecast settings. Exported for
// test coverage.
func ValidateChromecast(settings alarm.ChromecastSettings) error {
	return validateChromecast(settings)
}

// ValidateKasa checks an alarm's Kasa plug settings. Exported for test
// coverage.
func ValidateKasa(settings alarm.KasaSettings) error {
	return validateKasa(settings)
}

// ValidateHue checks an alarm's Hue lighting settings. Exported for test
// coverage.
func ValidateHue(settings alarm.HueSettings) error {
	return validateHue(settings)
}

// ValidateSonos checks an alarm's Sonos settings. Exported for test
// coverage.
func ValidateSonos(settings alarm.SonosSettings) error {
	return validateSonos(settings)
}

func validateAlarm(a *alarm.Alarm) error {
	if a == nil {
		return errors.New("alarm is required")
	}

	// The list order determines which error surfaces when several
	// settings are invalid at once.
	checks := []func() error{
		func() error { return validateAlarmName(a) },
		func() error { return validateAlarmTime(a) },
		func() error { return validateSonos(a.Sonos) },
		func() error { return validateSchedule(a) },
		func() error { return validateHue(a.Hue) },
		func() error { return validateKasa(a.Kasa) },
		func() error { return validateChromecast(a.Chromecast) },
	}

	for _, check := range checks {
		if err := check(); err != nil {
			return err
		}
	}

	return nil
}

func validateAlarmName(a *alarm.Alarm) error {
	if strings.TrimSpace(a.Name) == "" {
		return errors.New("alarm name is required")
	}

	return nil
}

func validateAlarmTime(a *alarm.Alarm) error {
	if !alarmTimePattern.MatchString(a.Time) {
		return errors.New("alarm time must use HH:MM format")
	}

	return nil
}

func validateSonos(settings alarm.SonosSettings) error {
	if !settings.Enabled {
		return nil
	}

	for _, check := range []func(alarm.SonosSettings) error{
		validateSonosVolume,
		validateSonosSchedule,
		validateSonosGradualVolume,
	} {
		if err := check(settings); err != nil {
			return err
		}
	}

	return nil
}

func validateSonosVolume(settings alarm.SonosSettings) error {
	if settings.Volume < 0 || settings.Volume > 100 {
		return errors.New("alarm volume must be between 0 and 100")
	}

	if settings.StartVolume < 0 || settings.StartVolume > 100 {
		return errors.New("alarm start volume must be between 0 and 100")
	}

	if settings.GradualVolume && settings.StartVolume > settings.Volume {
		return errors.New("alarm start volume must not exceed the target volume")
	}

	return nil
}

func validateSonosSchedule(settings alarm.SonosSettings) error {
	if settings.StartOffsetMinutes < 0 || settings.StartOffsetMinutes > alarm.MaxStartOffsetMinutes {
		return fmt.Errorf(
			"sonos start offset must be between 0 and %d minutes",
			alarm.MaxStartOffsetMinutes,
		)
	}

	if err := validateTarget(settings.Target); err != nil {
		return err
	}

	return validateSource(settings.Source)
}

func validateSonosGradualVolume(settings alarm.SonosSettings) error {
	if !settings.GradualVolume {
		return nil
	}

	if settings.VolumeDuration < 1 {
		return errors.New("volume duration must be at least 1 minute")
	}

	if settings.VolumeDuration > 120 {
		return errors.New("volume duration cannot exceed 120 minutes")
	}

	return nil
}

func validateTarget(target alarm.SonosTarget) error {
	switch target.Type {
	case alarm.TargetSpeaker, alarm.TargetGroup:
		if strings.TrimSpace(target.ID) == "" {
			return errors.New("sonos target ID is required")
		}
	default:
		return errors.New("invalid Sonos target type")
	}

	return nil
}

func validateSource(source alarm.AudioSource) error {
	switch source.Type {
	case alarm.SourceRadio:
		if strings.TrimSpace(source.URI) == "" {
			return errors.New("radio source URI is required")
		}
	case alarm.SourceAudio:
		if strings.TrimSpace(source.URI) == "" {
			return errors.New("audio source URI is required")
		}
	default:
		return errors.New("invalid audio source type")
	}

	return nil
}

func validateSchedule(a *alarm.Alarm) error {
	if a.Date != nil && len(a.Days) > 0 {
		return errors.New("alarm cannot have both a date and recurring days")
	}

	if a.Date == nil && len(a.Days) == 0 {
		return errors.New("alarm must have a date or at least one recurring day")
	}

	validDays := map[alarm.Weekday]bool{
		alarm.Monday:    true,
		alarm.Tuesday:   true,
		alarm.Wednesday: true,
		alarm.Thursday:  true,
		alarm.Friday:    true,
		alarm.Saturday:  true,
		alarm.Sunday:    true,
	}

	seen := make(map[alarm.Weekday]bool)

	for _, day := range a.Days {
		if !validDays[day] {
			return fmt.Errorf("invalid weekday: %s", day)
		}

		if seen[day] {
			return fmt.Errorf("duplicate weekday: %s", day)
		}

		seen[day] = true
	}

	return nil
}

func validateHue(settings alarm.HueSettings) error {
	if !settings.Enabled {
		return nil
	}

	if err := validateHueLights(settings); err != nil {
		return err
	}

	if err := validateHueBrightness(settings); err != nil {
		return err
	}

	return validateHueColourTemp(settings)
}

func validateHueLights(settings alarm.HueSettings) error {
	return validateIDList(settings.LightIDs, "Hue light")
}

func validateHueBrightness(settings alarm.HueSettings) error {
	if err := validateHueBrightnessLevels(settings); err != nil {
		return err
	}

	return validateHueTiming(settings)
}

func validateHueBrightnessLevels(settings alarm.HueSettings) error {
	if settings.StartBrightness < 0 || settings.StartBrightness > 100 {
		return errors.New("hue start brightness must be between 0 and 100")
	}

	if settings.Brightness < 1 || settings.Brightness > 100 {
		return errors.New("hue brightness must be between 1 and 100")
	}

	return nil
}

func validateHueTiming(settings alarm.HueSettings) error {
	if settings.StartOffsetMinutes < 0 || settings.StartOffsetMinutes > alarm.MaxStartOffsetMinutes {
		return fmt.Errorf(
			"hue start offset must be between 0 and %d minutes",
			alarm.MaxStartOffsetMinutes,
		)
	}

	if settings.GradualBrightness && settings.BrightnessDuration < 1 {
		return errors.New("hue brightness duration must be at least 1 minute")
	}

	return nil
}

func validateHueColourTemp(settings alarm.HueSettings) error {
	if settings.ColourTemperature == 0 {
		return nil
	}

	if settings.ColourTemperature < 2000 || settings.ColourTemperature > 6500 {
		return errors.New("hue colour temperature must be between 2000 and 6500 Kelvin")
	}

	return nil
}

// validateKasa enforces the per-alarm Kasa plug settings: enabled plug
// control requires at least one non-empty plug ID; disabled settings
// ignore the list entirely.
func validateKasa(settings alarm.KasaSettings) error {
	if !settings.Enabled {
		return nil
	}

	return validateIDList(settings.PlugIDs, "Kasa plug")
}

// validateIDList enforces the device-selection rule shared by the Hue
// light and Kasa plug settings: at least one ID, and no blank IDs. kind
// names the device in the error messages (for example "Hue light").
func validateIDList(ids []string, kind string) error {
	if len(ids) == 0 {
		return fmt.Errorf("at least one %s is required", kind)
	}

	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("%s ID cannot be empty", kind)
		}
	}

	return nil
}

func validateChromecast(settings alarm.ChromecastSettings) error {
	if !settings.Enabled {
		return nil
	}

	if err := validateChromecastTiming(settings); err != nil {
		return err
	}

	return validateChromecastText(settings)
}

func validateChromecastTiming(settings alarm.ChromecastSettings) error {
	for _, check := range []func(alarm.ChromecastSettings) error{
		validateChromecastDevice,
		validateChromecastDisplayOffset,
		validateChromecastDisplayDuration,
		validateChromecastIntroDuration,
	} {
		if err := check(settings); err != nil {
			return err
		}
	}

	return nil
}

func validateChromecastDevice(settings alarm.ChromecastSettings) error {
	if strings.TrimSpace(settings.DeviceID) == "" {
		return errors.New("chromecast device is required")
	}

	return nil
}

func validateChromecastDisplayOffset(settings alarm.ChromecastSettings) error {
	return validateMinutesRange(
		settings.DisplayOffsetMinutes,
		alarm.MaxStartOffsetMinutes,
		"Chromecast display offset",
	)
}

func validateChromecastDisplayDuration(settings alarm.ChromecastSettings) error {
	return validateMinutesRange(
		settings.DisplayDurationMinutes,
		MaxChromecastDisplayDurationMinutes,
		"Chromecast display duration",
	)
}

func validateChromecastIntroDuration(settings alarm.ChromecastSettings) error {
	if settings.BoardIntroDuration == nil {
		return nil
	}

	maxSeconds := int(timelineMaxDuration.Seconds())
	if *settings.BoardIntroDuration <= 0 || *settings.BoardIntroDuration > maxSeconds {
		return fmt.Errorf(
			"chromecast board intro duration must be between 1 and %d seconds",
			maxSeconds,
		)
	}

	return nil
}

// validateMinutesRange enforces a whole-minute setting's inclusive
// 0..max range, naming the field in the error message.
func validateMinutesRange(value, max int, label string) error {
	if value < 0 || value > max {
		return fmt.Errorf("%s must be between 0 and %d minutes", label, max)
	}

	return nil
}

func validateChromecastText(settings alarm.ChromecastSettings) error {
	if err := validateSingleLineField(settings.BoardTimeline, 200, "Chromecast board timeline"); err != nil {
		return err
	}

	if strings.TrimSpace(settings.BoardTimeline) != "" &&
		strings.TrimSpace(settings.BoardTimelinePreset) != "" {
		return errors.New(
			"chromecast board timeline preset and custom board timeline cannot both be set",
		)
	}

	return validateSingleLineField(settings.BoardIntro, 200, "Chromecast board intro")
}

// validateBoardTimelinePreset checks the alarm's preset reference
// against the stored presets, naming the field when the name is
// unknown, so a bad reference fails at save instead of casting a stale
// or default timeline.
func (s *Service) validateBoardTimelinePreset(ctx context.Context, a *alarm.Alarm) error {
	if !a.Chromecast.Enabled {
		return nil
	}

	preset := strings.TrimSpace(a.Chromecast.BoardTimelinePreset)
	if preset == "" || s.presets == nil {
		return nil
	}

	if _, err := s.presets.Get(ctx, preset); err != nil {
		if errors.Is(err, ErrBoardPresetNotFound) {
			return fmt.Errorf(
				"chromecast board timeline preset %q is unknown",
				preset,
			)
		}

		return fmt.Errorf("chromecast board timeline preset: %w", err)
	}

	return nil
}

// validateCalendarReference checks the alarm's calendar reference
// against the stored calendars, naming the field when the ID is
// unknown, so a bad reference fails at save instead of casting the
// calendar panels from a calendar that does not exist.
func (s *Service) validateCalendarReference(ctx context.Context, a *alarm.Alarm) error {
	if !a.Chromecast.Enabled {
		return nil
	}

	calendarID := strings.TrimSpace(a.Chromecast.CalendarID)
	if calendarID == "" || s.calendars == nil {
		return nil
	}

	if _, err := s.calendars.Get(ctx, calendarID); err != nil {
		if errors.Is(err, ErrCalendarNotFound) {
			return fmt.Errorf(
				"chromecast calendar ID %q is unknown",
				calendarID,
			)
		}

		return fmt.Errorf("chromecast calendar ID: %w", err)
	}

	return nil
}

func validateSingleLineField(val string, maxLen int, label string) error {
	if len(val) > maxLen {
		return fmt.Errorf("%s is too long", label)
	}

	if strings.ContainsAny(val, "\n\r") {
		return fmt.Errorf("%s must be a single value", label)
	}

	return nil
}
