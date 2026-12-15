# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Firing alarm takes over the home screen`
- TO: `### Requirement: Firing alarm panel`

## MODIFIED Requirements

### Requirement: Firing alarm panel

While an alarm is firing, the home screen SHALL show a prominent panel
presenting the alarm's name and time with a dominant stop control and
the expandable per-service stop rows, each showing its own outcome. The
panel SHALL use the app's normal theme colors — reserving error colors
for actual failures — and SHALL NOT replace the dashboard or block
navigation: the clock, date, next alarm, and device status remain
visible beneath it and the other tabs remain usable. The panel SHALL end
when every service the alarm controls has been stopped — even while
the alarm's fire window is still open — and SHALL remain while any of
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

## ADDED Requirements

### Requirement: Firing alarms appear without a refresh

While the app is open on the home screen, the firing presentation SHALL
appear on its own when an alarm's fire window begins, without the user
pulling to refresh or otherwise triggering a reload.

#### Scenario: An alarm reaches its fire time while the app is open

- **WHEN** the home screen is showing and an alarm's fire time arrives
- **THEN** the firing panel appears without any user action
