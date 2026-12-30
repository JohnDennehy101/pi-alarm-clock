package hueapp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hue"
	"github.com/openhue/openhue-go"
)

type HueStatus struct {
	Available bool   `json:"available"`
	Connected bool   `json:"connected"`
	BridgeIP  string `json:"bridgeIP,omitempty"`
	Error     string `json:"error,omitempty"`
}

// hueBridge is the bridge behaviour the service drives. *hue.Client
// satisfies it in production; tests inject a fake so the lighting
// sequences (wake-up ramp, festive ceremony) run without hardware.
type hueBridge interface {
	IP() string
	GetLights(ctx context.Context) (map[string]openhue.LightGet, error)
	SetBrightness(ctx context.Context, brightness int) error
	TurnOn(ctx context.Context) error
	TurnOff(ctx context.Context) error
	SetLightPower(ctx context.Context, lightID string, on bool) error
	SetLightBrightness(ctx context.Context, lightID string, brightness int) error
	SetLightColourTemperature(
		ctx context.Context,
		lightID string,
		temperature int,
	) error
	SetLightColourXY(
		ctx context.Context,
		lightID string,
		point hue.ColourPoint,
		brightness int,
	) error
}

type HueService struct {
	mu sync.RWMutex

	apiKey string
	client hueBridge

	// arbiter serialises light ownership between the wake-up ramp and
	// the festive ceremony; immutable once constructed.
	arbiter *lightArbiter

	available bool
	lastError string
}

func NewHueService(apiKey string) *HueService {
	return &HueService{
		apiKey:  apiKey,
		arbiter: newLightArbiter(),
	}
}

// acquireLights takes ownership of the lights through the arbiter,
// blocking while another writer (the wake-up ramp or the festive
// ceremony) holds any of them. A service built without an arbiter -
// tests that drive the bridge directly - skips arbitration.
func (s *HueService) acquireLights(
	ctx context.Context,
	lightIDs []string,
) (func(), error) {
	if s.arbiter == nil {
		return func() {}, nil
	}

	return s.arbiter.acquire(ctx, lightIDs)
}

// guardLights runs one write phase while owning the lights, so a phase
// pauses for as long as the festive ceremony holds them and resumes
// where it left off once they are released.
func (s *HueService) guardLights(
	ctx context.Context,
	lightIDs []string,
	write func() error,
) error {
	release, err := s.acquireLights(ctx, lightIDs)
	if err != nil {
		return fmt.Errorf("waiting for Hue lights: %w", err)
	}
	defer release()

	return write()
}

func (s *HueService) Connect(ctx context.Context) error {
	client, err := hue.NewClient(ctx, s.apiKey)
	if err != nil {
		s.mu.Lock()
		s.available = false
		s.lastError = err.Error()
		s.mu.Unlock()

		return fmt.Errorf("connecting to Hue: %w", err)
	}

	s.mu.Lock()
	s.client = client
	s.available = true
	s.lastError = ""
	s.mu.Unlock()

	return nil
}

func (s *HueService) Status() HueStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status := HueStatus{
		Available: s.available,
		Connected: s.client != nil,
		Error:     s.lastError,
	}

	if s.client != nil {
		status.BridgeIP = s.client.IP()
	}

	return status
}

func (s *HueService) SetBrightness(ctx context.Context, brightness int) error {
	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()

	if client == nil {
		return errors.New("no Hue bridge connected")
	}

	return client.SetBrightness(ctx, brightness)
}

func (s *HueService) GetLights(ctx context.Context) (map[string]openhue.LightGet, error) {
	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()

	if client == nil {
		return nil, errors.New("no Hue bridge connected")
	}

	return client.GetLights(ctx)
}

func (s *HueService) TurnOn(ctx context.Context) error {
	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()

	if client == nil {
		return errors.New("no Hue bridge connected")
	}

	return client.TurnOn(ctx)
}

func (s *HueService) TurnOff(ctx context.Context) error {
	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()

	if client == nil {
		return errors.New("no Hue bridge connected")
	}

	return client.TurnOff(ctx)
}

const (
	// dawnStartColourTemperature is where the wake-up lighting begins: a
	// gentle warm white
	dawnStartColourTemperature = 2700

	// dawnDefaultTargetColourTemperature is the end of the colour ramp when
	// an alarm does not specify one: neutral daylight.
	dawnDefaultTargetColourTemperature = 4000
)

