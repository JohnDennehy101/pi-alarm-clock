# Design

## Context

The server already supports most of this change at the expression
level: view expressions carry per-segment timing
(`view:duration:refresh`, parsed by `parseViewExpression`), presets
round-trip such segments through create/update, and the intro
resolution accepts the same grammar. Presets, however, are not a
stored entity — they live in the board timeline YAML file — and an
alarm references one only by a free-form `board_timeline` string
that happens to match a preset's name. The mobile board window
renders only views in the active order (no add/remove), presets can
only be snapshotted from the active order, the active preset is not
tracked anywhere, and the alarm's intro has no duration control.

See proposal.md for motivation; the specs hold the requirements.

## Goals / Non-Goals

**Goals:**

- Presets as first-class stored rows, with alarms holding a real
  reference to them — deletion of a referenced preset refused by
  the database, not by a point-in-time check.
- Board window top level reduced to the preset list with
  tap-to-activate, builder-based create/update, and guarded delete.
- Preset builder exposing the full `availableViews` catalog
  (calendar views included) with per-segment timing.
- Per-alarm intro duration, stored and applied server-side.
- Active preset identified in the list from server state.

**Non-Goals:**

- No new view kinds, no server view catalog changes.
- No changes to the alarm editor's guided dropdowns and pickers
  beyond storing the preset selection as a reference and the intro
  duration.
- Intro references stay expressions: `board_intro` keeps its
  name-match resolution (preset or view name, or a multi-view
  expression). Only the board timeline is normalized.
- The global per-view timing endpoints (`updateTimelineView`,
  `setTimelineOrder`, `setTimelineIntro`) remain on the server for
  compatibility; only the app stops using them.
- No multi-user or concurrent-editing semantics beyond what the
  database reference enforces.
- In-app preset preview (rendering a preset's content on the phone
  without casting) is out of scope here. This change enables it —
  stored preset rows with timed compositions are addressable
  preview targets, and the server's existing board URL rendering
  (`BoardURLForTimeline` and the dashboard) is the natural source
  for a WebView-based preview — but no preview entry point ships in
  this change.

## Decisions

### Presets are database rows keyed by name

A `board_presets` table holds each preset: `name` (primary key),
`composition` (the timeline expression text, reusing the existing
grammar so per-segment timing round-trips unchanged), and `built_in`
(flag). The alarm's Chromecast settings gain
`board_timeline_preset` — a foreign key to `board_presets(name)`
with `ON DELETE RESTRICT` — next to the existing `board_timeline`
expression column, which keeps carrying custom orders. Exactly one
of the two is set for a configured alarm; the repository and API
enforce the mutual exclusion and reject unknown preset names by
naming the field.

Names are the key, not integer IDs: `normalizePresetName` already
forces a canonical form, update never renames a preset (it changes
the composition only), and the name is what every client and the
timeline file already use. IDs would churn every payload for no
integrity gain.

Alternatives considered: integer IDs (rejected — names are already
stable, unique, user-facing keys); keeping the single
name-matched `board_timeline` string and routing it server-side
(rejected — that is exactly the loose coupling this change removes);
a link table for the preset case only (rejected — the expression
case still needs the string column, so the reference would live in
two places that must stay in sync).

### Migration and seeding

Migration `000009_board_presets`: create the table, import the
timeline YAML's presets (a file preset wins over a same-named
built-in), seed built-ins for names not imported, add the alarm
reference column, and backfill — each stored `board_timeline` value
that exactly matches a preset name moves to the reference column
and the expression column is cleared for that row. A value that
matches a preset name would have resolved to that preset under
today's semantics, so the backfill preserves behavior. The down
migration reverses both shapes.

After the migration, the timeline file's presets section is
retired: the YAML keeps views, order, intro, and the active preset;
preset CRUD operates on the table through a repository and no
longer reads or writes the file's presets.

### The delete guard is enforced by the reference

`ON DELETE RESTRICT` makes the database refuse deleting a
referenced preset, closing the point-in-time race an application
check leaves open (an alarm saved between the check and the delete).
The API handler catches the refused delete, queries the alarms
referencing the preset to build the message, and answers 409
naming them. The app hides Delete for in-use presets (it already
computes usage from loaded alarms) and maps the 409 to an inline
explanation.

