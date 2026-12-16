# Board Management Specification

## Purpose

The mobile app manages the Chromecast board timeline — views, order,
intro, and presets — through the board timeline endpoints.

## Requirements

### Requirement: Board timeline management

The mobile app SHALL show the current board timeline and SHALL edit
view content, reorder views, and edit the intro through the board
timeline endpoints.

#### Scenario: Editing the timeline

- **WHEN** the user edits a view's content or the intro and saves
- **THEN** the change is sent to the board endpoints and the timeline
  shown reflects the acknowledged state

### Requirement: Timeline preset management

The mobile app SHALL list, create, update, and delete timeline presets
through the preset endpoints.

#### Scenario: Saving a preset

- **WHEN** the user saves the current timeline as a named preset
- **THEN** the preset is created and appears in the preset list

#### Scenario: Deleting a preset

- **WHEN** the user deletes a preset
- **THEN** it is removed from the list and the active timeline is
  unaffected

### Requirement: View timing is chosen, not typed

The board view's duration and refresh SHALL be chosen from a picker of
common values with a custom option, instead of typed as free text. An
invalid custom value SHALL be explained and rejected at the field.

#### Scenario: Changing a view's duration

- **WHEN** the user edits a view's timing
- **THEN** they pick the duration and refresh from common values (for
  example 30 seconds, 1, 2, and 5 minutes) or enter a custom one, and
  an invalid custom value shows a validation message without a request
  being sent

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
