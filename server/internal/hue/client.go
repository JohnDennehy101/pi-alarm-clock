package hue

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/openhue/openhue-go"
)

// hueBridgeRetryDelay is the pause before a single retry of a bridge
// call: a busy bridge usually recovers immediately.
const hueBridgeRetryDelay = 500 * time.Millisecond

// hueBridge is the subset of openhue.Home used by the client, so tests
// can inject a fake bridge.
type hueBridge interface {
	GetLights(ctx context.Context) (map[string]openhue.LightGet, error)
	UpdateLight(ctx context.Context, lightID string, body openhue.LightPut) error
}

// sleeper pauses between retry attempts; tests inject a no-op.
type sleeper func(d time.Duration)

// ColourPoint is a CIE xy gamut position for the bridge's colour
// lights. It groups the coordinates so colour updates take one value
// instead of a long argument list.
type ColourPoint struct {
	X, Y float64
}

// requireLightID validates a light ID before any bridge call. Guard lives
// here so future stricter ID validation happens in one place.
func requireLightID(lightID string) error {
	if strings.TrimSpace(lightID) == "" {
		return errors.New("hue light ID is required")
	}
	return nil
}

type Client struct {
	home  hueBridge
	ip    string
	sleep sleeper

	// mu serialises every bridge request: the Hue v2 bridge handles one
	// request at a time and starts timing out under concurrent load (for
	// example the alarm wake-up ramp and the festive ceremony lighting
	// driving the same light together).
	mu sync.Mutex
}

// bridgeCall runs one bridge request at a time, retrying once when it
// fails. Queued callers wait for the lock rather than racing the bridge.
func (c *Client) bridgeCall(ctx context.Context, call func() error) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	err := call()
	if err == nil || ctx.Err() != nil {
		return err
	}

	c.sleepForRetry()

	return call()
}

func (c *Client) sleepForRetry() {
	if c.sleep != nil {
		c.sleep(hueBridgeRetryDelay)
		return
	}
	time.Sleep(hueBridgeRetryDelay)
}

func NewClient(ctx context.Context, apiKey string) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("hue API key is required")
	}

	discovery, err := openhue.NewBridgeDiscovery(
		openhue.WithTimeout(3 * time.Second),
	).Discover()
	if err != nil {
		return nil, fmt.Errorf("discovering Hue bridge: %w", err)
	}

	home, err := openhue.NewHome(
		discovery.IpAddress,
		apiKey,
		openhue.WithRequestTimeout(10*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("creating Hue client: %w", err)
	}

	return &Client{
		home: home,
		ip:   discovery.IpAddress,
		sleep: func(d time.Duration) {
			time.Sleep(d)
		},
	}, nil
}

// newTestClient constructs a Client with a fake bridge and no-op sleeper
// for tests.
func newTestClient(bridge hueBridge) *Client {
	return &Client{
		home:  bridge,
		sleep: func(d time.Duration) {},
	}
}

func (c *Client) IP() string {
	return c.ip
}

func (c *Client) GetLights(ctx context.Context) (map[string]openhue.LightGet, error) {
	var lights map[string]openhue.LightGet

	err := c.bridgeCall(ctx, func() error {
		fetched, err := c.home.GetLights(ctx)
		if err != nil {
			return err
		}

		lights = fetched

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("getting Hue lights: %w", err)
	}

	return lights, nil
}

func (c *Client) SetLightPower(
	ctx context.Context,
	lightID string,
	on bool,
) error {
	if err := requireLightID(lightID); err != nil {
		return err
	}

	err := c.bridgeCall(ctx, func() error {
		return c.home.UpdateLight(ctx, lightID, openhue.LightPut{
			On: &openhue.On{
				On: on,
			},
		})
	})
	if err != nil {
		return fmt.Errorf("setting power for light %s: %w", lightID, err)
	}

	return nil
}

func (c *Client) SetLightBrightness(
	ctx context.Context,
	lightID string,
	brightness int,
) error {
	if err := requireLightID(lightID); err != nil {
		return err
	}

	if brightness < 0 || brightness > 100 {
		return errors.New("brightness must be between 0 and 100")
	}

	if brightness == 0 {
		return c.SetLightPower(ctx, lightID, false)
	}

	err := c.bridgeCall(ctx, func() error {
		return c.home.UpdateLight(ctx, lightID, openhue.LightPut{
			On: &openhue.On{
				On: true,
			},
			Dimming: &openhue.Dimming{
				Brightness: float32(brightness),
			},
		})
	})
	if err != nil {
		return fmt.Errorf("setting brightness for light %s: %w", lightID, err)
	}

	return nil
}

// forEachLight applies one per-light update to every light on the
// bridge, stopping at the first failure. The lights are fetched once
// up front, so all updates address the same snapshot.
func (c *Client) forEachLight(
	ctx context.Context,
	update func(ctx context.Context, lightID string) error,
) error {
	lights, err := c.GetLights(ctx)
	if err != nil {
		return err
	}

	for _, light := range lights {
		if err := update(ctx, light.Id); err != nil {
			return err
		}
	}

	return nil
}

func (c *Client) SetBrightness(ctx context.Context, brightness int) error {
	if brightness < 1 || brightness > 100 {
		return errors.New("brightness must be between 1 and 100")
	}

	return c.forEachLight(ctx, func(ctx context.Context, lightID string) error {
		return c.SetLightBrightness(ctx, lightID, brightness)
	})
}

func (c *Client) TurnOn(ctx context.Context) error {
	return c.forEachLight(ctx, func(ctx context.Context, lightID string) error {
		return c.SetLightPower(ctx, lightID, true)
	})
}

func (c *Client) TurnOff(ctx context.Context) error {
	return c.forEachLight(ctx, func(ctx context.Context, lightID string) error {
		return c.SetLightPower(ctx, lightID, false)
	})
}

func (c *Client) SetLightColourTemperature(
	ctx context.Context,
	lightID string,
	temperature int,
) error {
	if err := requireLightID(lightID); err != nil {
		return err
	}

	if temperature < 2000 || temperature > 6500 {
		return errors.New("colour temperature must be between 2000 and 6500 Kelvin")
	}

	mirek := 1000000 / temperature

	err := c.bridgeCall(ctx, func() error {
		return c.home.UpdateLight(ctx, lightID, openhue.LightPut{
			ColorTemperature: &openhue.ColorTemperature{
				Mirek: &mirek,
			},
		})
	})
	if err != nil {
		return fmt.Errorf("setting colour temperature for light %s: %w", lightID, err)
	}

	return nil
}

// SetLightColourXY sets a colour light to a CIE xy gamut position at the
// given brightness (0-100). Lights without a colour gamut reject the update;
// callers decide how to fall back (e.g. brightness-only).
func (c *Client) SetLightColourXY(
	ctx context.Context,
	lightID string,
	point ColourPoint,
	brightness int,
) error {
	if err := requireLightID(lightID); err != nil {
		return err
	}

	if brightness < 0 || brightness > 100 {
		return errors.New("brightness must be between 0 and 100")
	}

	put := openhue.LightPut{
		On: &openhue.On{
			On: true,
		},
		Color: &openhue.Color{
			Xy: openhue.GamutPosition{
				X: float32(point.X),
				Y: float32(point.Y),
			},
		},
	}

	if brightness > 0 {
		put.Dimming = &openhue.Dimming{
			Brightness: float32(brightness),
		}
	}

	err := c.bridgeCall(ctx, func() error {
		return c.home.UpdateLight(ctx, lightID, put)
	})
	if err != nil {
		return fmt.Errorf("setting colour for light %s: %w", lightID, err)
	}

	return nil
}
