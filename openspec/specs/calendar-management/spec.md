# Calendar Management Specification

## Purpose

The mobile app manages calendar day entries, advent assignments, the
image configuration, and the seasonal video render through the calendar
endpoints.

## Requirements

### Requirement: Calendar day management

The mobile app SHALL show a chosen calendar's day view for a selected
date and SHALL create and delete entries for a date through the
calendar's entry endpoints. An entry's image SHALL be a media item
chosen from the media library, not a typed filename. The day view
SHALL report, for an in-range date with no entry and no assignment,
the image the board would draw from the pool, without recording it.

#### Scenario: Adding an entry

- **WHEN** the user adds an entry for a date, picking its image from
  the media library
- **THEN** it is saved through the entry endpoint and appears in that
  day's view with its thumbnail

#### Scenario: Deleting an entry

- **WHEN** the user deletes a date's entry
- **THEN** it is removed and the day view updates

#### Scenario: Previewing an unassigned day

- **WHEN** the user browses to an in-range date with no entry and no
  assignment and the pool can still draw
- **THEN** the day view shows the image the board would draw, marked
  as not yet recorded, and browsing away and back records nothing

### Requirement: Advent assignments

The mobile app SHALL list a calendar's date-to-image assignments and
SHALL set the assignment for a date. An assignment's image SHALL be a
media item chosen from the media library, not a typed filename.

#### Scenario: Assigning an advent entry

- **WHEN** the user sets a date's assignment, picking the image from
  the media library
- **THEN** the assignment is saved and the list reflects it

### Requirement: Calendar images and video

The pushed view's render section SHALL let the user choose the clip's
panel and date and SHALL trigger the clip's generation for the
addressed calendar on demand: the render starts without holding the
request, its progress is shown from the status endpoint while it
encodes, and the finished clip SHALL be previewable in the app and
castable to the paired Chromecast device. In-app preview and cast
SHALL be offered only once the status endpoint reports the clip
ready. The status for a chosen panel and date SHALL report the
cached clip the alarm's board cast rendered for that target when
one still exists, so a cast render stays viewable after its alarm
has ended. A workbench clip is a preview artifact: it SHALL NOT
record any day's assignment, and it SHALL NOT be rendered by an
alarm's board cast — the board plays it only when the user casts it
explicitly. The image directory configuration SHALL NOT be offered:
a calendar's content is its media pool and its entries, both
referencing library media.

#### Scenario: Rendering the video

- **WHEN** the user picks a panel and a date and triggers the render
- **THEN** the render is acknowledged immediately, the section shows
  the clip as generating until the status endpoint reports it ready,
  and no assignment is recorded for the rendered date

#### Scenario: Viewing the alarm's clip after the alarm

- **WHEN** the user opens the render section for a panel and date
  whose alarm-cast clip is still cached, after the alarm has ended
- **THEN** the section reports the clip ready without re-rendering,
  and offers its in-app preview and cast

#### Scenario: Previewing a previously rendered clip

- **WHEN** the user picks a panel and date whose clip is already
  rendered
- **THEN** the section offers the clip's in-app preview without
  re-rendering

#### Scenario: Casting the finished clip

- **WHEN** the user casts a clip the status endpoint reports ready
- **THEN** the paired Chromecast device plays the clip, and the cast
  is acknowledged with the clip's details

#### Scenario: Preview and cast wait for a ready clip

- **WHEN** the clip is generating or has failed
- **THEN** the section offers neither the in-app preview nor the
  cast, and both become available only on a ready status

#### Scenario: A render failure

- **WHEN** the render fails
- **THEN** the status endpoint reports the failure, the section shows
  it inline with a retry, and the clip does not appear as generating
  or ready

#### Scenario: A preview clip never becomes the board's render

- **WHEN** the user has generated a workbench clip and an alarm later
  casts the same panel and date
