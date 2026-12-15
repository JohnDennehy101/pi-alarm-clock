# Home Overview Specification

## Purpose

The home screen is a glanceable clock dashboard that stays calm until
an alarm needs stopping, at which point stopping is the only thing on
the screen.

## Requirements

### Requirement: Clock-first home screen

The home screen SHALL present the current time as its primary and
largest element, readable at a glance from a distance, with the date,
the next alarm, and the device status beneath it.

#### Scenario: Glancing at the clock

- **WHEN** the user opens the home screen
- **THEN** the current time is the largest element on it, with the
  date, next alarm, and device status in descending prominence below

### Requirement: Firing alarm takes over the home screen

While an alarm is firing, the home screen SHALL present the stop
control as its dominant element, showing the alarm's name and time.
Stopping SHALL remain a single tap, and the per-service stop rows with
their individual outcomes SHALL remain reachable from it. The firing
presentation SHALL end when every service the alarm controls has been
stopped — even while the alarm's fire window is still open — and SHALL
remain while any of those services is still running.

#### Scenario: An alarm fires

- **WHEN** an alarm is firing and the user looks at the home screen
- **THEN** the stop control dominates the screen with the alarm's name
  and time, and one tap stops everything the alarm controls

#### Scenario: Stopping one service

- **WHEN** the user expands the firing-alarm stop control
- **THEN** the per-service stop rows are available, each stopping just
  its service and showing its own outcome, as before

#### Scenario: Everything has been stopped

- **WHEN** every service the firing alarm controls has been stopped,
  whether through stop-all or one row at a time, and the fire window
  is still open
- **THEN** the home screen shows the clock dashboard again, with no
  firing presentation

#### Scenario: One service still running

- **WHEN** the user stops some but not all of the firing alarm's
  services and the fire window is still open
- **THEN** the firing presentation remains, with its per-service rows
  showing which services are stopped and which are still running

### Requirement: Device status covers every service

The home screen's device status SHALL show a tile for each service —
the Raspberry Pi, Sonos, Hue, Kasa, and Chromecast — each showing that
service's state from its status endpoint.

#### Scenario: Viewing device status

- **WHEN** the home screen shows its device status
- **THEN** all five services are listed with their current state
