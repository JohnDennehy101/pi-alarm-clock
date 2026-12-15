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

The app SHALL give haptic feedback when the user toggles an alarm,
triggers a stop control, or saves an edit, so key moments register
without looking at the screen.

#### Scenario: Tapping stop

- **WHEN** the user taps a stop control
- **THEN** the device gives haptic feedback as the stop calls are
  dispatched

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
