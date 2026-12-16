# Tasks

## 1. View catalog read in the alarms feature

- [x] 1.1 Add a board view catalog read to `DeviceOptionsController`
      through the board feature's existing board timeline endpoint and
      `BoardTimelineResponse.availableViews`, with loading, error, and
      empty states mirroring the presets read, loaded alongside
      `loadBoardPresets()` when Chromecast settings are enabled.
      Verify with controller tests
      (`test/features/alarms/application/device_options_controller_test.dart`):
      the views load, a failure is reported without throwing and
      leaves the presets read unaffected, and an empty catalog is
      surfaced as empty rather than an error

## 2. Guided display offset and duration

- [x] 2.1 Replace the sheet's free-form display offset and duration
      fields with a reusable options-or-custom dropdown widget:
      offset offering 0, 1, 2, 5, 10, 15 minutes and duration offering
      5, 10, 15, 30, 45, 60, 90 minutes, each with a "Custom…" entry
      revealing the digits-only input, following the existing
      `customTimelineValue` sentinel pattern. A stored value outside
      the options appears as its own selected custom entry.
      Verify with widget tests
      (`test/features/alarms/presentation/widgets/chromecast_settings_sheet_test.dart`):
      choosing offered options and saving stores them and reloads
      with them selected, choosing "Custom…" and typing a value
      round-trips, and an out-of-list stored value is shown through
      the custom entry and saves back unchanged

## 3. Structured custom board timeline picker

- [x] 3.1 Replace the "Custom…" board timeline free-text field with a
      structured ordered picker over the loaded view catalog: raw
      segments of the stored expression render as the selected list
      with drag-to-reorder and remove, the catalog's views are offered
      for adding, and saving joins the segments back into the stored
      expression. Verify with widget tests
      (`chromecast_settings_sheet_test.dart`): composing an order from
      catalog views saves it as the board timeline and reloads with
      the same views selected in the same order, a stored
      non-preset order round-trips unchanged, per-view timing in a
      stored segment survives reordering and removal edits, and a
      segment naming an unknown view still appears in the selected
      list and round-trips
- [x] 3.2 Keep the preset dropdown and its failure behavior consistent
      with the picker: presets still load through the existing read, a
      preset save still stores the preset name, a failed preset load
      still allows composing a custom order from the view catalog, and
      a failed catalog load explains the failure while leaving presets
      selectable and the stored timeline unchanged on save. Verify
      with widget tests covering both failure modes and
      `test/features/alarms/presentation/alarms_form_screen_test.dart`
      for the full save round trip

## 4. Guided board intro

- [x] 4.1 Replace the board intro free-text field with a dropdown
      offering "None", the loaded preset names, and the loaded view
      names: an exact match selects that entry, an unmatched stored
      value appears as its own selected entry, and saving stores the
      selected entry's string (empty for "None") through the existing
      intro setter. Verify with widget tests
      (`chromecast_settings_sheet_test.dart`): choosing "None" saves
      an empty intro, choosing a preset or view saves its name and
      reloads selected, a stored multi-view expression appears as its
      own entry and round-trips unchanged, and a failed options load
      retains and saves back the stored intro with the failure shown

## 5. Integration verification

- [x] 5.1 Run the full suite and smoke build (`cd
      apps/pi_alarm_clock_mobile && flutter test && flutter analyze &&
      dart format --output=none --set-exit-if-changed . && flutter
      build apk --debug`) and confirm green
- [x] 5.2 Manual pass on a device: the alarm editor's Chromecast
      settings pick display offset and duration from the dropdowns with
      a working custom entry, the board timeline offers presets and a
      custom order composed by picking and ordering views, the board
      intro picks None or a preset or view, and an alarm saved with
      legacy free-form values keeps them visible and intact when
      reopened

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill), run
  the spec-review skill on the artifacts, then run the archive
  workflow (`openspec-archive-change`).
