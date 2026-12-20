# alarm-management Specification

## Purpose

The mobile app manages the full alarm schedule: creating, editing,
enabling, and deleting alarms with every settings group the server
supports, without losing fields it does not display.

## Requirements

### Requirement: Alarm settings parity

The mobile app SHALL represent every settings group the server's alarm
schema carries (Sonos, Hue, Kasa, Chromecast) and SHALL send all of them
back unchanged on save unless the user edited them, so a save through the
app never drops or resets settings from other clients.

#### Scenario: Editing an alarm preserves untouched settings

- **WHEN** an alarm with Kasa and Chromecast settings is loaded, edited,
  and saved through the app
- **THEN** the saved alarm retains its Kasa and Chromecast settings
  exactly as they were

#### Scenario: Round trip through the app

- **WHEN** an alarm created in another client is listed, opened, and
  saved in the app with no changes
- **THEN** the stored alarm is unchanged, including all settings groups

### Requirement: Kasa and Chromecast selection in the editor

The alarm editor SHALL let the user enable and disable Kasa plug control
and select plugs from those the server has discovered, and enable and
configure Chromecast board display and select a discovered device,
fetching options from the device endpoints when the editor opens.

#### Scenario: Selecting plugs and a board device

- **WHEN** the editor is opened with the Kasa and Chromecast services
  available
- **THEN** discovered plugs and Chromecast devices are selectable, and
  saving stores the selection on the alarm

#### Scenario: Service unavailable at edit time

- **WHEN** the Kasa or Chromecast service reports no devices or is
  unavailable
- **THEN** the editor shows the unavailability instead of a spinner or
  crash, and any previously saved selection is retained and saved back
  unchanged

#### Scenario: Validation feedback

- **WHEN** the user saves an alarm the server rejects (for example,
  Kasa enabled with no plugs)
- **THEN** the form shows the server's validation error against the
  relevant section instead of a generic failure

### Requirement: Alarm deletion from the app

The mobile app SHALL let the user delete an alarm from the alarm list
through an overflow action on the alarm's row — not a permanently
visible delete icon — asking for confirmation that names the alarm
before the delete request is sent, and SHALL remove the alarm from the
list when the server acknowledges the deletion.

#### Scenario: Reaching the delete action

- **WHEN** the user opens an alarm row's overflow action
- **THEN** delete is offered there, and the row itself shows no
  standalone delete icon

#### Scenario: Deleting an alarm

- **WHEN** the user chooses to delete an alarm from the overflow
  action and confirms
- **THEN** the delete request is sent and the alarm disappears from
  the list

#### Scenario: Cancelling a deletion

- **WHEN** the user chooses to delete an alarm and cancels the
  confirmation
- **THEN** no request is sent and the alarm remains in the list

### Requirement: Alarms without Sonos audio

The mobile app SHALL allow creating and saving an alarm with Sonos
audio disabled, and the server SHALL store and fire such an alarm
without requiring a Sonos group or radio station. A firing alarm with
Sonos audio disabled SHALL skip the audio leg without error.

#### Scenario: Creating an alarm without Sonos

- **WHEN** the user creates an alarm with Sonos audio disabled and saves
- **THEN** the alarm is stored without a Sonos target or station and
  appears in the list

#### Scenario: A Sonos-less alarm fires

- **WHEN** an alarm with Sonos audio disabled reaches its fire time
- **THEN** its other enabled device legs run and the audio leg is
  skipped without a failure

### Requirement: One-off alarms save their date

The mobile app SHALL send a one-off alarm's date in a format the server
accepts, so creating and updating a one-off alarm succeeds the same as
a recurring one, and the saved alarm round-trips with its date intact.

#### Scenario: Creating a one-off alarm

- **WHEN** the user creates a one-off alarm for a date and saves
- **THEN** the save succeeds and the alarm lists with that date

#### Scenario: Editing a one-off alarm

