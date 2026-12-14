# Proposal

## Why

The board timeline (what the Chromecast dashboard shows: views, order,
intro) and the calendar (day entries, advent assignments, the seasonal
video) are managed today only through the server's API or the Pi-side
dashboard. The mobile app cannot manage either — the remaining
functionality the API offers that the app does not surface, apart from
paired-device management.

## What Changes

- Add a board screen: view the current timeline, edit view content,
  reorder views, edit the intro, and manage timeline presets (list,
  create, update, delete) through the board timeline endpoints.
- Add a calendar screen: browse a day (day view), create and delete day
  entries, list and assign advent assignments, edit the calendar image
  configuration, and trigger the calendar video render with its status
  endpoint.
- Add paired-device management: list paired devices and revoke one
  (`GET /api/v1/devices`, `DELETE /api/v1/devices/{id}`) in the app's
  settings.
- No server changes.

## Capabilities

### New Capabilities

- `board-management`: The mobile app manages the Chromecast board
  timeline — views, order, intro, and presets — through the board
  timeline endpoints.
- `calendar-management`: The mobile app manages calendar day entries,
  advent assignments, image configuration, and the seasonal video
  render through the calendar endpoints.
- `device-pairing-management`: The mobile app lists its paired devices
  and revokes access for one.

### Modified Capabilities

<!-- All three are new mobile-app surfaces over unchanged server
     behavior; no existing capability's requirements change. -->

## Impact

- **Code**: new `apps/pi_alarm_clock_mobile/lib/features/board/` and
  `lib/features/calendar/` feature modules following the app's feature
  layout; `lib/features/settings/` gains the paired-device list and
  revoke; navigation gains the board and calendar tabs.
- **API**: none — the board timeline, calendar, and devices endpoints
  already exist.
- **Dependencies**: none new.
- **Deploy target**: no server change.
