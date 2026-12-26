# Spec Delta

## ADDED Requirements

### Requirement: Alarm deletion from the app

The mobile app SHALL let the user delete an alarm from the alarm list,
asking for confirmation that names the alarm before the delete request
is sent, and SHALL remove the alarm from the list when the server
acknowledges the deletion.

#### Scenario: Deleting an alarm

- **WHEN** the user chooses to delete an alarm and confirms
- **THEN** the delete request is sent and the alarm disappears from the
  list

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
