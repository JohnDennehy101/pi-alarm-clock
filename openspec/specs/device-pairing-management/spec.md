# Device Pairing Management Specification

## Purpose

The mobile app lists its paired devices and can revoke access for one.

## Requirements

### Requirement: Paired device management

The mobile app SHALL list the devices paired with the server and SHALL
revoke a device's access on request, through the devices endpoints.

#### Scenario: Revoking a device

- **WHEN** the user revokes a paired device
- **THEN** it disappears from the list and its token no longer
  authenticates

#### Scenario: Revoking the device in use

- **WHEN** the user revokes the device the app itself is running on
- **THEN** the app returns to the pairing screen on the next
  unauthenticated response

### Requirement: Revocation reports its outcome

The app SHALL confirm the outcome of a device revocation: success SHALL
show a confirmation and refresh the device list, failure SHALL show an
error naming the failure, and revoking the device the app itself runs
on SHALL tell the user what happened before the app returns to pairing.

#### Scenario: Revoking another device

- **WHEN** the user revokes a paired device and the server acknowledges
- **THEN** the app confirms the revocation and the device is gone from
  the list

#### Scenario: The revocation fails

- **WHEN** the user revokes a paired device and the server rejects it
- **THEN** the app shows the failure and the device remains in the list

#### Scenario: Revoking the device in use

- **WHEN** the user revokes the device the app itself is running on
- **THEN** the app explains the sign-out and returns to pairing instead
  of silently landing there
