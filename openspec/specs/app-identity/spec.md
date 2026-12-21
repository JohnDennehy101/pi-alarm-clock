# App Identity Specification

## Purpose

Defines the app's user-visible identity on the device: the launcher icon,
the display name under that icon and in the app switcher, and the screen
shown while the app starts — on both Android and iOS.

## Requirements

### Requirement: Alarm-clock launcher icon

The app SHALL present a launcher icon depicting an alarm clock on both
Android and iOS, replacing the default framework icon, in every density and
size the platform requires (including adaptive-icon layers on Android).

#### Scenario: Finding the app on the device

- **WHEN** the user looks at the app drawer, home screen, or app switcher
  on Android or iOS
- **THEN** the app is represented by its alarm-clock icon, not the default
  Flutter icon

### Requirement: Human-readable display name

The app SHALL present the display name "Pi Alarm Clock" on both Android
(the launcher label) and iOS (the home-screen label), instead of a package
or project identifier.

#### Scenario: Reading the app's name on the device

- **WHEN** the user views the app's icon label on the home screen or app
  drawer
- **THEN** the label reads "Pi Alarm Clock"

### Requirement: Branded launch screen

While the app starts, the platform launch screen SHALL show the app's
alarm-clock icon on a background consistent with the app's theme, on both
Android and iOS, instead of a blank or default-framework screen.

#### Scenario: Launching the app

- **WHEN** the user taps the app icon and the platform shows its launch
  screen before the first frame renders
- **THEN** the launch screen shows the alarm-clock icon rather than a blank
  white screen or the default framework image
