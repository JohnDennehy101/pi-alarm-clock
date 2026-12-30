package hueapp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hue"
	"github.com/openhue/openhue-go"
)

// Festive lighting: while the advent ceremony plays on the board, the
// configured Hue lights glow in a rotating christmas palette, then are
// restored to whatever state they were in before the ceremony started.

const (
	// festiveDefaultBrightness is used when the calendar config omits one.
	festiveDefaultBrightness = 60

	// festiveRestoreTimeout bounds the state-restore pass after the
	// ceremony, so a wedged bridge cannot hold a goroutine forever.
	festiveRestoreTimeout = 10 * time.Second
)

type festiveColour struct {
	name    string
	r, g, b float64
}

// festivePalette matches the board's christmas theme: the light-strand
// red, pine green, and theme gold.
var festivePalette = []festiveColour{
	{name: "red", r: 214, g: 69, b: 69},
	{name: "green", r: 63, g: 160, b: 96},
	{name: "gold", r: 230, g: 185, b: 60},
}

// festiveColourForDay picks the day's festive colour: one palette colour
// per calendar date, deterministic across restarts and renders.
func festiveColourForDay(day time.Time) festiveColour {
	// Modulo in uint64 space: the hash can exceed the signed int range,
	// and a uint64 index needs no narrowing conversion.
	index := calendar.SumHash(day.Format("2006-01-02")) % uint64(len(festivePalette))

	return festivePalette[index]
}

// rgbToXY converts 8-bit sRGB to a CIE xy gamut position (the standard
// Philips Hue conversion).
func rgbToXY(r, g, b float64) (float64, float64) {
	rr, gg, bb := gammaExpand(r/255), gammaExpand(g/255), gammaExpand(b/255)

	x := rr*0.4124 + gg*0.3576 + bb*0.1805
	y := rr*0.2126 + gg*0.7152 + bb*0.0722
	z := rr*0.0193 + gg*0.1192 + bb*0.9505

	sum := x + y + z
	if sum <= 0 {
		return 0.31, 0.33
	}

	return x / sum, y / sum
}

func gammaExpand(value float64) float64 {
	if value <= 0.04045 {
		return value / 12.92
	}

	return math.Pow((value+0.055)/1.055, 2.4)
}

// festiveLightSnapshot captures a light's state before the ceremony so it
// can be put back afterwards.
type festiveLightSnapshot struct {
	id         string
	on         bool
	brightness float64
	xy         *[2]float64
	mirek      *int
}

// FestiveLightingParams carries everything one festive ceremony needs
// beyond the context: the lights to glow, the brightness, how long the
// ceremony runs, and the calendar day that picks the colour.
type FestiveLightingParams struct {
	LightIDs   []string
	Brightness int
	Duration   time.Duration
	Day        time.Time
}

// RunFestiveLighting glows the lights in the day's christmas colour for
// the ceremony duration — one colour per calendar date, held statically —
// then restores the prior state. Cancel the context to end early (the
// restore still runs).
//
// The ceremony takes ownership of the lights for its whole run: a
// wake-up ramp writing the same lights pauses its writes until the
// ceremony restores their prior state and releases them, then resumes
// where it left off.
func (s *HueService) RunFestiveLighting(
	ctx context.Context,
	params FestiveLightingParams,
) error {
	if len(params.LightIDs) == 0 {
		return errors.New("no Hue lights selected")
	}

	brightness := festiveBrightness(params.Brightness)

	release, err := s.acquireLights(ctx, params.LightIDs)
	if err != nil {
		return fmt.Errorf("waiting for Hue lights: %w", err)
	}
	defer release()

	snaps, err := s.snapshotLights(ctx, params.LightIDs)
	if err != nil {
		return fmt.Errorf("snapshotting Hue lights: %w", err)
	}

	// Registered after the release so the restore runs first: the
	// lights go back to their pre-ceremony state before a waiting ramp
	// is allowed to write them again.
	defer s.restoreLights(ctx, snaps)

	s.applyFestiveColour(ctx, params.LightIDs, params.Day, brightness)

	if params.Duration <= 0 {
		return nil
	}

	timer := time.NewTimer(params.Duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
	case <-timer.C:
	}

	return nil
}

// festiveBrightness clamps the requested brightness into the valid
// range, defaulting when the calendar config omits one.
func festiveBrightness(brightness int) int {
	if brightness <= 0 {
		return festiveDefaultBrightness
	}

	if brightness > 100 {
		return 100
	}

	return brightness
}

// applyFestiveColour writes the day's colour to every light, falling
// back to brightness-only for lights without a colour gamut.
func (s *HueService) applyFestiveColour(
	ctx context.Context,
	lightIDs []string,
	day time.Time,
	brightness int,
) {
	colour := festiveColourForDay(day)
	x, y := rgbToXY(colour.r, colour.g, colour.b)
	point := hue.ColourPoint{X: x, Y: y}

	for _, id := range lightIDs {
		if err := s.setLightColourXY(ctx, id, point, brightness); err != nil {
			log.Printf(
				"Hue festive lighting: light %s has no colour gamut (%v); controlling brightness only",
				id,
				err,
			)

			_ = callLight(s, ctx, id, brightness, hueBridge.SetLightBrightness)
		}
	}
}