Alternatives considered: the API-layer check from the earlier draft
(rejected — user chose normalization, and the constraint is
stronger); `ON DELETE SET NULL` (rejected — silently degrades an
alarm's configured display; the 409 keeps the user in control).

### Active preset is tracked by the server, not inferred

`BoardTimelineSettings` gains an `activePreset` field (the name of
the last applied preset, or empty). `SetTimelinePresetOrder`
records the name and persists it in the timeline YAML; every other
order mutation (`setOrder`, file edits) clears it. The app renders
the active indicator from this field.

Alternative considered: the app compares the live order against
each preset's order to infer the active one. Rejected — two presets
can share a composition, and orders changed by other clients would
false-match or match nothing.

### Preset builder is a full route, not a sheet

The builder (catalog grouped by source, composed segment list with
drag-to-reorder and per-segment timing, name field) is too tall for
the modal-bottom-sheet pattern the alarm editor uses. It becomes a
screen pushed from the board window, with create and edit variants
(edit prefilled from the stored preset's composition expression).

Alternative considered: bottom sheet matching the alarm editor's
pattern. Rejected for content volume; the sheet pattern is kept for
compact pickers.

### Per-segment timing rides the existing expression grammar

The builder models a composition as ordered segments (`view`,
optional `duration`, optional `refresh`). Saving serializes each
segment with `viewEntry.String()` semantics (`view:duration:refresh`)
and posts the string list to the existing create/update preset
endpoints — which now persist it as the row's composition text;
loading parses the stored composition back into segments. Untimed
segments fall back to the server's default view timing at cast
time, which the existing resolution already does.

Alternative considered: a structured JSON composition column.
Rejected — the expression grammar is already parsed, validated, and
rendered by the catalog, and existing compositions round-trip
unchanged.

### Tapping a preset reuses the existing apply endpoint

Tap-to-activate maps to `SetTimelinePresetOrder` plus the new
`activePreset` recording; the app's per-preset Apply button,
`onSaveAs` name field, and `updatePreset`-from-current-order flow
are removed. The preset tile shows usage (existing `usageByPreset`,
now sourced from the stored references), the active indicator, and
edit/delete actions (delete hidden when any loaded alarm references
the preset).

### Intro duration is a new server field, not expression syntax

The alarm's Chromecast settings gain an optional
`boardIntroDuration` (whole seconds). When set, the cast timeline
resolution scales the resolved intro steps so `IntroTotal()` equals
the chosen duration (a single-view intro simply plays that long;
multi-view intros share it proportionally); when unset, the resolved
views' default durations apply as today.

Alternative considered: encoding the duration into the stored
`boardIntro` expression (`calendar.reveal:45s`). Rejected: a
preset-named intro cannot carry a duration without expanding the
preset into an expression, which would silently break the
stored-name-matches-preset behavior the alarm editor relies on.

The field lands as a nullable SQLite column
(`board_intro_duration`) with an up/down migration, is validated as
absent-or-positive (bounded by the existing timeline max duration),
round-trips as `null` when unset, and flows through the alarm API
payload, the app's alarm model, and the Chromecast settings sheet
(a duration dropdown of common values with a custom entry, shown
only when the intro is not "None", mirroring the display-timing
dropdown pattern).

### Board window keeps its scaffold, loses its sections

`BoardScreen` keeps the page header, pull-to-refresh, and the
loading/error/empty states, but renders only the preset list
section. The views section, intro section, and their dialogs are
removed along with the controller's `updateView`, `setIntro`, and
save-current-order calls; `applyPreset` becomes the
tap-to-activate path.

## Risks / Trade-offs

- [Duplicate preset compositions make the active preset ambiguous
  to a comparing client] → Solved by server-tracked `activePreset`;
  duplicates are indistinguishable only in content, never in name.
- [Migration backfill misclassifies a custom expression that equals
  a preset name] → Under today's resolution semantics that value
  already casts as that preset, so the backfill preserves behavior
  rather than changing it.
- [Timeline YAML gains an `activePreset` field older code does not
  know] → Unknown fields are ignored by the existing YAML loader;
  writing is done by the new code only.
- [Presets can no longer be hand-edited in the YAML file] → The
  endpoints cover all CRUD; hand-editing was never the supported
  path, and the migration imports existing file presets once.
- [Existing board window widget tests cover the removed views and
  intro sections] → They are replaced by builder and preset-list
  tests as part of the change, not maintained in parallel.
- [Alarms saved by an older app lose the intro duration or send a
  preset name in the expression field] → The intro column is
  nullable and omitted fields clear to unset; the API rejects a
  name-matched expression that is not a registered custom order,
  naming the field, so an old client fails loudly at save instead
  of silently casting a stale preset.

## Migration Plan

1. Server: migration `000009_board_presets` (preset rows, seeding,
   import, alarm reference column with backfill) and migration
   `000010_alarm_board_intro_duration` — deployed first; the
   reference column and new API fields are additive, and the old
   alarm API shape keeps working for un-migrated clients until the
   app updates.
2. Server: preset repository, split alarm API fields, FK-mapped
   409, `activePreset` in the timeline response.
3. Mobile: board window and builder, then the alarm sheet's preset
   reference and intro duration.
4. Rollback: revert the app first; the server additions are inert
   without it. Reverting the server runs the down migrations
   (restoring the expression column's backfilled values and
   dropping the preset table) and tolerates the extra YAML field.

## Open Questions

- Builder timing picker's exact common-value set for refresh
  (duration can reuse the board's existing 30s/1m/2m/5m set) —
  settle during implementation to match the alarm picker's values.
