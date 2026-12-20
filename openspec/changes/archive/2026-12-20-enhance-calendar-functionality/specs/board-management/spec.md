# Board Management Specification (delta)

## ADDED Requirements

### Requirement: Calendar panels without an alarm calendar

The board's calendar panels SHALL resolve day content from the
calendar the running alarm's board cast names. When no alarm is
running, or the running alarm names no calendar, the calendar panels
SHALL render their no-content state instead of any calendar's
content.

#### Scenario: The idle board between alarms

- **WHEN** the display cycles the active preset and no alarm is
  running
- **THEN** the timeline's calendar panels render their no-content
  state

#### Scenario: An alarm without a calendar

- **WHEN** an alarm that names no calendar casts its board timeline
- **THEN** the cast's calendar panels render their no-content state

## MODIFIED Requirements

### Requirement: Preset builder previews each offered view

The preset builder SHALL show, for every view it offers, a preview
of what that view renders on the board, fetched from the server's
single-panel render of that view. For calendar views the builder
SHALL offer a choice of calendar whose day content the previews
render, defaulting to no calendar. A preview that cannot render
SHALL degrade to a neutral placeholder that keeps the view's name
and add action, and SHALL NOT block composing or saving.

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

- **WHEN** the user previews a calendar view while the builder's
  preview choice names a calendar
- **THEN** the preview shows that calendar's day content for the
  panel

#### Scenario: Choosing no preview calendar

- **WHEN** the user previews a calendar view with no calendar chosen
  for previews
- **THEN** the preview shows the panel's render without day content,
  and non-calendar views are unaffected by the choice

#### Scenario: Bus views preview live data

- **WHEN** the user previews a bus view and a bus stop is configured
- **THEN** the preview shows the departures, map, or progress the
  board renders for that stop, and with no stop configured the
  preview shows the panel's no-data state instead of failing

#### Scenario: Expanding a builder preview

- **WHEN** the user taps an offered view's preview or a composed
  segment's preview
- **THEN** the preview expands to a full-screen view the user can
  dismiss, and the view's add, reorder, and timing actions are
  unchanged

#### Scenario: A composed preset shows its segments' previews

- **WHEN** the user has composed segments in the builder
- **THEN** the composed list shows each segment's preview next to
  its reorder and timing actions
