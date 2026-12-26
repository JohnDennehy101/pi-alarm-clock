# Alarm Stop Specification

## Purpose

The mobile app can stop a fired alarm — audio, lighting, plugs, and
board — through one control that calls the per-service stop endpoints,
and can stop any single service on its own.

## Requirements

### Requirement: Stopping a fired alarm

The mobile app SHALL offer a stop control when an alarm is firing and
SHALL stop everything that alarm controls by making the stop call of
each target row the panel shows for that alarm. A failure stopping one
target SHALL NOT prevent the others from being stopped, and the outcome
of each stop SHALL be reported.

#### Scenario: Stop silences the alarm

- **WHEN** an alarm is firing and the user taps stop
- **THEN** every target the alarm controls is stopped: its Sonos
  speaker or group, its Hue lights, its selected Kasa plugs, and its
  Chromecast board

#### Scenario: One service failing does not block the rest

- **WHEN** stop is tapped and one service's stop call fails (for
  example, the plug is unreachable)
- **THEN** the remaining services are still stopped and the failure is
  shown to the user

### Requirement: Stopping individual services during an alarm

The stop control SHALL be expandable to show one stop action per target
the firing alarm has configured, named as the alarm settings name it,
and SHALL NOT show services the alarm has not configured. Each
individual stop SHALL call the same endpoint the stop-all control uses
for that target and SHALL report its own outcome; an unresolvable name
SHALL fall back to a generic service label.

#### Scenario: Stopping only one service

- **WHEN** an alarm is firing with audio, Hue, and Kasa active, and the
  user stops only the audio
- **THEN** audio stops while the lights and plugs are untouched

#### Scenario: An individual stop fails

- **WHEN** the user stops one service and that call fails
- **THEN** the failure is shown against that service, the other services
  are unaffected, and their stop actions remain available

#### Scenario: Rows mirror the alarm's configuration

- **WHEN** the user expands the stop control of a firing alarm
- **THEN** the rows are exactly the alarm's configured targets, named as
  the alarm settings name them — for example the configured Sonos group
  rather than a generic Audio row plus a generic Sonos row

#### Scenario: An unconfigured service is not shown

- **WHEN** the firing alarm has no Kasa plug configured
- **THEN** no Kasa stop row appears in the expanded stop control

#### Scenario: A target name cannot be resolved

- **WHEN** a configured target's device list cannot be loaded (for
  example the Sonos groups request fails)
- **THEN** the row still appears with a generic service label and its
  stop call still works

### Requirement: Stop rows identify Kasa plugs by display name

Each per-service stop row for a Kasa plug SHALL identify the plug by its
display name (the alias the device APIs return, for example "Christmas
lights") — the same name shown when selecting plugs on the alarm form and
on the services screen — and SHALL NOT show the plug's raw device
identifier. When a plug's display name cannot be resolved, the row SHALL
show a generic Kasa plug label instead of the raw identifier.

#### Scenario: Stop row shows the plug's name

- **WHEN** an alarm is firing with Kasa plug control enabled and the user
  expands the firing-alarm panel's per-service stop rows
- **THEN** each Kasa row names its plug by its display name, matching the
  name shown on the alarm form's Kasa section

#### Scenario: A plug's name cannot be resolved

- **WHEN** a stop row's plug is no longer present in the discovered plug
  list (for example it was unplugged or renamed)
- **THEN** the row shows a generic Kasa plug label and never the raw device
  identifier, and the stop action still targets the correct plug
