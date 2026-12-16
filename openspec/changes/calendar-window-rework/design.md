# Design

## Context

See proposal.md for motivation. The current shape being replaced:

- Server: one implicit advent calendar assembled from
  `data/calendar/calendar.yml` (`advent.active` range,
  `images.advent` directory, `entries` map) plus per-season ledger
  JSON files under `data/calendar/advent/<year>.json`.
  `CalendarService` reads the YAML and serves the four board calendar
  panels (`calendar.countdown/grid/reveal/content`) and the API day
  view. Media are bare filenames resolved against the configured
  directory; normalised 1280x720 copies are cached under
  `data/calendar/cache/media`.
- Mobile: the calendar window mixes a day browser, a typed-filename
  entry editor, a typed-filename assignment ledger, and a media
  subpage holding the image-directory path and the seasonal video
  render.
- Precedent to follow: the board-preset change moved user-managed
  entities from YAML into SQLite (`000009_board_presets`) with an
  `ON DELETE RESTRICT` reference and a 409 delete guard naming the
  referencing rows, and imports file state as rows on migration.

## Goals / Non-Goals

**Goals:**

- Calendars, entries, assignments, and media become rows, with the
  existing advent file state imported once.
- The window works year-round: calendar CRUD is the default surface;
  advent tooling is a separate pushed view.
- Media and calendars are decoupled: explicit ID references, library
  visibility of link state, RESTRICT-backed delete guards.

**Non-Goals:**

- Per-preset or per-alarm calendar selection on the board — the board
  panels keep their fixed composition and render the single active
  calendar.
- Editing calendar display styling (themes, grid, Hue) from the app —
  those stay in the YAML file; only content becomes rows.
- Video, audio, or any media type beyond still images in the library.
- Recurring/repeating date rules (e.g. "every July 4"); a calendar is
  a single inclusive date range.

## Decisions

### 1. SQLite storage, one import migration

Two migrations, continuing the existing sequence:

- `000011_media_and_calendars`:
  - `media_items(id TEXT PK, name TEXT, file_path TEXT, thumb_path TEXT, byte_size INT, created_at)` — files live under `data/media/`, thumbnails alongside under `data/media/thumbs/` (reusing the existing contain-fit normaliser at a small size, generated at import and upload).
  - `calendars(id TEXT PK, name TEXT UNIQUE, start_date TEXT, end_date TEXT)`.
  - `calendar_pool(calendar_id FK, media_id FK, position INT)` — a calendar's target content as an ordered media pool.
  - `calendar_entries(calendar_id FK, date TEXT, media_id FK NULLABLE, message TEXT, PK(calendar_id, date))`.
  - `calendar_assignments(calendar_id FK, date TEXT, media_id FK, PK(calendar_id, date))` — replaces the per-season ledger JSON.
  - `calendar_settings(id INTEGER PK CHECK(id=0), active_calendar_id FK)` — single-row settings table; both pool/entry/assignment media references and the active pointer use `ON DELETE RESTRICT`.
- Up: import the current state as rows — every image file under the
  resolved advent directory becomes a `media_items` row; a calendar
  named `Advent` is created with the configured (or default
  Dec 1–24) range, its pool set to the imported images, entries and
  the current season's ledger imported with references to the
  matching media rows; the active pointer set to it. Down: the
  calendar YAML and ledger files are left as they were (rows are
  additive), matching the loosest safe rollback.

Alternative considered: keep content in the YAML and add rows only
for media. Rejected — the app needs CRUD and RESTRICT guards, which
a hand-edited file cannot give, and the preset change already set
the project's direction.

### 2. Calendar content resolution

`CalendarService` keeps its interface to the board panels but
resolves against the active calendar:

