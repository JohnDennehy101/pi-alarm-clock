# Proposal

## Why

A fired alarm runs audio, Hue lighting, Kasa plugs, and a Chromecast
board, but the mobile app has no way to stop any of it: there is no stop
control, and none of the manual service endpoints (Sonos play/stop/
volume/radio, Hue on/off/brightness, Kasa on/off, Chromecast display/
stop, audio play/stop/volume) appear in the app. The user has to reach
the Pi's dashboard or the native apps to silence or adjust anything.
The API already exposes every needed stop and control endpoint — the
app just does not use them.

## What Changes

- Add a prominent stop control when an alarm has fired (or is firing)
  that composes the existing per-service stops: `POST /api/v1/audio/stop`,
  the fired Sonos group's `POST /api/v1/devices/sonos/groups/{id}/stop`,
  `POST /api/v1/devices/hue/lights/off`, `POST /api/v1/devices/kasa/plugs/off`
  for the alarm's selected plugs, and `POST /api/v1/devices/chromecast/stop`.
  The control also expands to stop any single service on its own, for
  stopping the audio while the wake-up light keeps running, and vice
  versa.
- Add a services screen with manual control over the connected services:
  Sonos group play/stop/volume/radio, Hue lights on/off/brightness, Kasa
  plugs on/off, Chromecast board display/stop, and audio playback
  (play/stop/volume, radio station list).
- Show service status and last errors on the services screen (each
  device endpoint's status shape), with per-service rediscover/connect
  actions.
- No server changes: the app composes existing endpoints.

## Capabilities

### New Capabilities

- `alarm-stop`: The mobile app can stop a fired alarm — audio, lighting,
  plugs, and board — through one control that calls the per-service stop
  endpoints.
- `services-control`: The mobile app can manually control and monitor
  the connected services (Sonos, Hue, Kasa, Chromecast, audio playback)
  through the existing device and audio endpoints.

### Modified Capabilities

<!-- No existing capability's requirements change; both capabilities are
     new mobile-app surfaces over unchanged server behavior. -->

## Impact

- **Code**: `apps/pi_alarm_clock_mobile/lib/features/home/` gains the
  stop control and alarm-active state; a new
  `lib/features/services/` feature module holds the services screen,
  its API service, models, and widgets; the app's navigation gains a
  services tab.
- **API**: none — `POST /api/v1/audio/stop`, sonos group stop/volume,
  hue lights on/off/brightness, kasa plugs on/off, chromecast
  display/stop, `GET /api/v1/audio/radio-stations`, and the device status
  endpoints all exist.
- **Dependencies**: none new.
- **Deploy target**: no server change.
