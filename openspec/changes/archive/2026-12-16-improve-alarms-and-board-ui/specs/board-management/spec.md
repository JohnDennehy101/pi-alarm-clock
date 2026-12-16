# Spec Delta

## ADDED Requirements

### Requirement: Timeline views group by source

The board screen's timeline list SHALL present the views grouped under
their source — for example a Bus group containing the map, schedule,
and progress views, a Weather group, and a Calendar group — instead of
a flat list of source-qualified view names. Each individual view
SHALL keep its drag-to-reorder and timing edit actions.

#### Scenario: Browsing the grouped timeline

- **WHEN** the user opens the board screen's timeline list
- **THEN** views appear under groups labeled by their source (for
  example "Bus" containing "Map", "Schedule", and "Progress"), not as
  flat dotted names like "bus.map"

#### Scenario: Reordering and editing still work per view

- **WHEN** the user drags a view or edits its timing
- **THEN** the acknowledged order and timing are dispatched and
  confirmed exactly as before the grouping

### Requirement: Preset usage is visible

The board screen's preset list SHALL show, for each preset, which
alarms reference it through their Chromecast board timeline.

#### Scenario: An alarm uses a preset

- **WHEN** a preset is referenced by one or more alarms' Chromecast
  settings
- **THEN** the preset's entry names those alarms

#### Scenario: No alarm uses a preset

- **WHEN** no alarm references a preset
- **THEN** the preset's entry indicates it is not in use by any alarm
