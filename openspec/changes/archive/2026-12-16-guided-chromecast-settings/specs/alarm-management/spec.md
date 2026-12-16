# Spec Delta

## MODIFIED Requirements

### Requirement: Board preset selection in the alarm editor

The alarm editor's Chromecast settings SHALL let the user choose the
board timeline from the timeline presets the server exposes, instead
of typing a preset name as free text. The custom option SHALL compose
an explicit view order through a structured ordered picker over the
board views the server exposes, not through typed text. The selection
SHALL be stored as the alarm's board timeline, which the server
resolves to a preset when the name matches one.

#### Scenario: Choosing a preset

- **WHEN** the user selects a preset in the alarm's Chromecast settings
  and saves the alarm
- **THEN** the alarm's board timeline is the selected preset's name,
  and saving then reloading the alarm shows the same preset selected

#### Scenario: Choosing a custom order

- **WHEN** the user selects the custom option, chooses views from the
  server's view catalog, arranges their order in the picker, and saves
  the alarm
- **THEN** the alarm's board timeline is the composed view order, and
  reloading the alarm shows the same views selected in the same order

#### Scenario: Per-view timing survives editing

- **WHEN** a stored custom order carries per-view timing (for example
  `weather:30`) and the user edits the selection's views or order in
  the picker
- **THEN** each retained view's per-view timing is carried over to the
  saved order

#### Scenario: A stored custom order round-trips

- **WHEN** an alarm whose board timeline is a view order that matches
  no preset is opened and saved without edits
- **THEN** the stored board timeline is unchanged

#### Scenario: Presets unavailable at edit time

- **WHEN** the preset list cannot be loaded while editing an alarm
- **THEN** the editor explains the failure and still allows a custom
  order to be composed from the server's view catalog

#### Scenario: View catalog unavailable at edit time

- **WHEN** the view catalog cannot be loaded while editing an alarm
- **THEN** the editor explains the failure, presets that did load
  remain selectable, and the stored board timeline is saved back
  unchanged

## ADDED Requirements

### Requirement: Guided display timing in the alarm editor

The alarm editor's Chromecast settings SHALL set display offset and
display duration through dropdowns of pre-populated minute options —
offset offering 0, 1, 2, 5, 10, and 15 minutes, duration offering 5,
10, 15, 30, 45, 60, and 90 minutes — each with a custom entry that
reveals a numeric input for any other value. A stored value outside
the offered options SHALL be surfaced through the custom entry and
save back unchanged.

#### Scenario: Choosing an offered option

- **WHEN** the user picks offered minute options for display offset
  and display duration and saves the alarm
- **THEN** the alarm stores those values, and reloading the alarm
  shows the same options selected

#### Scenario: Entering a custom duration

- **WHEN** the user selects the custom entry for display duration,
  types a minute count, and saves the alarm
- **THEN** the alarm stores the typed value, and reloading the alarm
  shows the custom entry selected with the typed value

#### Scenario: A stored custom value is preserved

- **WHEN** an alarm with a display offset or duration outside the
  offered options is opened and saved without edits
- **THEN** the value is shown through the custom entry and the saved
  alarm keeps it unchanged

### Requirement: Guided board intro in the alarm editor

The alarm editor's Chromecast settings SHALL set the board intro
through a dropdown offering no intro, the timeline presets, and the
board views the server exposes, instead of a free-text field. The
selection SHALL be stored as the alarm's board intro, which the
server resolves to a preset or view when the name matches one. A
stored intro that matches no offered option SHALL remain represented
as its own selectable entry and save back unchanged.

#### Scenario: Choosing no intro

- **WHEN** the user selects the no-intro option and saves the alarm
- **THEN** the alarm's board intro is empty, and reloading the alarm
  shows the no-intro option selected

#### Scenario: Choosing a preset or view as intro

- **WHEN** the user selects a timeline preset or a board view as the
  intro and saves the alarm
- **THEN** the alarm's board intro is that preset or view name, and
  reloading the alarm shows the same entry selected

#### Scenario: A stored unmatched intro is preserved

- **WHEN** an alarm whose board intro matches no offered option (for
  example a multi-view expression) is opened and saved without edits
- **THEN** the stored intro appears as its own selected entry and the
  saved alarm keeps it unchanged

#### Scenario: Options unavailable at edit time

- **WHEN** the presets or views cannot be loaded while editing an
  alarm
- **THEN** the editor explains the failure, and the stored intro is
  retained and saved back unchanged
