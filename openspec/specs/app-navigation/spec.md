# App Navigation Specification

## Purpose

The app's primary navigation: three bottom tabs, with the management
surfaces grouped under one tab and settings one tap away.

## Requirements

### Requirement: Three-tab navigation

The app's bottom navigation SHALL offer three tabs: Home, Alarms, and
Manage. Manage SHALL host the services, board, and calendar screens as
switchable sub-views, each keeping its state while the user switches
between them. Each tab SHALL keep its state while the user switches
tabs.

#### Scenario: Switching management sub-views

- **WHEN** the user opens Manage, picks the board sub-view, switches to
  services, and returns to board
- **THEN** the board sub-view is where they left it, without reloading

### Requirement: Settings is a pushed page

The settings screen SHALL be reached from an action in the app bar,
not from a tab, and SHALL behave as a page pushed above the current
screen.

#### Scenario: Opening settings

- **WHEN** the user taps the settings action in the app bar
- **THEN** the settings page opens over the current screen and going
  back returns to it unchanged

### Requirement: Device status tiles navigate to their service

Tapping a device status tile on the home screen SHALL take the user to
that service's section on the Manage tab, with that section expanded.

#### Scenario: Jumping from a status tile

- **WHEN** the user taps the Sonos status tile on the home screen
- **THEN** the app opens the Manage tab on the services sub-view with
  the Sonos section expanded
