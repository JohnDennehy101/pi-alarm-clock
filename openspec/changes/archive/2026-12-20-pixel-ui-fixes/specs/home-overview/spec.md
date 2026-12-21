# Spec Delta

## ADDED Requirements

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