func (s *HueService) snapshotLights(
	ctx context.Context,
	lightIDs []string,
) ([]festiveLightSnapshot, error) {
	lights, err := s.GetLights(ctx)
	if err != nil {
		return nil, err
	}

	snaps := make([]festiveLightSnapshot, 0, len(lightIDs))

	for _, id := range lightIDs {
		snap, ok := snapshotLight(lights, id)
		if !ok {
			log.Printf("Hue festive lighting: light %s not found on the bridge", id)

			continue
		}

		snaps = append(snaps, snap)
	}

	return snaps, nil
}

// snapshotLight captures one light's current state for the ceremony
// restore. It answers false when the light is not on the bridge.
func snapshotLight(
	lights map[string]openhue.LightGet,
	id string,
) (festiveLightSnapshot, bool) {
	light, ok := lights[id]
	if !ok {
		return festiveLightSnapshot{}, false
	}

	return festiveLightSnapshot{
		id:         id,
		on:         light.On.On,
		brightness: snapshotBrightness(light),
		xy:         snapshotXY(light),
		mirek:      snapshotMirek(light),
	}, true
}

// snapshotBrightness answers the light's dimming level, defaulting to
// 100 when the bridge reports none.
func snapshotBrightness(light openhue.LightGet) float64 {
	if light.Dimming != nil && light.Dimming.Brightness != nil {
		return float64(*light.Dimming.Brightness)
	}

	return 100
}

// snapshotXY answers the light's colour gamut position, or nil when
// the bridge reports none. The position is copied so the snapshot
// never aliases the bridge state.
func snapshotXY(light openhue.LightGet) *[2]float64 {
	if light.Color == nil || light.Color.Xy == nil {
		return nil
	}

	xy := [2]float64{float64(light.Color.Xy.X), float64(light.Color.Xy.Y)}

	return &xy
}

// snapshotMirek answers the light's colour temperature, or nil when
// the bridge reports none. The value is copied so the snapshot never
// aliases the bridge state.
func snapshotMirek(light openhue.LightGet) *int {
	if light.ColorTemperature == nil || light.ColorTemperature.Mirek == nil {
		return nil
	}

	mirek := *light.ColorTemperature.Mirek

	return &mirek
}

// restoreLights puts every snapshotted light back, on a fresh context so
// cancellation of the ceremony (board session end) still restores.
func (s *HueService) restoreLights(ctx context.Context, snaps []festiveLightSnapshot) {
	// The run's ctx may already be cancelled by the time this deferred
	// restore runs, so the restore derives from its values but not its
	// cancellation.
	restoreCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), festiveRestoreTimeout)
	defer cancel()

	for _, snap := range snaps {
		if !snap.on {
			_ = callLight(s, restoreCtx, snap.id, false, hueBridge.SetLightPower)

			continue
		}

		switch {
		case snap.xy != nil:
			if err := s.setLightColourXY(
				restoreCtx,
				snap.id,
				hue.ColourPoint{X: snap.xy[0], Y: snap.xy[1]},
				int(snap.brightness),
			); err != nil {
				log.Printf("Hue festive lighting: restoring colour of light %s: %v", snap.id, err)
			}

		case snap.mirek != nil:
			kelvin := clampKelvin(1000000 / *snap.mirek)
			_ = callLight(s, restoreCtx, snap.id, kelvin, hueBridge.SetLightColourTemperature)
			_ = callLight(s, restoreCtx, snap.id, int(snap.brightness), hueBridge.SetLightBrightness)

		default:
			_ = callLight(s, restoreCtx, snap.id, int(snap.brightness), hueBridge.SetLightBrightness)
		}
	}
}

func clampKelvin(kelvin int) int {
	if kelvin < 2000 {
		return 2000
	}

	if kelvin > 6500 {
		return 6500
	}

	return kelvin
}

func (s *HueService) connectedClient() (hueBridge, error) {
	s.mu.RLock()
	client := s.client
	available := s.available
	s.mu.RUnlock()

	if !available || client == nil {
		return nil, errors.New("hue is not connected")
	}

	return client, nil
}

// runLightCall resolves the connected client and runs one bridge
// call through it, answering the connection error when Hue is not
// connected. The call closure captures the caller's context.
func (s *HueService) runLightCall(
	call func(client hueBridge) error,
) error {
	client, err := s.connectedClient()
	if err != nil {
		return err
	}

	return call(client)
}

// callLight runs one single-argument bridge call for a light through
// the connected client, answering the connection error when Hue is not
// connected. The bridge method is passed as a method expression, so
// each call site names the operation directly.
func callLight[A any](
	s *HueService,
	ctx context.Context,
	lightID string,
	arg A,
	call func(hueBridge, context.Context, string, A) error,
) error {
	return s.runLightCall(func(client hueBridge) error {
		return call(client, ctx, lightID, arg)
	})
}

func (s *HueService) setLightColourXY(
	ctx context.Context,
	lightID string,
	point hue.ColourPoint,
	brightness int,
) error {
	return s.runLightCall(func(client hueBridge) error {
		return client.SetLightColourXY(ctx, lightID, point, brightness)
	})
}
