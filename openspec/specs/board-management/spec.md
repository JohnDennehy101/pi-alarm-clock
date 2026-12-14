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
