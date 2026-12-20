# Design

## Context

See proposal.md for motivation. The current shape being extended:

- Server: calendars are rows (`000011_media_and_calendars`) with a
  single-row `calendar_settings` active pointer;
  `CalendarService` resolves every board panel's day content against
  the active calendar (`activeCalendar()`, `DayContent`,
  `contentKeyFor`). Alarms store chromecast settings as columns on
  `alarms` (the `board_timeline_preset` precedent) and validate
  preset references through a preset store lookup. The video render
  is `POST /api/v1/calendar/video/render?panel=&date=` — panel
  limited to `calendar.reveal`/`calendar.countdown`, content always
  the active calendar, the encode held inside the request (the app
  sets a 10-minute timeout), a 202 answered when the clip is already
  encoding, and a matching status endpoint polled by the app.
- Mobile: the calendar builder's pool rows and library picker sheet
  list media by filename; the media library grid shows thumbnails
  but nothing expands; the advent day section and assignment ledger
  name media without showing it; every calendar tile offers the
  advent view; the calendar list drives activation; the render
  section is one button that renders today's reveal for the active
  calendar and prints the finished URL as text.

## Goals / Non-Goals

**Goals:**

- Every place a calendar-window surface names an image shows it
  instead, with a tap-to-expand full preview.
- The calendar type (advent/standard) distinguishes the per-date
  view's tools: day browsing and entry pinning for every calendar,
  the assignment ledger, random generator, and render workbench
  for advent calendars.
- The board renders the calendar the firing alarm names; the
  global active calendar is gone.
- The advent day tooling works visually and gains an explicit,
  preview-then-apply random assignment flow.
- The render section addresses any panel/date of any calendar on
  demand, shows encoding progress, and previews the clip in-app.

**Non-Goals:**

- Exposing encode internals (fps, scene durations, CRF) as user
  settings — the render's target (calendar, panel, date) is the
  user-facing flexibility; the recipe stays server-fixed.
- Calendar content on the idle board — with no alarm running, the
  calendar panels render their no-content state (a designated
  idle-board calendar is an open question, not shipped).
- Video beyond the two storyboard panels; casting anything other
  than a ready workbench clip from the workbench.
- Changing board preset composition, themes, or grid styling.

## Decisions

### 1. Storage: alarm reference, calendar type, no active pointer

One migration, continuing the sequence:

- `000012_calendar_type_and_alarm_reference`:
  - `alarms` gains `chromecast_calendar_id TEXT NULL REFERENCES
    calendars(id) ON DELETE RESTRICT` — a delete of a referenced
    calendar is refused by the database, mirroring the media
    reference precedent.
  - `calendar_settings` is dropped: the active pointer has no
    owner anymore. Down recreates it empty and drops the added
    column.
  - `calendars` gains `type TEXT NOT NULL DEFAULT 'standard'`
    restricted to `advent` and `standard`; the up migration types
    the imported Advent calendar `advent` and leaves every other
    calendar `standard`. The type gates the per-date view's
    advent tools (decision 5) and rides through the calendar API
    (decision 3).

The alarm reference is by calendar ID with a real FK, not by name
like `board_timeline_preset`: calendars already have stable IDs and
the media change set the ID-plus-RESTRICT precedent, which also
gives the delete guard for free.

### 2. Per-request calendar resolution

`CalendarService` stops reading a global pointer:

- `activeCalendar()` is replaced by a lookup by ID; `DayContent`,
  `contentKeyFor`, `adventActive`, and the grid/theme helpers take
  the addressed calendar (or none). An empty reference resolves to
  no content — the panels' existing off-season fallbacks.
- Resolution has two variants sharing one choice function (pinned
  entry first, then a recorded assignment, then the deterministic
  no-repeat draw): the recording variant the alarm cast uses
  (unchanged from today), and a transient variant that answers the
  same choice without writing. The day endpoint's would-draw answer
  and every workbench render use the transient variant, so
  previewing never mutates the ledger. A workbench clip is a
  disposable preview artifact: it records nothing, and an alarm's
  cast always renders its own clip — the preview and the cast are
  independent renders even for the same panel and date.
- `BoardRenderRequest` gains `CalendarID`; the alarm executor passes
  the firing alarm's stored reference into the cast and the board
  prewarm carries the same reference so the warm clip matches what
  the alarm will render. The manual order-based `CastBoard` path has
  no alarm context and renders no calendar content.
- The video cache key gains the calendar ID and the transient
  resolution's chosen media, and workbench clips are keyed and
  stored in their own preview namespace (the key carries the
  workbench render's own moment and a preview marker), so an
  alarm cast never reuses or plays a preview clip: the cast encodes
  its own.
- The single-panel render used by view previews accepts an optional
  calendar parameter; without one, calendar panels render their
  no-content state. The board settings `viewPreviews` map stays
  calendar-less; the preset builder appends its preview-calendar
  choice to the calendar view preview URLs (decision 5). The
  preview path also loads the bus panels' data through the cast
  path's loaders with the configured bus stop (the preview handler
  previously filled only the calendar view, leaving the bus panels
  rendering empty), and a small TTL cache stores each rendered
  preview PNG keyed by panel and calendar parameter — repeated
  builder fetches serve the stored image for a few minutes instead
  of re-rendering on the Pi and repeating the upstream weather and
  bus calls.