- **WHEN** the user opens a one-off alarm, changes nothing, and saves
- **THEN** the save succeeds and the alarm keeps its date

### Requirement: Alarms load without a phantom error

The alarms view SHALL load its alarms on first entry without showing
an error state caused by the app's startup sequence: the app SHALL NOT
begin its initial alarm data load before the server connection is
configured. A load failure SHALL only be presented as an error when
the request itself genuinely failed against the configured server.

#### Scenario: Navigating to alarms first

- **WHEN** the app has started and the user navigates to the alarms
  view for the first time
- **THEN** the alarms load and are shown, or a loading state is shown
  while they load, without the error state appearing first

#### Scenario: A genuine failure still surfaces

- **WHEN** the alarm load fails against the configured server
  (for example the server is unreachable)
- **THEN** the alarms view shows the error state with its retry
  action, and a successful retry shows the alarms

### Requirement: Board preset selection in the alarm editor

The alarm editor's Chromecast settings SHALL let the user choose the
board timeline from the timeline presets the server exposes, instead
of typing a preset name as free text. The custom option SHALL compose
an explicit view order through a structured ordered picker over the
board views the server exposes, not through typed text. A preset
selection SHALL be stored as a reference to the stored preset; a
custom order SHALL be stored as the alarm's view-order expression.

#### Scenario: Choosing a preset

- **WHEN** the user selects a preset in the alarm's Chromecast
  settings and saves the alarm
- **THEN** the alarm stores a reference to the selected preset, and
  saving then reloading the alarm shows the same preset selected

#### Scenario: Choosing a custom order

- **WHEN** the user selects the custom option, chooses views from
  the server's view catalog, arranges their order in the picker, and
  saves the alarm
- **THEN** the alarm's board timeline is the composed view order, and
  reloading the alarm shows the same views selected in the same order

#### Scenario: Per-view timing survives editing

- **WHEN** a stored custom order carries per-view timing (for
  example `weather:30`) and the user edits the selection's views or
  order in the picker
- **THEN** each retained view's per-view timing is carried over to
  the saved order

#### Scenario: A stored custom order round-trips

- **WHEN** an alarm whose board timeline is a view order that matches
  no preset is opened and saved without edits
- **THEN** the stored board timeline is unchanged

#### Scenario: Presets unavailable at edit time

- **WHEN** the preset list cannot be loaded while editing an alarm
- **THEN** the editor explains the failure and still allows a custom
  order to be composed from the server's view catalog

#### Scenario: View catalog unavailable at edit time

- **WHEN** the view catalog cannot be loaded while editing an alarm
- **THEN** the editor explains the failure, presets that did load
  remain selectable, and the stored board timeline is saved back
  unchanged

### Requirement: Guided display timing in the alarm editor

The alarm editor's Chromecast settings SHALL set display offset and
display duration through dropdowns of pre-populated minute options —
offset offering 0, 1, 2, 5, 10, and 15 minutes, duration offering 5,
10, 15, 30, 45, 60, and 90 minutes — each with a custom entry that
reveals a numeric input for any other value. A stored value outside
the offered options SHALL be surfaced through the custom entry and
save back unchanged.

#### Scenario: Choosing an offered option

- **WHEN** the user picks offered minute options for display offset
  and display duration and saves the alarm
- **THEN** the alarm stores those values, and reloading the alarm
  shows the same options selected

#### Scenario: Entering a custom duration

- **WHEN** the user selects the custom entry for display duration,
  types a minute count, and saves the alarm
- **THEN** the alarm stores the typed value, and reloading the alarm
  shows the custom entry selected with the typed value

#### Scenario: A stored custom value is preserved

- **WHEN** an alarm with a display offset or duration outside the
  offered options is opened and saved without edits
- **THEN** the value is shown through the custom entry and the saved
  alarm keeps it unchanged

### Requirement: Guided board intro in the alarm editor

