# Proposal

## Why

A pass over the app surfaced four usability defects: the alarms view
opens into an error state on first navigation (retry always works), the
delete icon next to each alarm's toggle looks heavier than the row it
sits in, the board screen lists every timeline view flat
(`bus.map`, `bus.schedule`, …) with no grouping by source, and the
timeline presets that alarms can reference are invisible from both
ends — the alarm editor takes a raw text field while the board screen
never says which alarms use a preset.

## What Changes

- **Alarms load without a phantom error**: the app's eager startup
  loads currently run before the server base URL is configured, so the
  first alarm load fails with a configuration error and the alarms
  view opens into its error state even though a retry succeeds.
  Initial data loads will start only once the server connection is
  configured, so the first navigation to the alarms view shows alarms,
  a loading state, or a genuine failure — never the startup race's
  error.
- **Alarm deletion moves behind an overflow menu**: each alarm row
  keeps its enable toggle but hides deletion behind a three-dot
  overflow action (styled to match the row), keeping the destructive
  action out of the default row while preserving the existing
  confirmation dialog and error feedback.
- **Board views group by source**: the board screen's timeline list
  groups views under their source — a top level Bus group with map,
  schedule, and progress sub-items, a Weather group, a Calendar
  group — instead of a flat list of dotted names. Reordering and
  timing edits keep working on the individual views.
- **Per-alarm presets are visible at both ends**: the alarm editor's
  Chromecast settings replace the free-text "board timeline" field
  with a preset picker (plus a custom order option), and the board
  screen's preset list annotates each preset with the alarms whose
  Chromecast settings reference it.

## Capabilities

### New Capabilities

- none

### Modified Capabilities

- `alarm-management`: the alarms view loads on first entry without a
  bogus error state; alarm deletion is surfaced through an overflow
  action instead of a permanent delete icon; the alarm editor's
  Chromecast settings pick a board timeline preset (or custom order)
  instead of typing free text.
- `board-management`: the timeline's views are presented grouped by
  source (Bus, Weather, Calendar) rather than as a flat list, and each
  preset shows the alarms that reference it.

## Impact

- Mobile app (`apps/pi_alarm_clock_mobile`):
  `lib/bootstrap.dart` (eager controller loads move behind the
  configured-server point), the alarms view and its list item widget,
  the alarm editor's Chromecast settings sheet and editor controller
  (preset list source for the picker), the board screen's timeline
  views and presets sections, and their widget/controller tests.
- Server: no contract changes. The alarm `boardTimeline` field already
  accepts a preset name server-side; the preset picker reuses the
  existing timeline presets endpoint.
