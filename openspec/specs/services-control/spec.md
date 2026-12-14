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
