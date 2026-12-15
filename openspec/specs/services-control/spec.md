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
