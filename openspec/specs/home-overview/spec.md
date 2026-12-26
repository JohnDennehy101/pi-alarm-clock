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

### Requirement: Firing alarm panel

While an alarm is firing, the home screen SHALL show a prominent panel
presenting the alarm's name and time with a dominant stop control and
the expandable per-service stop rows, each showing its own outcome. The
panel SHALL use the app's normal theme colors — reserving error colors
for actual failures — and SHALL NOT replace the dashboard or block
navigation: the clock, date, next alarm, and device status remain
visible beneath it and the other tabs remain usable. The panel SHALL end
when every service the alarm controls has been stopped — even while the
alarm's fire window is still open — and SHALL remain while any of
those services is still running.

#### Scenario: An alarm fires

- **WHEN** an alarm is firing and the user looks at the home screen
- **THEN** a prominent panel shows the alarm's name and time with a
  dominant stop control, and the clock dashboard remains visible beneath
  it

#### Scenario: Stopping one service

- **WHEN** the user expands the firing-alarm panel
- **THEN** the per-service stop rows are available, each stopping just
  its service and showing its own outcome

#### Scenario: Everything has been stopped

- **WHEN** every service the firing alarm controls has been stopped,
  whether through stop-all or one row at a time, and the fire window
  is still open
- **THEN** the panel is gone and the home screen shows the clock
  dashboard

#### Scenario: One service still running

- **WHEN** the user stops some but not all of the firing alarm's
  services and the fire window is still open
- **THEN** the panel remains, with its per-service rows showing which
  services are stopped and which are still running

### Requirement: Firing alarms appear without a refresh

While the app is open on the home screen, the firing presentation SHALL
appear on its own when an alarm's fire window begins, without the user
pulling to refresh or otherwise triggering a reload.

#### Scenario: An alarm reaches its fire time while the app is open

- **WHEN** the home screen is showing and an alarm's fire time arrives
- **THEN** the firing panel appears without any user action

### Requirement: Device status covers every service

The home screen's device status SHALL show a tile for each service —
the Raspberry Pi, Sonos, Hue, Kasa, and Chromecast — each showing that
service's state from its status endpoint.

#### Scenario: Viewing device status

- **WHEN** the home screen shows its device status
- **THEN** all five services are listed with their current state

### Requirement: Home content respects system insets

The home screen's content — the clock dashboard and, while an alarm fires,
the firing-alarm panel above it — SHALL be laid out within the system's safe
areas: below the status bar and any display cutout (notch, camera hole
punch) at the top, and above the system navigation area at the bottom.
No content SHALL render underneath system bars or the cutout on any
supported device, including edge-to-edge Android devices.

#### Scenario: Opening the home screen on a notched device

- **WHEN** the user opens the home screen on a device with a status bar and
  a display cutout
- **THEN** the clock, date, and every other element sit fully below the
  status bar and cutout, with no content hidden underneath them

#### Scenario: An alarm fires on a notched device

- **WHEN** an alarm is firing and the firing-alarm panel appears at the top
  of the home screen
- **THEN** the panel's name, time, and stop control are fully visible below
  the status bar and cutout
