# Proposal

## Why

The alarm editor's Chromecast settings lean on free-form text fields for
display offset, display duration, and board intro, and on a free-text
field for a custom board timeline. Free-form entry invites typos the
server can only silently adapt away, and offers no guidance on what
values or views are valid. Guided selections remove the guesswork:
users pick from the options the system actually supports, with a
custom escape hatch where free input is still needed.

## What Changes

- Display offset becomes a dropdown of pre-populated minute options
  (0, 1, 2, 5, 10, 15) plus a "Custom…" entry that reveals a numeric
  input, replacing the default free-form field.
- Display duration becomes a dropdown of pre-populated minute options
  (5, 10, 15, 30, 45, 60, 90) plus a "Custom…" entry that reveals a
  numeric input.
- The board timeline's "Custom…" entry keeps its place beside the
  preset dropdown, but its free-text field is replaced by a structured
  ordered picker over the server's view catalog: the user selects
  views and orders them, and the picker composes the view order
  expression stored as the alarm's board timeline.
- Board intro becomes a dropdown offering "None", the timeline
  presets, and the server's board views, replacing the free-text
  field.
- Stored values that fall outside the offered options (a custom
  minute count, or an expression that matches no offered entry) are
  never lost or silently rewritten: they remain selectable, save back
  unchanged, and are surfaced through the custom escape hatch.
- No server changes: the server already accepts these expressions and
  already exposes the presets (`GET /api/v1/board/timeline/presets`)
  and the view catalog (`availableViews` in `GET
  /api/v1/board/timeline`).

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `alarm-management`: the editor's Chromecast settings move from
  free-form entry to guided selection — the "Board preset selection
  in the alarm editor" requirement's custom order entry becomes a
  structured picker instead of typed text, and a new requirement
  covers the guided display offset, display duration, and board
  intro selection with their custom fallbacks and stored-value
  preservation.

## Impact

- `apps/pi_alarm_clock_mobile/lib/features/alarms/presentation/widgets/chromecast_settings_sheet.dart`
  — offset, duration, custom timeline, and intro inputs become
  guided selections.
- `apps/pi_alarm_clock_mobile/lib/features/alarms/application/alarm_editor_controller.dart`
  — editor state and setters for the new selection modes.
- `apps/pi_alarm_clock_mobile/lib/features/alarms/application/device_options_controller.dart`
  — loads the view catalog alongside presets for the sheet's option
  lists.
- Widget tests in
  `test/features/alarms/presentation/widgets/chromecast_settings_sheet_test.dart`
  and `test/features/alarms/presentation/alarms_form_screen_test.dart`;
  controller tests in `device_options_controller_test.dart`.
- No server or API changes; the stored alarm schema
  (`boardTimeline`, `boardIntro`, `displayOffsetMinutes`,
  `displayDurationMinutes`) is untouched.
