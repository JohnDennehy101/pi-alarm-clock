# App Usability Specification

## Purpose

How the app talks to the user: errors they can read and act on,
friction before destructive actions, feedback after every action, and
inputs that prevent mistakes instead of ignoring them.

## Requirements

### Requirement: Human-readable errors with recovery

Whenever a server or client error surfaces, the app SHALL show a
human-readable sentence describing what failed, SHALL NOT show raw
exception text or stack details to the user, and SHALL offer a retry
action wherever the failed operation can be retried. When the server's
response explains the failure, the app SHALL show that explanation in
preference to a generic message. A shown error SHALL be dismissible or
clear on the next successful action.

#### Scenario: A status load fails

- **WHEN** a screen's load call fails
- **THEN** the screen shows a plain-language message with a Retry
  action instead of the exception's text

#### Scenario: An edit fails

- **WHEN** an edit action fails and the user retries it successfully
- **THEN** the error disappears and the acknowledged state is shown

#### Scenario: The server explains the error

- **WHEN** an action fails and the server's response carries an error
  message (for example a missing device or an unavailable speaker)
- **THEN** the app shows that message instead of a generic
  server-error sentence

### Requirement: Destructive actions require confirmation

The app SHALL require explicit confirmation before a destructive
action — deleting a board preset, deleting a calendar entry, stopping
all services from the services screen — and SHALL identify what will
be destroyed in the confirmation. The home screen's firing-alarm stop
control SHALL NOT require confirmation: stopping a firing alarm SHALL
remain a single tap.

#### Scenario: Deleting a preset

- **WHEN** the user taps a preset's delete action
- **THEN** the app asks for confirmation naming the preset before the
  delete call is made, and cancelling leaves the preset in place

#### Scenario: Stopping a firing alarm

- **WHEN** an alarm is firing and the user taps the stop control on
  the home screen
- **THEN** every stop call is dispatched immediately, with no
  confirmation in between

### Requirement: Consistent loading and empty states

Every screen SHALL show the same kind of loading indication while its
data loads, and every list SHALL show an empty state when it has
nothing to display, instead of blank space.

#### Scenario: A screen whose data is loading

- **WHEN** any screen is waiting on its data
- **THEN** it shows the app's loading indication, not a bare text line
  or a blank gap

#### Scenario: A list with nothing in it

- **WHEN** a list has no entries (for example a board with no presets)
- **THEN** the screen says so in place of the list

### Requirement: Success feedback for user actions

When a user action changes server state and succeeds, the app SHALL
confirm it with a transient on-screen message.

#### Scenario: Saving an edit

- **WHEN** the user saves an edit (for example a view's timing) and the
  server acknowledges it
- **THEN** the app shows a brief confirmation message in addition to
  settling the control to the acknowledged state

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

### Requirement: Inputs prevent mistakes

Date selection SHALL use a date picker, not a free-text date field.
Numeric fields SHALL validate their input and explain what is wrong
when it is invalid, instead of silently ignoring it.

#### Scenario: Picking a day

- **WHEN** the user chooses a date on the calendar screen
- **THEN** they pick it from a date picker and cannot enter an invalid
  date string

#### Scenario: Entering an invalid duration

- **WHEN** the user types a non-numeric value into a duration field and
  saves
- **THEN** the field shows a validation message and no request is sent

### Requirement: Accessibility minimums

Interactive elements SHALL meet the platform's minimum touch target
size, and interactive controls without a visible label SHALL carry a
tooltip or semantics label. Status SHALL NOT be conveyed by color
alone.

#### Scenario: Browsing with a screen reader

- **WHEN** a screen reader or large-pointer setting is active
- **THEN** every tappable control is reachable, described, and large
  enough to hit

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
