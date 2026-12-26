# Board Management Specification

## Purpose

The mobile app manages the Chromecast board timeline — views, order,
intro, and presets — through the board timeline endpoints.

## Requirements

### Requirement: Timeline preset management

The mobile app SHALL list, create, update, and delete timeline
presets through the preset endpoints. Presets SHALL be stored
server-side as database rows keyed by name, with built-in presets
seeded. Creating and updating SHALL compose the preset in a preset
builder opened from the preset list: creating opens it empty, and
updating opens it prefilled with the preset's stored composition.
Built-in presets SHALL remain activatable but not editable or
deletable.

#### Scenario: Saving a preset

- **WHEN** the user opens the builder to create a preset, composes
  views from the server's view catalog, names it, and saves
- **THEN** the preset is created and appears in the preset list

#### Scenario: Editing an existing preset in the builder

- **WHEN** the user opens an existing preset in the builder, changes
  its views, order, or timing, and saves
- **THEN** the preset list reflects the acknowledged update

#### Scenario: Deleting a preset

- **WHEN** the user deletes a preset not referenced by any alarm
- **THEN** it is removed from the list and the live board is
  unaffected

#### Scenario: Built-in presets stay read-only

- **WHEN** the user views a built-in preset in the board window
- **THEN** activating it is offered but editing and deleting it are
  not

### Requirement: View timing is chosen, not typed

A preset segment's duration and refresh SHALL be chosen from a
picker of common values with a custom option, instead of typed as
free text. An invalid custom value SHALL be explained and rejected
at the field. A segment without explicit timing SHALL use the
server's default timing for its view, and a stored segment's timing
SHALL survive edits to the composition.

#### Scenario: Changing a view's duration

- **WHEN** the user edits a segment's timing in the preset builder
- **THEN** they pick the duration and refresh from common values
  (for example 30 seconds, 1, 2, and 5 minutes) or enter a custom
  one, and an invalid custom value shows a validation message
  without a request being sent

#### Scenario: Timing survives composition edits

- **WHEN** the user reorders or removes segments in the builder and
  saves
- **THEN** each retained segment's stored timing is carried into the
  saved preset

#### Scenario: An untimed segment uses the view's default

- **WHEN** a composed segment carries no explicit timing and the
  preset is saved
- **THEN** the segment plays for the server's default duration and
  refresh for its view

### Requirement: Timeline views group by source

The preset builder SHALL present the views it offers grouped under
their source — for example a Bus group containing the map, schedule,
and progress views, a Weather group, and a Calendar group — instead
of a flat list of source-qualified view names. Each offered view
SHALL keep its add action, and each composed segment SHALL keep its
drag-to-reorder and timing edit actions.

#### Scenario: Browsing the grouped timeline

- **WHEN** the user opens the preset builder
- **THEN** the offered views appear under groups labeled by their
  source (for example "Bus" containing "Map", "Schedule", and
  "Progress"), not as flat dotted names like "bus.map"

#### Scenario: Reordering and editing still work per view

- **WHEN** the user drags a composed segment or edits its timing
- **THEN** the saved preset carries the dragged order and the edited
  timing

### Requirement: Preset usage is visible

The board screen's preset list SHALL show, for each preset, which
alarms reference it through their Chromecast board timeline preset or
their Chromecast board intro.

#### Scenario: An alarm uses a preset

- **WHEN** a preset is referenced by one or more alarms' Chromecast
  settings, as their board timeline preset or as their board intro
- **THEN** the preset's entry names those alarms

#### Scenario: An alarm uses a preset only as its intro

- **WHEN** a preset is referenced by an alarm's board intro and by no
  alarm's board timeline preset
- **THEN** the preset's entry names that alarm rather than indicating
  the preset is unused

#### Scenario: No alarm uses a preset

- **WHEN** no alarm references a preset through either Chromecast
  reference
- **THEN** the preset's entry indicates it is not in use by any alarm

### Requirement: Preset builder composes from the full view catalog

The preset builder SHALL offer every view the server's board
timeline exposes — including the calendar views — for composing a
preset. A composition SHALL accept between one view and the
server's maximum timeline size, and an empty or oversized
composition SHALL be explained at the builder without a request
being sent.

#### Scenario: Composing a preset with calendar views

- **WHEN** the user opens the builder to create a preset and adds
  calendar views (for example the grid or the countdown)
- **THEN** they are offered alongside the other views and the saved
  preset contains them

#### Scenario: An empty composition is rejected locally

- **WHEN** the user saves a preset with no views composed
- **THEN** the builder explains the problem and no request is sent

#### Scenario: A composed preset round-trips

- **WHEN** the user saves a preset composed in the builder and
  reopens it in the builder
- **THEN** the same views appear selected in the same order with the
  same timing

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

### Requirement: Presets referenced by alarms cannot be deleted

The server SHALL reject deleting a preset that any alarm references
through its stored preset reference, and the mobile app SHALL
explain the rejection. The app SHALL offer deletion only for
presets referenced by no alarm.

#### Scenario: Deleting an in-use preset is rejected

- **WHEN** a delete is requested for a preset an alarm references
- **THEN** the server rejects it, the preset remains, and the app
  explains that the preset is in use

#### Scenario: Deleting an unused preset succeeds

- **WHEN** a delete is requested for a preset no alarm references
- **THEN** the server acknowledges it and the preset is removed from
  the list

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

### Requirement: Preset list is manage-only

The board window's preset list SHALL offer viewing, editing, deleting,
and previewing presets, and SHALL NOT apply a preset to the live board
when a preset row is tapped or identify an active preset. Presets SHALL
be applied to a real display only through an alarm's Chromecast
settings in the alarm editor or through the preview's explicit test
cast.

#### Scenario: Tapping a preset row in the board window

- **WHEN** the user taps a preset row in the board window's preset list
- **THEN** the live board is unchanged and no preset is identified as
  active

#### Scenario: Applying a preset to an alarm

- **WHEN** the user picks a preset in an alarm editor's Chromecast
  settings and saves
- **THEN** that alarm's board cast uses the preset's composition

### Requirement: Preset preview steps through the composition

The board window SHALL offer a preview for each preset that steps
through the composition on the phone: every step shows its view's
live-rendered preview with its duration and refresh labels, and the
user can move between steps.

#### Scenario: Stepping through a preset's steps

- **WHEN** the user opens a preset's preview and moves to the next step
- **THEN** the preview shows that step's view render with its duration
  and refresh labels, and the step position within the composition

#### Scenario: A step with default timing

- **WHEN** a step carries no duration or refresh override
- **THEN** the preview labels it with the view's default timing from the
  catalog

### Requirement: Preset preview offers an explicit test cast

The preset preview SHALL offer an explicit test action that casts the
preset to the paired Chromecast so the user can watch it cycle on the
device between alarms.

#### Scenario: Testing a preset on the Chromecast

- **WHEN** the user triggers the preview's test cast
- **THEN** the paired Chromecast shows the preset cycling, as an
  explicit user action rather than a side effect of browsing the list
