# Spec Delta

## ADDED Requirements

### Requirement: Volume and brightness start from device state

The services screen's volume and brightness controls SHALL start from
the device's current value when the server can report it, and SHALL NOT
show a maximum default while the value is unknown. An unknown value
SHALL present the control at its minimum with no request dispatched.

#### Scenario: Opening the services screen with a live device

- **WHEN** the services screen opens and the server reports the current
  audio volume and Hue brightness
- **THEN** the sliders show those values

#### Scenario: The current value is unknown

- **WHEN** the services screen opens and no volume or brightness value
  is available
- **THEN** the sliders present their minimum, not their maximum, and
  dispatch nothing on their own

### Requirement: Hue light state is visible

The services screen SHALL show whether the Hue lights are currently on
or off, loaded from the light state the server reports, and the on/off
controls SHALL make that state visibly change on success.

#### Scenario: Lights are on

- **WHEN** the services screen opens with the Hue lights on
- **THEN** the Hue section shows the lights as on, and turning them off
  changes the shown state

### Requirement: Chromecast actions resolve a device

When the user triggers a Chromecast stop or board display without an
explicitly selected device, the server SHALL resolve the target from
its discovered devices instead of rejecting the request, and SHALL
reject it only when no device is discovered.

#### Scenario: Stop all with no selected device

- **WHEN** the user taps stop-all and the server has discovered
  Chromecast devices but none is selected
- **THEN** the discovered device is stopped and no deviceId error is
  shown

#### Scenario: Display board with no selected device

- **WHEN** the user triggers the board display and the server has
  discovered Chromecast devices but none is selected
- **THEN** the board display starts on the discovered device

### Requirement: Audio control outcomes are visible

The audio section SHALL show what the audio target is doing: on a
successful play it SHALL show the station now playing, and on a stop it
SHALL clear that indication. When the server rejects an audio action,
the section SHALL show the server's explanation.

#### Scenario: Playing a station

- **WHEN** the user picks a radio station and the server accepts the
  play request
- **THEN** the audio section shows that station as playing

#### Scenario: The audio target is unavailable

- **WHEN** an audio action fails because no speaker is connected
- **THEN** the audio section shows the server's explanation of the
  failure, not a generic server-error message