func (s *HueService) RunWakeUpLighting(
	ctx context.Context,
	settings alarm.HueSettings,
) error {
	if !settings.Enabled {
		return nil
	}

	targetColourTemperature, err := validateWakeUpSettings(settings)
	if err != nil {
		return err
	}

	colourLights, unsupported, err := s.beginWakeUpLighting(ctx, settings)
	if err != nil {
		return err
	}

	if len(unsupported) > 0 {
		log.Printf(
			"Hue wake-up lighting: lights %s do not support colour temperature; controlling their brightness only",
			strings.Join(unsupported, ", "),
		)
	}

	if !settings.GradualBrightness {
		return s.applyWakeUpTarget(ctx, settings, colourLights, targetColourTemperature)
	}

	return s.rampWakeUpLighting(ctx, settings, colourLights, targetColourTemperature)
}

// validateWakeUpSettings checks the ramp settings and resolves the
// target colour temperature, defaulting to neutral daylight when the
// alarm omits one.
func validateWakeUpSettings(settings alarm.HueSettings) (int, error) {
	if len(settings.LightIDs) == 0 {
		return 0, errors.New("no Hue lights selected")
	}

	if settings.StartBrightness < 0 || settings.StartBrightness > 100 {
		return 0, errors.New("starting brightness must be between 0 and 100")
	}

	if settings.Brightness < 1 || settings.Brightness > 100 {
		return 0, errors.New("target brightness must be between 1 and 100")
	}

	targetColourTemperature := settings.ColourTemperature
	if targetColourTemperature == 0 {
		targetColourTemperature = dawnDefaultTargetColourTemperature
	}

	return targetColourTemperature, nil
}

// beginWakeUpLighting runs the opening phase under the arbiter's
// ownership of the lights: lights off, the dawn colour temperature,
// then the starting brightness. It answers the lights that accepted a
// colour temperature and those that did not.
func (s *HueService) beginWakeUpLighting(
	ctx context.Context,
	settings alarm.HueSettings,
) (colourLights, unsupported []string, err error) {
	err = s.guardLights(ctx, settings.LightIDs, func() error {
		if err := s.SetLightsPower(ctx, settings.LightIDs, false); err != nil {
			return fmt.Errorf("turning off Hue lights: %w", err)
		}

		colourLights, unsupported = s.applyColourTemperature(
			ctx,
			settings.LightIDs,
			dawnStartColourTemperature,
		)

		if err := s.SetLightsBrightness(
			ctx,
			settings.LightIDs,
			settings.StartBrightness,
		); err != nil {
			return fmt.Errorf("setting starting brightness: %w", err)
		}

		return nil
	})

	return colourLights, unsupported, err
}

// applyWakeUpTarget jumps straight to the target state for alarms
// without a gradual ramp: the target colour on the capable lights,
// then the target brightness on all of them.
func (s *HueService) applyWakeUpTarget(
	ctx context.Context,
	settings alarm.HueSettings,
	colourLights []string,
	targetColourTemperature int,
) error {
	return s.guardLights(ctx, settings.LightIDs, func() error {
		if _, failed := s.applyColourTemperature(
			ctx,
			colourLights,
			targetColourTemperature,
		); len(failed) > 0 {
			log.Printf(
				"Hue wake-up lighting: failed to set target colour for lights %s",
				strings.Join(failed, ", "),
			)
		}

		if err := s.SetLightsBrightness(
			ctx,
			settings.LightIDs,
			settings.Brightness,
		); err != nil {
			return fmt.Errorf("setting target brightness: %w", err)
		}

		return nil
	})
}

// wakeUpStepValues is one ramp step's target brightness and colour
// temperature.
type wakeUpStepValues struct {
	brightness        int
	colourTemperature int
}

