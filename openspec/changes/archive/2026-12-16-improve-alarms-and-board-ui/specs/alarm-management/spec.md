# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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
