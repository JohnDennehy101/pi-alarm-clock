# kasa-plug-control Specification

## Purpose

The system discovers TP-Link Kasa smart plugs on the local network, lets each
alarm select which plugs it controls, and switches the selected plugs on when
the alarm fires — giving non-networked wake-up devices (lamps, fans) a role in
the alarm flow without cloud services.

## Requirements

### Requirement: Plug discovery

The system SHALL discover Kasa smart plugs on the local network at startup
and on demand, and SHALL expose the discovered plugs through the device API
with a stable identifier, display name, model, and current on/off state.

#### Scenario: Plugs present on the LAN

- **WHEN** the server starts with Kasa smart plugs on the local network
- **THEN** the plug list endpoint returns each plug with its identifier, name, model, and on/off state

#### Scenario: No plugs found

- **WHEN** discovery runs and finds no Kasa smart plugs
- **THEN** the plug list endpoint returns an empty list and no error

#### Scenario: Rediscovery on demand

- **WHEN** a rediscovery is requested through the connect endpoint
- **THEN** the plug list reflects the current state of the LAN, including newly added plugs

### Requirement: Service status

The system SHALL expose a Kasa device status endpoint reporting availability
and the last discovery error, mirroring the other device integrations.

#### Scenario: Discovery succeeded

- **WHEN** at least one discovery attempt has succeeded
- **THEN** the status endpoint reports the service as available

#### Scenario: Discovery failed

- **WHEN** discovery cannot complete (for example, the network is unreachable)
- **THEN** the status endpoint reports the service as unavailable with the last error

### Requirement: Per-alarm plug selection

Each alarm SHALL include optional Kasa plug settings: an enabled flag and a
list of plug identifiers to switch when the alarm fires. An alarm with plug
control enabled and no plugs selected SHALL be rejected by validation. A
disabled plug setting SHALL cause the plug list to be ignored.

#### Scenario: Alarm with selected plugs

- **WHEN** an alarm is created with plug control enabled and one or more plug identifiers
- **THEN** the alarm is stored and returned with those plug settings

#### Scenario: Enabled without plugs

- **WHEN** an alarm is created with plug control enabled and an empty plug list
- **THEN** the request is rejected with a validation error

#### Scenario: Disabled plug control

- **WHEN** an alarm is created with plug control disabled and a non-empty plug list
- **THEN** the alarm is accepted and no plugs are switched when it fires

### Requirement: Alarm-triggered plug switching

When an alarm fires, the system SHALL switch on every plug selected on that
alarm. A failure switching one plug SHALL NOT prevent the remaining plugs from
being switched, and SHALL NOT block the alarm's other actions.

#### Scenario: Plugs switched on at alarm fire

- **WHEN** an alarm with plug control enabled and selected plugs fires
- **THEN** every selected plug is switched on

#### Scenario: One plug unreachable

- **WHEN** an alarm fires and one of its selected plugs cannot be reached
- **THEN** the remaining plugs are still switched on, the failure is logged, and the alarm's audio and display actions proceed

#### Scenario: Plug control disabled

- **WHEN** an alarm fires with plug control disabled
- **THEN** no Kasa plug is switched by the alarm

### Requirement: Manual plug control

The system SHALL expose endpoints to switch a specific plug on or off, so the
plug setup can be tested independently of an alarm.

#### Scenario: Manual switch on

- **WHEN** a switch-on request names a discovered plug
- **THEN** that plug is switched on and the outcome is reported

#### Scenario: Unknown plug

- **WHEN** a switch request names a plug the system has not discovered
- **THEN** the request fails with a not-found error
