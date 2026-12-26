# Spec Delta

## MODIFIED Requirements

### Requirement: Haptic feedback on key actions

When the device-level haptics setting is on, the app SHALL give haptic
feedback when the user toggles an alarm, triggers a stop control, or
saves an edit, so key moments register without looking at the screen.
When the device-level haptics setting is off, no haptic feedback SHALL
be given for these actions.

#### Scenario: Tapping stop

- **WHEN** the user taps a stop control and the device-level haptics
  setting is on
- **THEN** the device gives haptic feedback as the stop calls are
  dispatched

#### Scenario: Tapping stop with haptics off

- **WHEN** the user taps a stop control and the device-level haptics
  setting is off
- **THEN** no haptic feedback is given

## ADDED Requirements

### Requirement: Screen content clears system insets

Every screen's content SHALL lay out below the status bar and clear of
the display cutout, and above the system navigation area, so no content
or control sits under a system inset on devices with notches or punch
hole cameras.

#### Scenario: Opening the Manage tab on a notched device

- **WHEN** the user opens the Manage tab on a device with a display
  cutout
- **THEN** the sub-view switch and the board, calendar, and services
  content are all fully visible below the cutout, with no inset applied
  twice to any sub-view

#### Scenario: Opening the settings screen on a notched device

- **WHEN** the user opens the settings screen on a device with a display
  cutout
- **THEN** the settings content starts below the status bar and cutout

### Requirement: Firing haptic is configurable per device and per alarm

When an alarm starts firing, the device SHALL give haptic feedback when
the device-level haptics setting is on and the alarm's own haptic
override is on, after the alarm's configured start delay. The
device-level setting SHALL be configurable in the settings window and
the per-alarm override and delay SHALL be configurable in the alarm
editor; both SHALL be stored per device. Haptic feedback SHALL only be
given while the app is alive: no haptic is owed when the app is not
running.

#### Scenario: Alarm fires with haptics enabled

- **WHEN** an alarm with its haptic override on starts firing and the
  device-level setting is on
- **THEN** the device gives haptic feedback once the alarm's configured
  start delay has elapsed

#### Scenario: Device-level setting is off

- **WHEN** an alarm starts firing and the device-level haptics setting
  is off
- **THEN** no haptic feedback is given, whatever the alarm's override

#### Scenario: Alarm's override is off

- **WHEN** an alarm whose haptic override is off starts firing and the
  device-level setting is on
- **THEN** no haptic feedback is given for that alarm

#### Scenario: Start delay is configured

- **WHEN** an alarm with a start delay of N minutes starts firing
- **THEN** the haptic feedback is given N minutes after the alarm starts,
  not at the start itself

#### Scenario: App is not alive

- **WHEN** an alarm starts firing while the app is not running
- **THEN** no haptic feedback is given; closed-app vibration is out of
  scope for this capability