### 3. API surface

- Calendar CRUD: create and update accept and validate `type`
  (advent/standard, the field named on an unknown value); the
  list response drops the active flag and gains `type` and
  `alarms` — the referencing alarms' IDs and names. `POST
  .../activate` is
  removed; `DELETE /api/v1/calendars/{id}` answers 409 naming the
  referencing alarms when the FK refuses.
- Alarms: create/update accept `chromecast.calendarId` (empty is
  none); validation rejects an unknown ID through a calendar store
  lookup, naming the field — the same shape as the preset
  reference check.
- Random proposals: `POST /api/v1/calendars/{id}/assignments/random`
  returns a proposed date-to-media mapping for every date in the
  calendar's range, drawn without repeats from its pool (the
  DayContent draw semantics, generalized to a full sweep; dates
  beyond the pool's size are left uncovered). Nothing is
  persisted; applying is client-side: the app merges the proposal
  onto the recorded ledger — the proposal wins on covered dates,
  recorded assignments on uncovered dates survive — and saves the
  merged ledger through the existing full-ledger
  `PUT .../assignments`. The preview distinguishes the dates the
  proposal would change.
- Video render, calendar-scoped and asynchronous-start:
  `POST /api/v1/calendars/{id}/video/render?panel=&date=` starts the
  encode in the background and answers 202 with the status object
  instead of holding the request for the encode; the old
  `/api/v1/calendar/video/*` endpoints are retired (the mobile app
  is the only consumer). The encode runs on a context detached from
  the request (the prewarm change's `context.WithoutCancel`
  pattern — `r.Context()` dies when the response is written), and
  the handler registers the in-flight key before answering so the
  first status poll cannot see a dead `missing`. The status
  endpoint `GET /api/v1/calendars/{id}/video/status?panel=&date=`
  keeps its `missing`/`encoding`/`ready` shape — now derived from
  the in-memory in-flight set as well as the cache files — and
  gains a `failed` state reported from the encoder's failure
  count, plus `unavailable` once the encoder has disabled itself;
  without them a failed encode is indistinguishable from a render
  that never started. `date` defaults to today and `panel` to
  `calendar.reveal` as before. The render resolves its date's
  content transiently (decision 2), so previewing clips for
  unassigned dates records nothing — random generation stays
  behind the explicit proposal button.
- Cast for the workbench: `POST /api/v1/calendars/{id}/video/cast?panel=&date=`
  casts the finished clip to the paired Chromecast device — the
  same connect-and-load pattern the board cast uses, targeting the
  selected device. It answers 409 with a named reason while the
  addressed clip is not ready (encoding, failed, or missing) and
  404 for an unknown calendar, so the Pi's multi-minute encode can
  never be cast half-finished. Casting is the only way a workbench
  clip reaches a screen; the alarm path never plays preview clips.
- The status resolves its target in both namespaces, cast first: a
  cached clip the alarm's board cast rendered for the same
  calendar, panel, and date reports ready with its URL — the cast
  cache retains clips for 24 hours, so the 7am render is still
  there at 7:45, and the overslept user opens the workbench, sees
  the morning's clip ready, and previews or casts it with no
  encode. Only when no cast clip exists does the status describe
  the preview clip, and the render trigger exists for generating
  one. Regenerating a pruned clip still shows the same content:
  the alarm's cast recorded the day's draw, so the transient
  resolution answers the recorded assignment.

### 4. Mobile: previews everywhere

- A shared expandable-preview widget: tapping a thumbnail opens a
  full-screen (dialog or sheet) preview of the media item's
  original image with a dismiss affordance. Used by the media
  library grid, the builder pool rows, the library picker sheet,
  the advent day section, and the assignment ledger.
- The builder pool rows and the library picker sheet render each
  item's existing `previewUrl` thumbnail (the model already carries
  it); the day section and the ledger resolve their media IDs
  through the `MediaController` the advent view already loads.

### 5. Mobile: list, builder, and alarm editor

- The calendar list drops the activate action and active badge and
  shows the alarm association (none, the alarm's name, or "N
  alarms") next to the calendar's type badge; the per-date view
  entry point renders for every calendar; delete shows the
  server's 409 naming alarms. The builder carries a required
  advent/standard type selector, prefilled on edit and validated
  on save.
- The pushed per-date view splits its sections by the calendar's
  type, from the type the listing acknowledges: day browsing and
  entry pinning render for every calendar, while the assignment
  ledger, the random generator, and the video render render only
  for advent calendars.
- The alarm editor's Chromecast settings gain a calendar dropdown
  (None plus the server's calendars) next to the board preset
  picker, stored as `chromecast.calendarId`. The dropdown renders
  only while the selected board timeline — the chosen preset or
  the composed custom order — includes a calendar view, since
  without one there is nothing for the reference to render; a
  stored reference on a composition without calendar views is
  kept unchanged and saved back as is. A load failure keeps
  the stored selection and saves it back unchanged — the editor's
  existing unavailable-at-edit-time pattern.
- The board preset builder gains a preview-calendar choice (None
  plus the server's calendars, defaulting to None) applied only to
  the calendar view preview URLs, appended as the render's calendar
  parameter; non-calendar previews are unaffected. A failed
  calendar listing keeps the choice at None and previews degrade to
  the no-content state. Both the offered view tiles and the
  composed segment previews expand on tap to a dismissable
  full-screen view — the calendar window's expandable preview
  widget generalized from media items to any image URL — leaving
  the builder's actions untouched.

### 6. Mobile: render workbench

- The render section becomes a form: panel dropdown (reveal,
  countdown), date field (the shared date picker), and a render
  action. Triggering calls the render endpoint, gets the 202
  status immediately, and polls the status endpoint (the existing
  pause/resume poll lifecycle is kept) while the clip encodes.
- When ready, the clip offers two actions, both enabled only on a
  ready status: in-app playback in an embedded player
  (`video_player`) from the returned media URL instead of showing
  the URL text, and a cast action that sends the cast endpoint and
  shows the server's answer — a cast refusal explains the
  not-ready reason inline. While the clip is generating the section
  shows the polled progress only; neither action is offered. The
  local-network cleartext allowance added for preview images is
  extended to the clip domain if the media server is plain HTTP.
  The poll stops on `ready` or `failed`; a `failed` or
  `unavailable` status renders inline with retry instead of
  spinning on `missing`.
- The random-assignment flow: a generate action calls the proposal
  endpoint, the ledger shows the proposal as a preview overlay
  (each proposed date with its proposed thumbnail, the dates it
  would change distinguished), and apply merges the proposal onto
  the recorded ledger — covered dates take the proposal, uncovered
  recorded assignments survive — while discard leaves the ledger
  untouched.

## Risks / Trade-offs

- [Idle board loses calendar content] The always-on preset cycle
  renders calendar panels without day content until an alarm names
  a calendar → accepted per the replacement decision; a designated
  idle-board calendar is an explicit open question, not shipped.
- [Encode concurrency] The workbench lets a user fire renders on
  demand → the store already single-flights per key and serializes
  background encodes through the prewarm gate; a second trigger of
  an in-flight clip answers the encoding status rather than
  double-encoding.
- [Held request becomes polled] The 10-minute held POST becomes
  202-plus-polling → the app already owns a status poll lifecycle;
  the change removes the long-held request rather than adding new
  client state. The encode must detach from the request context or
  the response ends it mid-encode — the prewarm `WithoutCancel`
  pattern is reused, and the handler registers the in-flight key
  before answering so the first poll cannot see `missing`.
- [Failed encodes were invisible] The status endpoint only knew
  missing/encoding/ready, so a failed encode looked like a render
  that never started → the status gains `failed`/`unavailable`
  from the store's existing failure counter; the workbench shows
  it inline instead of polling forever.
- [Random proposal drift] A previewed proposal can go stale if
  another client edits the pool or ledger before apply → the apply
  is a full-ledger PUT of the merged state like the existing
  editor, so the last apply wins and the ledger answer is what
  the UI settles on; uncovered recorded assignments are carried
  into the merge by the applying client.
- [New player dependency] `video_player` adds platform setup →
  the smoke APK build and a manual device pass cover it; the clip
  URL already serves from the media server the app fetches images
  from.

## Migration Plan

Deploy server and app together. On first start, the migration adds
the alarm calendar column (all null — no existing alarm carries a
reference yet, matching the removed active pointer's semantics only
in that content appears when the user assigns calendars to alarms),
adds the calendars' type column (the imported Advent calendar typed
`advent`, every other calendar `standard`), and drops the settings
row. The board renders no calendar
content until
the user names calendars on alarms — the deliberate consequence of
the replacement decision. Rollback is two steps, in order: revert
the binary, then run the down migration. Between the two, the old
binary queries the dropped `calendar_settings` table, logs the
error per call, and degrades to no calendar content — degraded but
functional, not a clean revert. After the down migration recreates
the settings table empty, the old build reads no active calendar
and renders the same no-content state until a calendar is
activated again.

## Open Questions

- Whether the idle board should render a designated default
  calendar (today it renders none) — deferred; revisit if the
  no-content idle grid feels wrong in use.
- Exact `video_player` version and platform setup — resolved when
  the workbench task is implemented.
- Whether the random proposal should avoid reassigning dates that
  already carry entries (pinned media wins anyway, so an
  assignment under an entry is invisible) — the proposal simply
  proposes every date; entries keep precedence unchanged.
