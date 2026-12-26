# Design

## Context

The Chromecast settings sheet
(`lib/features/alarms/presentation/widgets/chromecast_settings_sheet.dart`)
already loads presets through `DeviceOptionsController.loadBoardPresets()`
(the board feature's `GET /api/v1/board/timeline/presets` endpoint and
`BoardPreset` model) and implements the preset-plus-custom pattern for
the board timeline with a `__custom__` sentinel dropdown entry. Display
offset and duration are plain numeric fields; board intro is free text.

The server accepts the same single-line expression grammar for a
board timeline and a board intro (see `orderEntries` and
`introFromExpression` in `server/internal/app/timeline_catalog.go`):
empty (default), a single preset name, or a comma-separated list of
`view[:duration[:refresh]]` references. `GET /api/v1/board/timeline`
returns `availableViews` — every view name the server can render —
and the app already parses it into
`BoardTimelineResponse.availableViews`. The server adapts invalid
expressions at fire time rather than rejecting them, so the app's
guided options are advisory: the storage contract is unchanged and
custom/legacy values must survive a round trip.

## Goals / Non-Goals

**Goals:**

- Every formerly free-form Chromecast field is chosen from options
  the server actually supports, with a custom escape hatch only where
  free input is still meaningful (minute counts).
- Stored values are never silently rewritten by opening and saving an
  alarm: unmatched values stay visible, selectable, and intact.
- No server, API, or storage-format changes.

**Non-Goals:**

- Composing multi-entry board intros in the UI: the intro dropdown
  is single-select. A user who wants a multi-view intro creates a
  preset on the board screen and selects it; stored multi-view
  expressions are preserved as their own entry.
- Editing per-view duration/refresh from the alarm editor: the custom
  timeline picker composes order and membership only, carrying over
  whatever timing a stored expression already has.
- Changing the board screen's own timeline/intro editing.

## Decisions

### Minute options are app-side constants

Offset options `[0, 1, 2, 5, 10, 15]` and duration options
`[5, 10, 15, 30, 45, 60, 90]` live as constants next to the sheet.
They describe UX conveniences, not server capabilities (the server
accepts any non-negative minute count), so an endpoint would add a
round trip without adding truth. Changing them later is a one-line
edit.

### One reusable "options or custom" field for offset and duration

A small private widget (dropdown of stringified minute options plus
a `__custom__` entry, revealing a digits-only text field when
selected) serves both fields. A stored value outside the options
appears as an extra item labelled with its value and maps to the
custom entry, reusing the existing `customTimelineValue` sentinel
pattern so all three dropdowns in the sheet behave the same way.
Alternative considered: separate widgets per field — rejected as
duplicate logic for identical behavior.

### The view catalog comes from `GET /api/v1/board/timeline`

`DeviceOptionsController` gains a view-catalog read with the same
loading/error/empty shape as its presets read, using the board
feature's existing service and `BoardTimelineResponse.availableViews`.
This keeps the picker truthful as the server's catalog evolves, the
same rationale that drove presets to an endpoint. Alternatives
considered: hardcoding `panelForViewName`'s catalog in the app
(rejected: drifts when the server adds views) and reusing the presets
endpoint (rejected: it does not carry views). The presets and views
loads stay separate requests so each failure degrades independently,
matching the spec's scenarios.

### The custom timeline picker edits raw segments

The stored expression is split on commas into raw segments; the
picker's selected list holds those segments verbatim, and its "add"
list offers `availableViews` as plain names. Selecting, deselecting,
and reordering rewrite only the segment list, so per-view timing
(`weather:30`), aliases (`map`), and unknown views survive exactly as
stored — a segment that is not a known view still appears in the
selected list, so it can be reordered or removed but not re-added.
Saving joins the segments with commas into the existing
`setChromecastBoardTimeline` string; the editor controller and alarm
model are untouched for this field. Alternative considered: a typed
per-view model with parsed duration/refresh — rejected as a larger
data model for no user-visible gain.

### The intro dropdown matches exact strings, with a raw-value fallback

Dropdown entries are: a "None" entry mapping to the empty string, one
entry per preset name, and one entry per `availableViews` name. The
stored intro is selected when it exactly equals an entry; otherwise
an extra entry holding the raw value is appended and selected, so an
unmatched expression (for example `weather,bus.map`) stays visible
and round-trips. Saving writes the selected entry's string through
the existing `setChromecastBoardIntro`. The dropdown's option lists
reuse the same controller reads as the timeline picker.

### Editor controller needs no schema change

Offset and duration remain integers (`setChromecastDisplayOffsetMinutes`,
`setChromecastDisplayDurationMinutes`); timeline and intro remain
strings. All new behavior lives in the sheet's widgets and the option
loads, keeping the save path and "Alarm settings parity" untouched.

## Risks / Trade-offs

- [Aliased or dotted view names appear verbatim] → The picker edits
  raw segments and only offers `availableViews` for adding, so it
  never rewrites a stored name it did not add itself.
- [Two extra requests when enabling Chromecast settings] → Both are
  cached controller reads with error/empty states and retry, matching
  the existing presets load; failure of either leaves presets or the
  custom picker working per the spec's scenarios.
- [Dropdown rebuilds can reset text field state inside the sheet] →
  The existing custom-timeline field already survives this by keying
  on the sentinel; the minute field follows the same pattern and the
  widget tests cover switching between offered and custom entries.
- [Preset and view name collision in the intro dropdown] → Both lists
  key on the same string value; a collision would be indistinguishable
  in the dropdown but resolves to the same stored string either way, so
  no behavior difference is possible.

## Migration Plan

App-only change, no data migration: existing alarms render through the
fallback entries on first open. Rollback is reverting the app build;
stored values are untouched throughout.
