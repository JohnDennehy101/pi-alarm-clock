# Calendar Management Specification (delta)

## ADDED Requirements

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

The advent view SHALL offer a random-assignment action that asks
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

- **WHEN** the user opens the advent view or browses days
- **THEN** no assignment is generated or recorded without the
  explicit random-assignment action

## MODIFIED Requirements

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

### Requirement: Calendar images and video

The advent view's render section SHALL let the user choose the clip's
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
  video render lives in the advent view, and the typed image
  directory configuration is no longer offered anywhere

### Requirement: Generic calendar management

The mobile app SHALL list the server's calendars and SHALL create,
edit, and delete them through the calendar endpoints. A calendar
SHALL carry a name, a type chosen at creation — advent or standard —
an inclusive date range, and target content chosen from the media
library, and the server SHALL store calendars as rows and SHALL
import the existing advent calendar as one calendar of advent type.

#### Scenario: Creating a calendar

- **WHEN** the user opens the builder, names a calendar, chooses its
  type, sets its date range, picks its content pool from the media
  library, and saves
- **THEN** the calendar appears in the list with its type, range, and
  content summary

#### Scenario: Editing a calendar

- **WHEN** the user opens an existing calendar in the builder,
  changes its name, type, range, or content pool, and saves
- **THEN** the list reflects the acknowledged update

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
  as advent type with its date range, assignments, and entries
  intact

### Requirement: Advent tooling lives in its own view

The day view and the pinned entries SHALL be reached from the
calendar window as a per-date view opened for any calendar,
regardless of type. The shuffle assignment ledger, the random
assignment generator, and the seasonal video render SHALL be
reached only as the advent view of a calendar of advent type, and
the calendar window's main view SHALL show only the calendar list
with its management actions. The advent view SHALL offer the shuffle
assignment flow only for a calendar whose range and content make it
usable.

#### Scenario: Reaching the advent view

- **WHEN** the user opens an advent-type calendar's advent view from
  the calendar window
- **THEN** the day browsing, entry pinning, assignments, the random
  generator, and the video render are available there, and the main
  window shows only the calendar list

#### Scenario: A standard calendar keeps its per-date view

- **WHEN** the user opens a standard-type calendar's per-date view
  from the calendar window
- **THEN** the day browsing and entry pinning are available, and the
  assignment ledger, the random generator, and the video render are
  not offered

#### Scenario: The main window outside the season

- **WHEN** the user opens the calendar window in a month with no
  active advent season
- **THEN** the window still offers calendar management and media
  browsing, with no advent-only content shown by default

## REMOVED Requirements

### Requirement: Active calendar selection

**Reason**: The single global active calendar is replaced by
per-alarm calendar selection: each alarm's board cast names the
calendar the board panels render during that alarm, so there is no
window-wide designation to choose or identify.

**Migration**: The activation action and the list's active indicator
are removed. Each alarm's stored settings gain an optional calendar
reference, chosen in the alarm editor; alarms without one render the
board's calendar panels with no calendar content. The per-alarm
selection is specified in the alarm-management capability.
