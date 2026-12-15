# Services Control Specification

## Purpose

The mobile app can manually control and monitor every connected service
— Sonos, Hue, Kasa, Chromecast, and audio playback — through the
existing device and audio endpoints.

## Requirements

### Requirement: Manual services control

The mobile app SHALL expose manual control over the connected services
through the existing endpoints: Sonos group play, stop, volume, and
radio; Hue light on/off and brightness; Kasa plug on/off; Chromecast
board display and stop; and audio play, stop, and volume with the radio
station list.

#### Scenario: Controlling a service

- **WHEN** the user changes a service's control on the services screen
  (for example, sets a Sonos group's volume or switches a plug on)
- **THEN** the corresponding endpoint is called and the control reflects
  the acknowledged state

#### Scenario: Service reports an error

- **WHEN** a control call fails or the service's status endpoint reports
  an error
- **THEN** the services screen shows the error against that service and
  other services remain usable

### Requirement: Services status and reconnect

The services screen SHALL show each service's availability and last
error from its status endpoint and SHALL offer its rediscover/connect
action.

#### Scenario: Reconnecting a service

- **WHEN** a service is unavailable and the user triggers its connect
  action
- **THEN** the service's connect endpoint is called and the status
  refreshes to the result

### Requirement: Collapsible service sections

The services screen SHALL present each service's controls in its own
collapsible section, with at most one section expanded at a time. A
section SHALL show the service's status while collapsed, and expanding
or collapsing SHALL NOT lose the section's state.

#### Scenario: Opening a crowded services screen

- **WHEN** the services screen opens
- **THEN** all five service sections are collapsed to their status
  lines, and every status line is visible without scrolling

#### Scenario: Expanding one service

- **WHEN** the user expands a service section while another is expanded
- **THEN** the other section collapses and the expanded one shows its
  controls in their latest acknowledged state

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
