# Proposal

## Why

The alarm clock currently wakes the user through Sonos audio, Hue wake-up
lighting, and a Chromecast board display, but devices that only respond to a
plain power switch — a lamp, fan, or heater on a smart plug — cannot
participate. TP-Link Kasa smart plugs are a common, inexpensive way to power
such devices on the same LAN, and switching them on at alarm time completes the
wake-up setup without buying into another lighting ecosystem.

## What Changes

- Add a Kasa client package (`server/internal/kasa`) that discovers TP-Link
  Kasa smart plugs on the LAN and switches them on/off using the local
  legacy Kasa protocol (UDP discovery and TCP commands on port 9999),
  through the `cB-Sigma/tplink` library — no cloud account, no credentials.
- Add a Kasa service in the app layer, mirroring `HueService`: startup
  discovery, availability status, and plug listing.
- Add per-alarm Kasa settings: each alarm can enable plug control and select
  which discovered plugs it switches.
- When an alarm fires, every plug selected on that alarm is switched on.
  Failures on individual plugs are logged and never block the alarm's audio
  or board actions.
- Expose REST endpoints following the existing device pattern:
  `GET /api/v1/devices/kasa` (service status), `GET /api/v1/devices/kasa/plugs`
  (discovered plugs), and on/off controls for manual testing.

## Capabilities

### New Capabilities

- `kasa-plug-control`: The system discovers Kasa smart plugs on the LAN,
  exposes them for per-alarm selection, and switches the selected plugs on
  when an alarm fires.

### Modified Capabilities

<!-- openspec/specs/ is empty: there are no existing capability specs to
     modify. This change seeds the first capability specs. -->

## Impact

- **Code**: new `server/internal/kasa` package; new
  `server/internal/app/kasa.go` service; `server/internal/alarm` gains
  `KasaSettings`; `server/internal/app/alarm_executor.go` gains a
  `StartPlugControl` step; `server/internal/app/services.go` wires the
  service; `server/internal/api/router.go` and handlers gain device
  endpoints; `server/internal/app/alarm.go` gains settings validation;
  `server/internal/database` gains migration `000007_alarm_kasa` and the
  repository wiring (alarmColumns, scanAlarm, alarmValues, INSERT,
  UPDATE) for the two new kasa columns.
- **API**: additive JSON field `kasa` on alarm create/update; additive
  `GET /api/v1/devices/kasa*` endpoints. No breaking changes.
- **Dependencies**: one new module — `github.com/cB-Sigma/tplink`
  (Apache-2.0, pure Go) — replacing the originally planned stdlib-only
  client. The user's plugs (HS100/HS110, firmware 1.2.6) are legacy-only:
  the adapter uses the library's legacy transport (UDP 9999 discovery,
  TCP 9999 commands), and the library's KLAP/TPAP support covers any
  future plug purchase. Dev-only:
  `github.com/cB-Sigma/tplink-sim` as the test double.
- **Deploy target**: the Pi and any dev machine must be on the same LAN as
  the plugs; no cloud connectivity is required or used.