- A date inside the active calendar's range resolves: pinned entry
  first, then an existing assignment, then a no-repeat shuffle draw
  from the pool (today's advent semantics, generalized), recording
  the draw as an assignment row.
- A date outside the range resolves to no content, so the board
  panels render their existing off-season fallbacks exactly as
  today's non-December behavior.
- Themes, grid style, and Hue config stay in `calendar.yml`
  untouched — they are display styling, not user-managed content.

The shuffle/ledger flow is what the advent view exposes; any
calendar with a pool can use it, which keeps the December ceremony
without special-casing the month.

### 3. API surface

New/changed endpoints (the old `/calendar/config*`, day, entry,
assignment endpoints are retired — the mobile app is the only
consumer):

- `GET /api/v1/media`, `POST /api/v1/media` (multipart image
  upload), `DELETE /api/v1/media/{id}` (409 naming referencing
  calendars when restricted).
- `GET /api/v1/calendars` (list with active flag and content
  summary), `POST /api/v1/calendars`, `PUT /api/v1/calendars/{id}`,
  `DELETE /api/v1/calendars/{id}` (409 while active), and
  `POST /api/v1/calendars/{id}/activate`.
- Calendar-scoped content: `GET /api/v1/calendars/{id}/day?date=`,
  `POST|DELETE /api/v1/calendars/{id}/entries/{date}` (entry carries
  a `mediaId`, not a filename), `GET|PUT
  /api/v1/calendars/{id}/assignments`.
- The video render endpoints stay as they are (panel-scoped against
  the active calendar).

Media binaries and thumbnails are served from the existing media
server (which already serves `/audio/` and `/display/` on its own
port) under `/media/`, reusing the app's existing media-URL handling
rather than base64-ing previews through the API.

### 4. Mobile window structure

Four screens under `/manage/calendar`:

- Calendar list (replaces the current day-first screen): calendar
  tiles with range and content summary, active indicator driven by
  the acknowledged list, tap to activate, edit/delete actions
  (delete refused while active), a create action, and entry points
  to the media library and to a calendar's advent view.
- Calendar builder (create and edit variants): name, date range,
  pool picked from the media library with inline upload.
- Media library: grid of thumbnails from the media server, link
  state per item, upload from the device (adds the
  `image_picker` dependency), delete with 409 explanation inline.
- Advent view (pushed): the existing day browser, entry editor, and
  assignment ledger — reworked so image fields pick from the media
  library — plus the seasonal video render (the old media subpage's
  render section moves here; the subpage is retired).

Controllers split along the same lines (`CalendarController` for
list/builder, a `MediaController`, an `AdventController` owning the
day/entry/assignment/video state including the render polling the
current controller already handles).

## Risks / Trade-offs

- [Import can mismatch filenames] A ledger or entry naming an image
  absent from the imported directory loses its reference → the
  import keeps the entry with no media link and the day view renders
  the message-only fallback, which is today's behavior for a missing
  file.
- [Upload size] Large photos over the LAN HTTPS API → reject an
  upload over a fixed size cap with a clear message, and normalise
  originals down to the board's 1280x720 canvas at upload (the
  normaliser already exists), keeping the stored copy bounded.
- [Breaking API] The old calendar endpoints disappear in one cut →
  acceptable because the mobile app ships with the server and is the
  only consumer; the server and app should be deployed together.
- [Two sources of calendar state] Rows (content) and YAML
  (styling) coexist → split is explicit: the YAML keeps only themes
  and grid; anything the app edits lives in rows.

## Migration Plan

Deploy server and app together. On first start after the migration,
the import runs once; the advent flow behaves exactly as before
through the imported calendar. Rollback: revert the binary before
the down migration runs — the YAML and ledger files were never
modified, so the previous build works against the untouched files.

## Open Questions

- Thumbnail size for the library grid (e.g. 320px) — picked during
  implementation.
- Whether the pool's order matters beyond shuffle seeding (e.g.
  sequential assignment as an alternative mode) — deferred; the
  shuffle mode is the only mode this change ships.
- Exact `image_picker` version and platform setup (iOS plist keys)
  — resolved when the upload task is implemented.
