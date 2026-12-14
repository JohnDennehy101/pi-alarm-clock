# Spec Delta

## Purpose

The home screen is a glanceable clock dashboard that stays calm until
an alarm needs stopping, at which point stopping is the only thing on
the screen.

## ADDED Requirements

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
their individual outcomes SHALL remain reachable from it.

#### Scenario: An alarm fires

- **WHEN** an alarm is firing and the user looks at the home screen
- **THEN** the stop control dominates the screen with the alarm's name
  and time, and one tap stops everything the alarm controls

#### Scenario: Stopping one service

- **WHEN** the user expands the firing-alarm stop control
- **THEN** the per-service stop rows are available, each stopping just
  its service and showing its own outcome, as before
