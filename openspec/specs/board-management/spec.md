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
