# Design

## Context

See proposal.md for motivation. The relevant mechanics:

- `bootstrap()` eagerly calls `HomeController.load()` and
  `AlarmController.load()` while building the provider tree, but the
  `ApiClient` has no server base URL until `StartupService.initialise()`
  runs inside the startup gate (`configureServer`). The eager alarm
  load therefore throws `StateError: serverBaseUrl not set`, which the
  controller stores as its error; the alarms view then renders its
  full-screen error state on first navigation. A retry succeeds
  because the base URL is configured by then.
- The alarm's Chromecast `boardTimeline` field is sent to the server
  as-is; `TimelineCatalog.orderEntries` already resolves a
  single-token value against the preset table before falling back to a
  view name or a comma-separated list. No server change is needed for
  preset-per-alarm.
- The board timeline response (`GET /api/v1/board/timeline`) already
  carries `presets` (with `builtIn` flags) and `availableViews`; view
  names are source-qualified (`bus.map`, `calendar.grid`) except
  `weather`.
- `AlarmController` is an app-wide provider, so the board screen can
  read the alarm list to compute preset usage without a new endpoint.

## Goals / Non-Goals

**Goals:**

- First entry to the alarms view shows alarms, a loading state, or a
  genuine failure — never the startup race's error.
- Deletion stays one deliberate action away, confirmation unchanged.
- Timeline views read as Bus/Weather/Calendar groups without changing
  the reorder or timing contracts.
- Preset selection in the alarm editor and preset usage on the board
  screen both work from the existing endpoints.

**Non-Goals:**

- No server contract changes; no new endpoints or migrations.
- No changes to how the server renders the board or resolves
  timelines.
- No change to the home screen's firing behavior or the alarm editor's
  other device sheets.

## Decisions

### Initial loads start after the server is configured

Remove the eager `..load()` calls from `bootstrap()`. Trigger the
initial `HomeController` and `AlarmController` loads from the startup
gate once `initialise()` returns the overview destination (the point
at which `configureServer` has run), so the requests can never fire
against an unconfigured client. The controllers keep their existing
`load()`; the trigger only decides when it first runs.

Alternatives considered:

- Retry-on-error heuristics in the controllers (treat the
  "not configured" `StateError` as retryable) — rejected: it masks
  real configuration bugs and leaves the flicker of a failed load.
- Lazy loads triggered by each screen's `initState` — rejected: the
  home screen depends on the alarm cache for the firing panel, so
  load order between the two controllers would become an implicit
  contract of the widget tree.

### Delete lives in a row-level overflow menu

`AlarmListItem` replaces the standalone delete `IconButton` with a
compact `PopupMenuButton` (`more_vert`, visually matched to the
toggle's footprint) offering a single "Delete alarm" item. The
existing `confirmDestructive` flow, dispatch through
`AlarmController.delete`, and failure snackbar in
`alarms_screen.dart` are unchanged; only the trigger moves.

Alternatives considered: swipe-to-dismiss (discussed with the user;
rejected in favor of the discoverable overflow action) and a restyled
always-visible icon (rejected — the user preferred deletion not be
shown by default).

### Group headers inside the single reorderable list

`TimelineViewsSection` keeps one `ReorderableListView` over the
acknowledged flat order and inserts a non-draggable group header row
wherever a view's source differs from the previous view's. The source
is the `.`-prefix (`bus` → "Bus", `calendar` → "Calendar"); a view
without a dot (weather) is its own group. Item titles show the short
name ("Map"), with the full view name still shown in the edit dialog
and subtitles. This keeps cross-group reordering (the "interleaved"
preset interleaves weather and bus views) working against the
unchanged per-view order contract.

Alternative considered: an `ExpansionTile` per source with nested
reorder — rejected because it makes interleaved orders unbuildable
and forces a nested-drag implementation for no contract change.

### Preset picker reuses the board feature's preset read

The editor's `DeviceOptionsController` (which already owns per-sheet
option loads for the alarm form) gains a preset read against the
existing list-presets endpoint, reusing the board feature's API
service and `BoardPreset` model rather than a second client. The
Chromecast sheet replaces the free-text "Board timeline" field with a
dropdown of presets plus a "Custom…" entry that reveals the previous
text field. Selection rules: if the alarm's saved `boardTimeline`
matches a known preset name exactly, that preset is selected;
otherwise "Custom…" shows the raw value. The editor controller maps
the choice back to the same string field — the payload is unchanged.

### Preset usage is computed from the shared alarm list

The board screen passes each preset a per-name list of alarm names,
derived from `AlarmController.alarms`: an alarm uses a preset when its
Chromecast settings are enabled and its `boardTimeline` is exactly the
preset's name. Custom lists and raw view names are not attributed to
any preset. `PresetsSection` renders "Used by X, Y" (or "Not used by
any alarm") under each preset's name. No new endpoint; the annotation
recomputes when either controller notifies.

## Risks / Trade-offs

- [ReorderableListView with non-draggable header rows can mis-handle
  index math] → the header rows are keyed and skipped by index
  adjustment in `onReorderItem` the same way the removed-item
  adjustment already works; widget tests cover dragging across a
  header boundary.
- [A preset renamed or deleted on the board leaves an alarm whose
  boardTimeline no longer matches] → the picker falls back to
  "Custom…" with the raw value, and the server already adapts
  unresolved orders to the default timeline; no data is lost.
- [Usage annotation is client-side and can drift if alarms are edited
  elsewhere] → acceptable for an informational annotation; it refreshes
  whenever the alarm controller notifies.
- [Moving the initial loads to the startup gate changes when the home
  screen's cached alarms first arrive] → the firing panel already
  handles a late-arriving cache via the periodic tick and
  `replaceAlarms`; controller tests pin the trigger order.
