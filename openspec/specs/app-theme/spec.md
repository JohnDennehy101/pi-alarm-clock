# App Theme Specification

## Purpose

The app presents one visual theme across every surface, follows the
system's light or dark setting, and uses the platform's dynamic color
when it is available.

## Requirements

### Requirement: The theme follows the system and wallpaper

The app SHALL provide a light theme and a dark theme and SHALL follow
the operating system's light/dark setting when choosing between them.
When the platform provides dynamic color, the app SHALL derive its
color scheme from the user's wallpaper; otherwise it SHALL fall back
to the app's own seed-derived color scheme. The fallback scheme SHALL
exist in both light and dark.

#### Scenario: System switches to dark mode

- **WHEN** the device is in dark mode and the user opens the app
- **THEN** the app renders in its dark theme, and switching the system
  setting while the app is open switches the app without a restart

#### Scenario: A device with dynamic color

- **WHEN** the app runs on a device that provides dynamic color and the
  user changes their wallpaper palette
- **THEN** the app's colors follow the wallpaper's palette in the
  current light or dark mode

### Requirement: Every surface uses the app theme

Every screen in the app — including the startup gate, the pairing
screen, the PIN entry, and the certificate verification dialog — SHALL
render from the app's theme and its color and typography roles, with
no hardcoded colors of its own.

#### Scenario: Pairing on an unpaired device

- **WHEN** the app shows the startup gate or pairing screen
- **THEN** those screens use the app theme's colors and text styles
