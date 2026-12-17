# Proposal

## Why

The manage tab's calendar window is hardwired to the advent calendar:
its top section is a day view for the December season, its entry and
assignment editors take bare image filenames typed by hand, and its
media subpage edits a single image directory path. The advent flow is
idle 11 months of the year, so for most of the year the window offers
nothing useful, and there is no way to manage any other kind of
calendar. Meanwhile the server has no media API at all — images are
referenced by filename against a directory string, so media and
calendars are implicitly tangled and nothing prevents a broken
reference.

## What Changes

- Calendars become generic, user-created entities: each calendar has
  a name, an inclusive date range, and target content (a pool of
  media items plus per-date pinned entries). **BREAKING** for the
  calendar API: the single implicit advent calendar and its
  `adventImages` directory config are replaced by calendar rows, and
  a migration imports the existing advent config, ledger, and
  entries as one calendar.
- The board's four calendar panels display the designated active
  calendar; the active calendar is chosen from the calendar window.
- The advent-specific tooling (day browsing, pinned entries, the
  shuffle assignment ledger) moves to a separate advent view pushed
  from the calendar window, scoped to a chosen calendar with
  shuffle-style assignment.
- A media library is introduced: the user can browse every image the
  server holds, upload images from their device, and delete unused
  ones. Media items are first-class entities referenced by ID, and
  an image can exist without being linked to any calendar — the
  library makes that explicit instead of implicit. **BREAKING**:
  calendar entries and assignments stop accepting bare filenames.
- The calendar window's main view becomes calendar management: a
  list of calendars with their date ranges and content summaries,
  create/edit/delete actions, and access to the media library and
  the advent view.

## Capabilities

### New Capabilities

- `media-library`: the server-managed image library — upload from
  the device, browse all held images, delete unused ones, and the
  ID-based references other features (calendars today, more later)
  use to point at media without owning it.

### Modified Capabilities

- `calendar-management`: the window becomes generic calendar
  management — create, edit, and delete calendars with date ranges
  and target content chosen from the media library; the active
  calendar selection that the board panels display; and the advent
  tooling split into its own view reached from the window.

## Impact

- Server: new SQLite migrations for calendars, calendar entries,
  assignments, and media items (following the board-preset
  precedent); new media endpoints (list, upload, delete) and calendar
  CRUD endpoints; the calendar config file's advent images directory
  and entries sections are retired in favour of imported rows;
  `CalendarService` resolves against the active calendar for the
  board panels and the day view.
- Mobile: the calendar feature is reworked — a calendar list screen
  with a calendar builder (name, date range, media pool), a media
  browser with device upload, and a pushed advent view holding the
  day/entry/assignment tooling; the day view's typed filename fields
  are replaced by media pickers. Adds an image-picker dependency to
  the app.
- Board: no spec-level change — the calendar views keep their
  composition, but render the active calendar's data; presets and
  alarms are unaffected.
