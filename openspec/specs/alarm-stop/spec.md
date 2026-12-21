# Alarm Stop Specification

## Purpose

The mobile app can stop a fired alarm — audio, lighting, plugs, and
board — through one control that calls the per-service stop endpoints,
and can stop any single service on its own.

## Requirements

### Requirement: Stopping a fired alarm

The mobile app SHALL offer a stop control when an alarm is firing and
SHALL stop everything that alarm controls by calling the existing
per-service stop endpoints: audio stop, the alarm's Sonos group stop,
Hue lights off, the alarm's selected Kasa plugs off, and Chromecast
board stop. A failure stopping one service SHALL NOT prevent the others
from being stopped, and the outcome of each stop SHALL be reported.

#### Scenario: Stop silences the alarm

- **WHEN** an alarm is firing and the user taps stop
- **THEN** audio stops, the Sonos group stops, Hue lights turn off, the
  alarm's selected Kasa plugs turn off, and the Chromecast board stops

#### Scenario: One service failing does not block the rest

- **WHEN** stop is tapped and one service's stop call fails (for
  example, the plug is unreachable)
- **THEN** the remaining services are still stopped and the failure is
  shown to the user

### Requirement: Stopping individual services during an alarm

The stop control SHALL be expandable to show one stop action per service
the alarm controls (audio, Sonos, Hue, Kasa plugs, Chromecast board), so
the user can stop a single service while the others keep running. Each
individual stop SHALL call the same endpoint the stop-all control uses
for that service and SHALL report its own outcome.

#### Scenario: Stopping only one service

- **WHEN** an alarm is firing with audio, Hue, and Kasa active, and the
  user stops only the audio
- **THEN** audio stops while the lights and plugs are untouched

#### Scenario: An individual stop fails

- **WHEN** the user stops one service and that call fails
- **THEN** the failure is shown against that service, the other services
  are unaffected, and their stop actions remain available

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
