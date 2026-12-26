# Spec Delta

## ADDED Requirements

### Requirement: Preset builder previews each offered view

The preset builder SHALL show, for every view it offers, a preview
of what that view renders on the board, fetched from the server's
single-panel render of that view. A preview that cannot render SHALL
degrade to a neutral placeholder that keeps the view's name and add
action, and SHALL NOT block composing or saving.

#### Scenario: Previewing an offered view

- **WHEN** the user opens the preset builder and browses the offered
  views
- **THEN** each view shows a preview of its rendered panel alongside
  its add action

#### Scenario: A view whose panel cannot render

- **WHEN** a view's preview fails to load or render
- **THEN** the view keeps its name and add action with a neutral
  placeholder instead of an error, and composing it stays possible

#### Scenario: Calendar views preview live content

- **WHEN** the user previews a calendar view
- **THEN** the preview shows what the board's calendar source
  currently renders for that panel

#### Scenario: A composed preset shows its segments' previews

- **WHEN** the user has composed segments in the builder
- **THEN** the composed list shows each segment's preview next to
  its reorder and timing actions