- **THEN** the alarm's cast renders its own clip, and the preview
  clip recorded nothing the cast reuses

#### Scenario: Reaching the media tools

- **WHEN** the user opens the media library or the video render
- **THEN** the media library is a view of the calendar window, the
  video render lives in the per-date view, and the typed image
  directory configuration is no longer offered anywhere

### Requirement: First load succeeds

The calendar window SHALL load its data on first entry without an
error state, including against a freshly started server whose
calendar storage is empty. The server's calendar list response SHALL
report every calendar the server holds, and the app SHALL treat a
missing content detail as empty rather than failing.

#### Scenario: Entering the calendar screen first

- **WHEN** the user opens the calendar window against a server that
  was just started
- **THEN** the calendar list renders on the first load with no error
  shown

#### Scenario: Configuration without entries

- **WHEN** a calendar carries no pool or entries
- **THEN** the app shows its content summary as empty instead of
  failing

### Requirement: Generic calendar management

The mobile app SHALL list the server's calendars and SHALL create,
edit, and delete them through the calendar endpoints. A calendar
SHALL carry a name, an inclusive date range, an advent/standard
type, and target content chosen from the media library, and the
server SHALL store calendars as rows and SHALL import the existing
advent calendar as one calendar typed advent. The type SHALL
round-trip through create, update, and the list, and an unknown
type SHALL be rejected naming the field.

#### Scenario: Creating a calendar

- **WHEN** the user opens the builder, names a calendar, sets its
  date range, chooses its type, picks its content pool from the
  media library, and saves
- **THEN** the calendar appears in the list with its range, type,
  and content summary

#### Scenario: Creating without a type

- **WHEN** the user saves the builder without choosing a type
- **THEN** the builder explains the missing type and nothing is
  sent

#### Scenario: Editing a calendar

- **WHEN** the user opens an existing calendar in the builder,
  changes its name, range, type, or content pool, and saves
- **THEN** the list reflects the acknowledged update

#### Scenario: The list shows the type

- **WHEN** the calendar list loads
- **THEN** each entry shows its calendar's type badge alongside
  the alarm association

#### Scenario: Deleting a calendar

- **WHEN** the user deletes a calendar that no alarm references
- **THEN** it is removed from the list after confirmation, and its
  media remains in the library

#### Scenario: Deleting a calendar an alarm uses

- **WHEN** the user deletes a calendar referenced by an alarm
- **THEN** the server refuses the delete, the refusal names the
  referencing alarms, and the calendar remains

#### Scenario: The existing advent calendar carries over

- **WHEN** the server starts after the change with an existing
  advent configuration
- **THEN** the calendar list contains the imported advent calendar
  with its date range, assignments, and entries intact

### Requirement: Advent tooling lives in its own view

The day view, the pinned entries, the shuffle assignment ledger,
the random assignment generator, and the video render workbench
SHALL be reached from the calendar window as a per-date view
opened for any calendar, and the calendar window's main view SHALL
show only the calendar list with its management actions. The day
browsing and entry pinning SHALL be offered for every calendar;
the assignment ledger, the random assignment generator, and the
video render workbench SHALL be offered only for advent calendars,
from the type the listing acknowledges.

#### Scenario: Reaching the advent view

- **WHEN** the user opens an advent calendar's per-date view from
  the calendar window
- **THEN** the day browsing, entry pinning, the assignment ledger,
  the random generator, and the video render are available there,
  and the main window shows only the calendar list

#### Scenario: A standard calendar's per-date view

- **WHEN** the user opens a standard calendar's per-date view
- **THEN** the day browsing and entry pinning are available there,
  and the assignment ledger, the random generator, and the video
  render are absent

#### Scenario: The main window outside the season

- **WHEN** the user opens the calendar window in a month with no
  active advent season
- **THEN** the window still offers calendar management and media
  browsing, with no advent-only content shown by default

### Requirement: Visual media previews

