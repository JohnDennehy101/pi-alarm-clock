# Spec Delta

## MODIFIED Requirements

### Requirement: Board preset selection in the alarm editor

The alarm editor's Chromecast settings SHALL let the user choose the
board timeline from the timeline presets the server exposes, instead
of typing a preset name as free text. The custom option SHALL compose
an explicit view order through a structured ordered picker over the
board views the server exposes, not through typed text. A preset
selection SHALL be stored as a reference to the stored preset; a
custom order SHALL be stored as the alarm's view-order expression.

#### Scenario: Choosing a preset

- **WHEN** the user selects a preset in the alarm's Chromecast
  settings and saves the alarm
- **THEN** the alarm stores a reference to the selected preset, and
  saving then reloading the alarm shows the same preset selected

#### Scenario: Choosing a custom order

- **WHEN** the user selects the custom option, chooses views from
  the server's view catalog, arranges their order in the picker, and
  saves the alarm
- **THEN** the alarm's board timeline is the composed view order, and
  reloading the alarm shows the same views selected in the same order

#### Scenario: Per-view timing survives editing

- **WHEN** a stored custom order carries per-view timing (for
  example `weather:30`) and the user edits the selection's views or
  order in the picker
- **THEN** each retained view's per-view timing is carried over to
  the saved order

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

### Requirement: Guided board intro in the alarm editor

The alarm editor's Chromecast settings SHALL set the board intro
through a dropdown offering no intro, the timeline presets, and the
board views the server exposes, storing the selection as the
alarm's board intro. An intro other than none SHALL offer a
duration that overrides how long the intro plays, in place of the
resolved views' default durations. A stored intro that matches no
offered option SHALL remain its own selectable entry and save back
unchanged.

#### Scenario: Choosing no intro

- **WHEN** the user selects the no-intro option and saves the alarm
- **THEN** the alarm's board intro is empty, and reloading the alarm
  shows the no-intro option selected

#### Scenario: Choosing a preset or view as intro

- **WHEN** the user selects a timeline preset or a board view as the
  intro and saves the alarm
- **THEN** the alarm's board intro is that preset or view name, and
  reloading the alarm shows the same entry selected

#### Scenario: Choosing an intro duration

- **WHEN** the user selects an intro other than none, chooses an
  intro duration, and saves the alarm
- **THEN** the stored alarm carries the intro and the chosen
  duration, the intro plays for that duration when the alarm casts,
  and reloading the alarm shows the intro and the duration selected

#### Scenario: A stored intro without a duration round-trips

- **WHEN** an alarm with an intro set and no intro duration is
  opened and saved without edits
- **THEN** the stored intro and the absence of a duration are
  unchanged, and the intro plays for the resolved views' default
  durations

#### Scenario: A stored unmatched intro is preserved

- **WHEN** an alarm whose board intro matches no offered option (for
  example a multi-view expression) is opened and saved without edits
- **THEN** the stored intro appears as its own selected entry and
  the saved alarm keeps it unchanged

#### Scenario: Options unavailable at edit time

- **WHEN** the presets or views cannot be loaded while editing an
  alarm
- **THEN** the editor explains the failure, and the stored intro is
  retained and saved back unchanged
