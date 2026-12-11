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
