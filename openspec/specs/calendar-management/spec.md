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
chosen from the media library, not a typed filename.

#### Scenario: Adding an entry

- **WHEN** the user adds an entry for a date, picking its image from
  the media library
- **THEN** it is saved through the entry endpoint and appears in that
  day's view

#### Scenario: Deleting an entry

- **WHEN** the user deletes a date's entry
- **THEN** it is removed and the day view updates

### Requirement: Advent assignments

The mobile app SHALL list a calendar's date-to-image assignments and
SHALL set the assignment for a date. An assignment's image SHALL be a
media item chosen from the media library, not a typed filename.

#### Scenario: Assigning an advent entry

- **WHEN** the user sets a date's assignment, picking the image from
  the media library
- **THEN** the assignment is saved and the list reflects it

### Requirement: Calendar images and video

The mobile app SHALL trigger the calendar video render and show its
progress from the status endpoint. The image directory configuration
SHALL NOT be offered: a calendar's content is its media pool and its
entries, both referencing library media.

#### Scenario: Rendering the video

- **WHEN** the user triggers the render from the advent view
- **THEN** the render starts and its status is shown until it
  completes or fails

#### Scenario: Reaching the media tools

- **WHEN** the user opens the media library or the video render
- **THEN** the media library is a view of the calendar window, the
  video render lives in the advent view, and the typed image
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
SHALL carry a name, an inclusive date range, and target content
chosen from the media library, and the server SHALL store calendars
as rows and SHALL import the existing advent calendar as one
calendar.

#### Scenario: Creating a calendar

- **WHEN** the user opens the builder, names a calendar, sets its
  date range, picks its content pool from the media library, and
  saves
- **THEN** the calendar appears in the list with its range and
  content summary

#### Scenario: Editing a calendar

- **WHEN** the user opens an existing calendar in the builder,
  changes its name, range, or content pool, and saves
- **THEN** the list reflects the acknowledged update

#### Scenario: Deleting a calendar

- **WHEN** the user deletes a calendar
- **THEN** it is removed from the list after confirmation, and its
  media remains in the library

#### Scenario: The existing advent calendar carries over

- **WHEN** the server starts after the change with an existing
  advent configuration
- **THEN** the calendar list contains the imported advent calendar
  with its date range, assignments, and entries intact

### Requirement: Active calendar selection

The board's calendar panels SHALL display the designated active
calendar. The calendar window SHALL identify the active calendar and
SHALL let the user set another calendar active; the acknowledged
activation is what the board panels subsequently render.

#### Scenario: Choosing the active calendar

- **WHEN** the user activates a listed calendar
- **THEN** the window identifies it as active and the board's
  calendar panels render that calendar's data

#### Scenario: The active calendar is identified on load

- **WHEN** the user opens the calendar window
- **THEN** the previously activated calendar is shown as active

### Requirement: Advent tooling lives in its own view

The day view, the pinned entries, the shuffle assignment ledger, and
the seasonal video render SHALL be reached from the calendar window as
a separate advent view opened for a chosen calendar, and the
calendar window's main view SHALL show only the calendar list with
its management actions. The advent view SHALL offer the shuffle
assignment flow only for a calendar whose range and content make it
usable.

#### Scenario: Reaching the advent view

- **WHEN** the user opens a calendar's advent view from the calendar
  window
- **THEN** the day browsing, entry pinning, assignments, and video
  render are available there, and the main window shows only the
  calendar list

#### Scenario: The main window outside the season

- **WHEN** the user opens the calendar window in a month with no
  active advent season
- **THEN** the window still offers calendar management and media
  browsing, with no advent-only content shown by default
