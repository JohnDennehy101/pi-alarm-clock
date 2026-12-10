# Design

## Context

The server's alarm schema (`server/internal/alarm/alarm.go`) carries
four settings groups: `sonos`, `hue`, `kasa` (enabled, plugIds), and
`chromecast` (enabled, deviceId, display offset, display duration,
timeline, intro). The app's alarm model
(`apps/pi_alarm_clock_mobile/lib/features/alarms/domain/models/alarm.dart`)
models only Sonos and Hue; its `toJson` omits the other two entirely, and
the server decodes absent fields to zero values on PUT — the data-loss
bug this change fixes first. The editor's device options come from
`device_options_controller.dart`, which currently loads Sonos groups and
Hue lights.

## Goals / Non-Goals

**Goals:**

- Full alarm model parity with the server schema, with lossless saves.
- Kasa and Chromecast settings sheets in the editor, shaped like the
  existing Sonos/Hue sheets.
- Server validation errors surfaced in the form.

**Non-Goals:**

- Manual (non-alarm) device control — a separate change
  (`add-stop-and-services-control`).
- New server endpoints or schema changes — the API already supports
  everything here.
- Board timeline content editing — the alarm editor stores the timeline
  text the server carries; managing presets is a later change.

## Decisions

**1. Lossless model first.** Add `KasaSettings` and `ChromecastSettings`
to the app model mirroring the server's JSON shapes exactly, parsed in
`fromJson` and always emitted in `toJson` (no `omitempty`-style
skipping that could resurrect the bug). This alone fixes the data loss
before any UI lands.

**2. Editor sheets mirror the existing pattern.** `kasa_settings_sheet`
and `chromecast_settings_sheet` copy the structure of
`hue_settings_sheet`/`sonos_settings_sheet`: service toggle, option list
fetched when the editor opens, and the same unavailable/empty states.
The device options controller grows Kasa plug and Chromecast device
loaders alongside its existing Sonos/Hue loaders.

**3. Validation errors map to sections.** The server returns field-level
messages (for example "at least one Kasa plug is required"); the editor
maps them to the relevant sheet and falls back to a form-level banner
for anything unmapped. No client-side duplicate validation — the server
stays the single validator, matching the app's current approach.

## Risks / Trade-offs

- [Device options fetch failures make the editor feel broken] → Each
  loader fails independently and shows an inline retry, mirroring how
  the Sonos/Hue loaders already behave; a failing loader never blocks
  saving the alarm with its existing selection.
- [Server schema evolves and the app silently drops a new field again] →
  Accepted for now: the model is hand-written JSON mapping. A
  generated-client or raw-JSON-preservation layer is a future change if
  this recurs.

## Migration Plan

App-side only; no server, schema, or stored-alarm changes. Shipping the
model fix immediately stops the data loss; the editor sheets follow.
Rollback is reverting the app.

## Open Questions

- None — the server field names and validation messages were read from
  `server/internal/alarm/` and `server/internal/app/alarm.go` directly.
