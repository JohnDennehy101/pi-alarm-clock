# Spec Delta

## ADDED Requirements

### Requirement: Stop rows identify Kasa plugs by display name

Each per-service stop row for a Kasa plug SHALL identify the plug by its
display name (the alias the device APIs return, for example "Christmas
lights") — the same name shown when selecting plugs on the alarm form and
on the services screen — and SHALL NOT show the plug's raw device
identifier. When a plug's display name cannot be resolved, the row SHALL
show a generic Kasa plug label instead of the raw identifier.

#### Scenario: Stop row shows the plug's name

- **WHEN** an alarm is firing with Kasa plug control enabled and the user
  expands the firing-alarm panel's per-service stop rows
- **THEN** each Kasa row names its plug by its display name, matching the
  name shown on the alarm form's Kasa section

#### Scenario: A plug's name cannot be resolved

- **WHEN** a stop row's plug is no longer present in the discovered plug
  list (for example it was unplugged or renamed)
- **THEN** the row shows a generic Kasa plug label and never the raw device
  identifier, and the stop action still targets the correct plug
