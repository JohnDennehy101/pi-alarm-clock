# alarm-firing Specification

## Purpose

Defines what the server does when an alarm fires: the wake-up lighting
ramp reaching its target, the board cast holding the Chromecast
receiver for the whole display window, and one service's start failure
never blocking the alarm's other services.

## Requirements

### Requirement: Wake-up lighting reaches its target brightness

When an alarm's Hue settings ramp brightness from a start value to a
target over a duration, the lights SHALL end at the target brightness
once the ramp completes. Concurrent festive ceremony lighting SHALL NOT
leave those lights at a pre-ramp or mid-ramp state after the ramp has
completed: no later restore of an earlier snapshot SHALL overwrite the
ramp's final state.

#### Scenario: Ramp completes without festive lighting

- **WHEN** an alarm's wake-up lighting ramps to its target and no
  festive ceremony lighting runs on the same lights
- **THEN** the lights are at the target brightness when the ramp ends
  and stay there

#### Scenario: Festive lighting overlaps the ramp

- **WHEN** festive ceremony lighting runs on the same lights while the
  wake-up ramp is in progress and finishes after the ramp
- **THEN** the lights still end at the ramp's target brightness, not at
  the state festive lighting snapshotted before or during the ramp

### Requirement: Board cast holds the receiver for the display window

During an alarm's board display window, the Chromecast receiver SHALL
keep showing the board: the receiver app SHALL NOT drop to its backdrop
mid-window, and if the receiver app exits unexpectedly the board cast
SHALL resume without user action within a bounded time.

#### Scenario: Receiver app exits mid-window

- **WHEN** the receiver app exits while the display window is still open
- **THEN** the board cast relaunches the app and resumes the board
  without user action

#### Scenario: Display window ends

- **WHEN** the display window's deadline is reached
- **THEN** the board cast stops and the receiver is released

### Requirement: Service start failures are isolated

When an alarm fires, one service's start failure SHALL NOT prevent the
alarm's other enabled services from starting, and the failure SHALL be
logged with the alarm's identity and the failing service.

#### Scenario: Sonos target no longer resolves

- **WHEN** an alarm fires and its Sonos target group no longer exists on
  the network
- **THEN** the audio start fails with a logged error naming the alarm and
  the missing group, and the alarm's Hue, Kasa, and Chromecast actions
  still start