// rampWakeUpLighting walks the brightness and colour temperature from
// their starting values to the targets in ten steps, waiting between
// steps. Each step's writes run under the arbiter's ownership of the
// lights, so a step pauses while the festive ceremony holds them and
// resumes where it paused once they are released.
func (s *HueService) rampWakeUpLighting(
	ctx context.Context,
	settings alarm.HueSettings,
	colourLights []string,
	targetColourTemperature int,
) error {
	if settings.BrightnessDuration < 1 {
		return errors.New("brightness duration must be at least 1 minute")
	}

	const steps = 10

	duration := time.Duration(settings.BrightnessDuration) * time.Minute
	stepDelay := duration / steps

	for step := 1; step <= steps; step++ {
		if err := waitWakeUpStep(ctx, stepDelay); err != nil {
			return err
		}

		values := wakeUpStepValues{
			brightness: settings.StartBrightness +
				(settings.Brightness-settings.StartBrightness)*step/steps,
			colourTemperature: dawnStartColourTemperature +
				(targetColourTemperature-dawnStartColourTemperature)*step/steps,
		}

		if err := s.writeWakeUpStep(ctx, settings, colourLights, values); err != nil {
			return err
		}
	}

	return nil
}

// waitWakeUpStep pauses between ramp steps, answering the context's
// error when the alarm is cancelled mid-wait.
func waitWakeUpStep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// writeWakeUpStep writes one ramp step under the arbiter's ownership:
// the step brightness on every light, then the step colour temperature
// on the capable lights.
func (s *HueService) writeWakeUpStep(
	ctx context.Context,
	settings alarm.HueSettings,
	colourLights []string,
	values wakeUpStepValues,
) error {
	return s.guardLights(ctx, settings.LightIDs, func() error {
		if err := s.SetLightsBrightness(
			ctx,
			settings.LightIDs,
			values.brightness,
		); err != nil {
			return fmt.Errorf(
				"setting Hue brightness to %d%%: %w",
				values.brightness,
				err,
			)
		}

		if _, failed := s.applyColourTemperature(
			ctx,
			colourLights,
			values.colourTemperature,
		); len(failed) > 0 {
			log.Printf(
				"Hue wake-up lighting: failed to set colour temperature to %dK for lights %s",
				values.colourTemperature,
				strings.Join(failed, ", "),
			)
		}

		return nil
	})
}

func (s *HueService) applyColourTemperature(
	ctx context.Context,
	lightIDs []string,
	temperature int,
) (succeeded, failed []string) {
	succeeded = make([]string, 0, len(lightIDs))
	failed = make([]string, 0)

	var mu sync.Mutex

	var wg sync.WaitGroup

	for _, lightID := range lightIDs {
		wg.Add(1)

		go func(id string) {
			defer wg.Done()

			if err := s.SetLightsColourTemperature(
				ctx,
				[]string{id},
				temperature,
			); err != nil {
				mu.Lock()
				failed = append(failed, id)
				mu.Unlock()

				return
			}

			mu.Lock()
			succeeded = append(succeeded, id)
			mu.Unlock()
		}(lightID)
	}

	wg.Wait()

	return succeeded, failed
}

func (s *HueService) SetLightsPower(
	ctx context.Context,
	lightIDs []string,
	on bool,
) error {
	s.mu.RLock()
	client := s.client
	available := s.available
	s.mu.RUnlock()

	if !available || client == nil {
		return errors.New("hue is not connected")
	}

	for _, lightID := range lightIDs {
		if err := client.SetLightPower(ctx, lightID, on); err != nil {
			return fmt.Errorf("setting power for Hue light %s: %w", lightID, err)
		}
	}

	return nil
}

func (s *HueService) SetLightsBrightness(
	ctx context.Context,
	lightIDs []string,
	brightness int,
) error {
	if brightness < 0 || brightness > 100 {
		return errors.New("brightness must be between 0 and 100")
	}

	s.mu.RLock()
	client := s.client
	available := s.available
	s.mu.RUnlock()

	if !available || client == nil {
		return errors.New("hue is not connected")
	}

	for _, lightID := range lightIDs {
		if err := client.SetLightBrightness(ctx, lightID, brightness); err != nil {
			return fmt.Errorf(
				"setting brightness for Hue light %s: %w",
				lightID,
				err,
			)
		}
	}

	return nil
}

func (s *HueService) SetLightsColourTemperature(
	ctx context.Context,
	lightIDs []string,
	temperature int,
) error {
	s.mu.RLock()
	client := s.client
	available := s.available
	s.mu.RUnlock()

	if !available || client == nil {
		return errors.New("hue is not connected")
	}

	for _, lightID := range lightIDs {
		if err := client.SetLightColourTemperature(ctx, lightID, temperature); err != nil {
			return fmt.Errorf(
				"setting colour temperature for Hue light %s: %w",
				lightID,
				err,
			)
		}
	}

	return nil
}
