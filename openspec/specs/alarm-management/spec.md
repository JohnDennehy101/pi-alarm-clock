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
of typing a preset name as free text, while keeping a custom option
for an explicit view order. The selection SHALL be stored as the
alarm's board timeline, which the server resolves to a preset when the
name matches one.

#### Scenario: Choosing a preset

- **WHEN** the user selects a preset in the alarm's Chromecast settings
  and saves the alarm
- **THEN** the alarm's board timeline is the selected preset's name,
  and saving then reloading the alarm shows the same preset selected

#### Scenario: Choosing a custom order

- **WHEN** the user leaves the preset unselected and enters a custom
  view order
- **THEN** the alarm saves with that order as its board timeline

#### Scenario: Presets unavailable at edit time

- **WHEN** the preset list cannot be loaded while editing an alarm
- **THEN** the editor explains the failure and still allows a custom
  order to be entered
