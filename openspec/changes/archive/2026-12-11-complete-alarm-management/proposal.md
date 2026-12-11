# Proposal

## Why

The mobile app's alarm model and editor carry only the Sonos and Hue
settings; Kasa and Chromecast settings do not exist in the app at all.
Because the server decodes the full alarm struct on PUT, saving any
alarm through the app silently wipes its Kasa and Chromecast settings
(they decode to disabled/empty and are persisted that way) — active data
loss whenever an alarm is edited from a phone. Beyond the fix, the
editor should expose everything an alarm can do so the mobile app is a
complete management surface for the alarm schedule.

## What Changes

- Extend the app's alarm model with Kasa and Chromecast settings
  matching the server's alarm schema (`kasa`, `chromecast` JSON fields),
  so edits preserve settings the app does not show and can edit them.
- Add Kasa plug selection and Chromecast device selection to the alarm
  editor, shaped like the existing Sonos group and Hue light selection:
  options are fetched from the device endpoints at edit time.
- Keep the round trip lossless: fields the server knows are always sent
  back unchanged unless the user edits them.
- Expose the full per-alarm settings surface in the editor (enable
  toggle, schedule days/one-off date, time, Sonos, Hue, Kasa,
  Chromecast), mapping server validation errors to user-visible form
  errors.

## Capabilities

### New Capabilities

- `alarm-management`: The mobile app manages the full alarm schedule —
  creating, editing, enabling/disabling, and deleting alarms with every
  settings group the server supports, without losing fields it does not
  display.

### Modified Capabilities

<!-- openspec/specs/ has no mobile-app capability specs yet; this change
     seeds the first one. -->

## Impact

- **Code**: `apps/pi_alarm_clock_mobile/lib/features/alarms/` — alarm
  model, API service, editor controller, and the editor screen gain
  Kasa/Chromecast settings sheets mirroring `hue_settings_sheet.dart` and
  `sonos_settings_sheet.dart`; the device options controller gains Kasa
  plug and Chromecast device loading.
- **API**: none — the endpoints used (`GET/POST/PUT/DELETE
  /api/v1/alarms*`, `GET /api/v1/devices/kasa/plugs`,
  `GET /api/v1/devices/chromecast`, `GET /api/v1/devices/sonos/groups`,
  `GET /api/v1/devices/hue/lights`) already exist; this change is
  app-side only.
- **Dependencies**: none new.
- **Deploy target**: no server change; the Pi deployment is unaffected
  until the app ships.
