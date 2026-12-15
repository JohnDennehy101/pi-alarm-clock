# Proposal

## Why

The first real-device pass over the new UI surfaced thirteen defects: broken
control dispatch (stop-all, Chromecast display), controls that lie about or
ignore device state (volume, brightness, Hue on/off, Kasa toggle, audio),
alarm-management gaps (no delete, Sonos forced, one-off alarms failing to
save), a firing alarm that never announces itself and then blocks the whole
app in red, and two silent failures (calendar first load, device revoke).
None are covered by the current suites — every one is untested behavior.

## What Changes

- **Chromecast device resolution**: when no Chromecast is explicitly
  selected, the server resolves the target from its discovered devices
  instead of rejecting stop and display requests with "deviceId is
  required".
- **Controls reflect real device state**: the server exposes the current
  audio volume, the app loads Hue light state and volume on the services
  screen, and the Kasa plug state the server returns reflects switches it
  just made — so sliders and toggles show the truth instead of invented
  defaults (max volume) or stale state (plug snapping back, stateless Hue
  on/off buttons).
- **Honest errors and audio feedback**: server-provided error messages
  (for example "deviceId is required", "no Sonos speaker connected") are
  shown to the user instead of a generic "returned an error" sentence, and
  the audio section shows what is playing so a working control is visibly
  working.
- **Alarm management**: alarms can be deleted from the app (with
  confirmation); Sonos audio becomes optional when creating an alarm
  (server schema gains `sonos_enabled`, mirroring the other device
  settings); one-off alarms save with an RFC3339 date the server accepts.
- **Firing alarm, gently**: while an alarm fires, the home screen shows a
  prominent panel in the app's normal theme colors — not a red
  full-screen takeover — with the dashboard and tabs still usable; it
  appears by itself as the alarm fires, without a manual refresh, and ends
  when every controlled service has stopped.
- **Calendar first load**: the server's calendar config response never
  reports a null entry list on a cold start, and the app tolerates a
  missing list, so the first load succeeds.
- **Revoke feedback**: revoking a paired device confirms success or shows
  the failure, and revoking the device in use explains the sign-out
  instead of silently landing on the pairing screen.

## Capabilities

### New Capabilities

- none

### Modified Capabilities

- `services-control`: service controls must reflect actual device state
  (volume, Hue lights, Kasa plug), Chromecast stop and display must
  resolve a device without an explicit selection, and audio control
  outcomes must be visible (playing state, real error text).
- `alarm-management`: alarms can be deleted from the app, an alarm can
  be saved without Sonos audio, and one-off alarms save their date
  correctly.
- `home-overview`: the firing presentation becomes a non-blocking panel
  in theme colors that appears automatically when an alarm fires, instead
  of a red full-screen takeover that only appears on manual refresh.
- `calendar-management`: the calendar screen loads its data on first
  entry, including against a freshly started server.
- `device-pairing-management`: revocation reports its outcome, including
  for the device in use.
- `app-usability`: human-readable errors include the explanation the
  server provided, not just a generic failure sentence.

## Impact

- **Code**: server — `internal/api/chromecast.go` (device fallback),
  `internal/app/kasa.go` (plug state after switch), `internal/audio` +
  `internal/api/audio.go` (volume read), `internal/app/calendar_api.go`
  (config projection), `internal/alarm` + `internal/app/alarm.go` +
  `internal/scheduler/scheduler.go` + `internal/app/alarm_executor.go`
  (optional Sonos, including a new `sonos_enabled` column via
  migration). App — services screen widgets and controller (state-truth,
  audio feedback), `widgets/shared/user_message.dart` (server error
  text), alarms feature (delete UI, optional Sonos, RFC3339 date), home
  feature (periodic firing evaluation, restyled firing panel), settings
  (revoke feedback), calendar model (null-tolerant entries parse).
- **API**: additive — `GET /api/v1/audio/volume`; alarm payload gains
  `sonos_enabled` (absent means enabled for backward compatibility);
  `GET /api/v1/calendar/config` never emits `entries: null`; Kasa plug
  responses reflect post-switch state. **BREAKING for the server's
  database**: new migration adds `sonos_enabled` to the alarms table.
- **Dependencies**: none new.
- **Deploy target**: server + app; the migration runs on server deploy.