The alarm editor's Chromecast settings SHALL set the board intro
through a dropdown offering no intro, the timeline presets, and the
board views the server exposes, storing the selection as the
alarm's board intro. An intro other than none SHALL offer a
duration that overrides how long the intro plays, in place of the
resolved views' default durations. A stored intro that matches no
offered option SHALL remain its own selectable entry and save back
unchanged.

#### Scenario: Choosing no intro

- **WHEN** the user selects the no-intro option and saves the alarm
- **THEN** the alarm's board intro is empty, and reloading the alarm
  shows the no-intro option selected

#### Scenario: Choosing a preset or view as intro

- **WHEN** the user selects a timeline preset or a board view as the
  intro and saves the alarm
- **THEN** the alarm's board intro is that preset or view name, and
  reloading the alarm shows the same entry selected

#### Scenario: Choosing an intro duration

- **WHEN** the user selects an intro other than none, chooses an
  intro duration, and saves the alarm
- **THEN** the stored alarm carries the intro and the chosen
  duration, the intro plays for that duration when the alarm casts,
  and reloading the alarm shows the intro and the duration selected

#### Scenario: A stored intro without a duration round-trips

- **WHEN** an alarm with an intro set and no intro duration is
  opened and saved without edits
- **THEN** the stored intro and the absence of a duration are
  unchanged, and the intro plays for the resolved views' default
  durations

#### Scenario: A stored unmatched intro is preserved

- **WHEN** an alarm whose board intro matches no offered option (for
  example a multi-view expression) is opened and saved without edits
- **THEN** the stored intro appears as its own selected entry and the
  saved alarm keeps it unchanged

#### Scenario: Options unavailable at edit time

- **WHEN** the presets or views cannot be loaded while editing an
  alarm
- **THEN** the editor explains the failure, and the stored intro is
  retained and saved back unchanged

### Requirement: Calendar selection in the alarm editor

The alarm editor's Chromecast settings SHALL let the user choose the
calendar the alarm's board cast renders, from the calendars the
server exposes, with a no-calendar option. The picker SHALL be
offered only while the selected board timeline — the chosen preset
or the composed custom order — includes a calendar view; a stored
calendar reference on a composition without calendar views is kept
unchanged and saved back as is. The selection SHALL be
stored as the alarm's calendar reference, and an unknown calendar
reference SHALL be rejected at save with the offending field named.
The board's calendar panels during the alarm SHALL render the chosen
calendar; with no calendar chosen they SHALL render no calendar
content.

#### Scenario: Choosing a calendar

- **WHEN** the user selects a calendar in the alarm's Chromecast
  settings and saves the alarm
- **THEN** the alarm stores the calendar reference, and saving then
  reloading the alarm shows the same calendar selected

#### Scenario: The picker follows the board composition

- **WHEN** the user selects a preset or composes a custom order
- **THEN** the calendar picker is offered only while that board
  timeline includes a calendar view, appearing when one is added
  and disappearing when none remains, with a stored reference kept
  unchanged while the picker is hidden

#### Scenario: Choosing no calendar

- **WHEN** the user selects the no-calendar option and saves the
  alarm
- **THEN** the alarm stores no calendar reference, and the board's
  calendar panels render no calendar content during that alarm

#### Scenario: An unknown calendar is rejected

- **WHEN** the alarm is saved with a calendar reference the server
  does not hold
- **THEN** the save is rejected naming the calendar field, and the
  alarm keeps its previously stored settings

#### Scenario: Calendars unavailable at edit time

- **WHEN** the calendar list cannot be loaded while editing an alarm
- **THEN** the editor explains the failure, the previously stored
  calendar is preserved, and saving keeps it unchanged

#### Scenario: The alarm's board renders the chosen calendar

- **WHEN** an alarm with a calendar reference fires and casts its
  board timeline
- **THEN** the board's calendar panels resolve that calendar's
  content for the cast's dates