The calendar window SHALL show each media item's thumbnail wherever
an image is picked or listed — the builder's pool rows, the library
picker sheet, the advent day section, and the assignment ledger —
and tapping a thumbnail SHALL expand a full-size preview of the
image.

#### Scenario: Pool rows show thumbnails

- **WHEN** the user opens a calendar in the builder and the pool
  holds images
- **THEN** each pool row shows its image's thumbnail next to the
  reorder and remove actions

#### Scenario: The library picker sheet shows thumbnails

- **WHEN** the user opens the media library picker to add images to
  a pool or set a day's image
- **THEN** each offered image shows its thumbnail, and selection
  stays usable

#### Scenario: The day view shows the resolved image

- **WHEN** the selected date resolves to an image
- **THEN** the day section shows that image's thumbnail alongside
  its state — pinned, assigned, or the would-draw preview

#### Scenario: The assignment ledger shows thumbnails

- **WHEN** the assignment ledger lists recorded assignments
- **THEN** each assignment row shows its image's thumbnail next to
  the date

#### Scenario: Expanding a preview

- **WHEN** the user taps a thumbnail anywhere in the calendar window
- **THEN** the image expands to a full-size preview the user can
  dismiss

### Requirement: Alarm association is visible in the calendar list

The calendar list SHALL show, for each calendar, the alarms whose
board cast references it — none, the one alarm's name, or a count
when multiple — from the server's acknowledged listing.

#### Scenario: A calendar used by one alarm

- **WHEN** a calendar is referenced by one alarm's board cast
- **THEN** its list entry names that alarm

#### Scenario: A calendar used by several alarms

- **WHEN** a calendar is referenced by more than one alarm
- **THEN** its list entry indicates the number of referencing
  alarms

#### Scenario: A calendar used by no alarm

- **WHEN** a calendar is referenced by no alarm
- **THEN** its list entry indicates it is not used by any alarm

### Requirement: Random assignment proposals

The per-date view SHALL offer a random-assignment action that asks
the server for a proposed date-to-image mapping drawn from the
calendar's pool. The proposal SHALL be previewed in the ledger
without being saved, and SHALL be recorded only when the user
applies it. Applying SHALL record the proposal on the dates it
covers and SHALL leave recorded assignments on every other date
unchanged. Random generation SHALL happen only behind the explicit
action.

#### Scenario: Generating a proposal

- **WHEN** the user taps the random-assignment action for a
  calendar with a pool
- **THEN** the proposed mapping is previewed against the calendar's
  dates, the dates it would change are distinguished from the
  recorded assignments, and nothing is recorded

#### Scenario: Applying a proposal

- **WHEN** the user applies a previewed proposal
- **THEN** the proposal is recorded on the dates it covers and the
  ledger reflects it

#### Scenario: Applying keeps uncovered assignments

- **WHEN** the user applies a proposal that does not cover a date
  with a recorded assignment
- **THEN** that date's assignment is unchanged

#### Scenario: Discarding a proposal

- **WHEN** the user discards a previewed proposal
- **THEN** the recorded assignments are unchanged

#### Scenario: Random generation is never automatic

- **WHEN** the user opens the per-date view or browses days
- **THEN** no assignment is generated or recorded without the
  explicit random-assignment action

### Requirement: Render controls remain usable on narrow screens

The video render section's panel choice, date choice, and render
trigger SHALL remain fully visible and tappable on narrow screens: when
the section is too narrow for the controls to sit in one row, they SHALL
stack vertically instead of overflowing or shrinking off-screen.

#### Scenario: Render section on a narrow screen

- **WHEN** the user opens the video render section on a screen too
  narrow for the panel, date, and render controls to fit in one row
- **THEN** the controls stack vertically and each remains fully visible
  and tappable

#### Scenario: Render section on a wide screen

- **WHEN** the section is wide enough for the controls to fit in one row
- **THEN** the controls keep their single-row layout
