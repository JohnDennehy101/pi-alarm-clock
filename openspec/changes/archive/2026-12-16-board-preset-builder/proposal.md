# Proposal

## Why

The management tab's board window is built around the server's active
timeline — it lists only the views in the current order, so views not
already in the order (all four calendar views) can neither be seen nor
added, and the window's Intro section duplicates what the alarm editor
already selects per alarm. Presets, which the alarm editor now relies
on for its guided board timeline, can only be created by snapshotting
the current order, cannot be composed deliberately, and can be deleted
even while an alarm references them. The reference itself is loose: an
alarm stores a free-form string that only happens to match a preset
name, so nothing structurally prevents deleting a preset an alarm
uses.

## What Changes

- Presets become database rows: a `board_presets` table keyed by name
  holds each preset's composition, built-in presets are seeded, and
  the timeline YAML's presets section is retired. **BREAKING** for any
  client that read or wrote presets through the timeline file instead
  of the endpoints — the endpoints' payloads are unchanged.
- An alarm's Chromecast settings store a preset selection as a
  reference to the stored preset (a database-enforced reference),
  with custom view orders stored as expressions alongside — exactly
  one of the two per alarm. **BREAKING** for the alarm API payload: it
  gains `boardTimelinePreset` and stops accepting preset names in the
  expression field.
- A preset referenced by any alarm can no longer be deleted — the
  database refuses the delete and the server explains it, naming the
  referencing alarms. Presets referenced by no alarm remain
  deletable. Built-in presets stay read-only (activatable, not
  editable or deletable).
- The board window becomes preset-centric: its top level shows the
  preset list, not the active timeline's views or an intro editor.
- A preset builder window composes presets from the full view catalog
  the server exposes (including calendar views), with
  drag-to-reorder and per-view duration and refresh set per preset
  segment. It opens empty when creating a new preset and prefilled
  when editing an existing one, replacing the "save current order"
  and "update from current order" flows and the "new preset name"
  field.
- Tapping a preset activates it: the display cycles through the
  activated preset when no alarm is running. The per-preset Apply
  button is removed, and the activated preset is identified in the
  list.
- The board window's Intro section is removed. The intro stays a
  per-alarm selection, and the alarm editor's guided board intro
  gains a duration so the intro plays for a chosen time instead of
  only the view's default duration.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `board-management`: the board window's requirements move from
  active-timeline editing to preset management — presets stored as
  database rows with seeded built-ins, a preset builder over the
  full view catalog with per-preset segment timing, tap-to-activate
  replacing Apply, removal of the Intro section and the new-preset
  name field, an identified active preset, and a delete guard for
  presets referenced by alarms enforced by the stored reference.
- `alarm-management`: the guided board intro requirement gains a
  per-alarm intro duration chosen alongside the intro selection, and
  the board preset selection requirement stores a preset selection as
  a reference instead of a name-matched string.

## Impact

- Server (`server`): a SQLite migration creating `board_presets`
  (importing existing YAML presets, seeding built-ins) and the
  alarm's preset-reference column with `ON DELETE RESTRICT`; preset
  CRUD moves from the timeline YAML to a repository; the alarm
  repository and API carry the split preset-reference and
  custom-expression fields; the preset delete path maps the enforced
  reference to a 409 naming the referencing alarms; the timeline
  settings response identifies the active preset.
- Mobile app (`apps/pi_alarm_clock_mobile`): `features/board` —
  `BoardScreen` reduced to the preset list, a new preset builder
  (route or sheet) with the structured view picker and per-segment
  timing controls, `BoardController` gains builder-oriented create
  and update calls carrying segment timing, and preset activation
  becomes the top-level action; `features/alarms` — the Chromecast
  settings sheet stores preset selections as the new reference
  field and gains an intro duration control whose value is stored
  through the alarm's Chromecast settings.
- API: `DELETE /api/v1/board/timeline/presets/{name}` gains the
  in-use rejection; `GET /api/v1/board/timeline` gains an
  active-preset field; preset create/update payloads are unchanged;
  the alarm API's Chromecast settings gain `boardIntroDuration` and
  `boardTimelinePreset`.
- The alarm editor's stored intro expressions keep working unchanged;
  stored board timelines that match a preset name are migrated to
  references.
