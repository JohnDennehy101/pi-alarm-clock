# Tasks

## 1. Server: preset storage normalization

- [x] 1.1 Add migration `000009_board_presets`: a `board_presets`
      table keyed by name (composition stored as the timeline
      expression text, built-in flag), importing the existing
      timeline YAML presets (a file preset wins over a same-named
      built-in), seeding built-ins for names not imported, and an
      `alarms.board_timeline_preset` column referencing
      `board_presets(name)` with `ON DELETE RESTRICT`; backfill
      moves each stored `board_timeline` value that exactly matches
      a preset name to the new reference column and clears the
      expression column for that row, with a down migration
      reversing both shapes. Verify with migration and repository
      tests: presets exist as rows after up, a file preset wins
      over a same-named built-in, the backfill moves matching
      alarms and leaves unmatched expressions alone, and down
      restores the pre-migration shape
- [x] 1.2 Move preset CRUD from the timeline YAML to a
      `board_presets` repository: create, update, delete, and list
      operate on the table (update and delete rejected for
      built-ins), the timeline settings response assembles presets
      from the table, and the timeline file's presets section is
      neither read nor written. Verify with app tests
      (`server/internal/app/board_settings_test.go`): preset
      mutations round-trip through the table, built-ins are
      protected from update and delete, and the settings response
      lists the stored presets with their composition and timing
      segments
- [x] 1.3 Split the alarm's board timeline storage: the repository
      persists `boardTimelinePreset` (a stored preset name or null)
      separately from the custom-order expression, the alarm API
      accepts both with validation (rejecting both set, an unknown
      preset name naming the field, and otherwise keeping settings
      parity), GET returns both, and cast resolution uses the
      reference directly instead of name-matching the expression.
      Verify with repository tests
      (`server/internal/database/alarm_repository_test.go`) and API
      tests: a preset selection round-trips as a reference, a
      custom order round-trips as an expression, both set is
      rejected, an unknown preset name is rejected naming the
      field, and a migrated alarm referencing a preset casts that
      preset

## 2. Server: active preset tracking

- [x] 2.1 Add an `activePreset` field to the board timeline
      settings response, persisted in the timeline YAML: applying a
      preset records its name, and any other order mutation
      (explicit order set, file edit) clears it. Verify with server
      tests (`server/internal/app/board_settings_test.go`):
      applying a preset then reading the timeline returns the
      preset's name, setting an explicit order clears it, and a
      timeline file without the field loads with it empty

## 3. Server: preset delete guard

- [x] 3.1 Map the enforced reference to a 409 on preset delete: the
      `ON DELETE RESTRICT` reference makes the database refuse
      deleting a referenced preset, and the API handler answers 409
      naming the alarms whose references block the delete; deletes
      of unreferenced presets succeed unchanged. Verify with API
      tests (`server/internal/api/board_timeline_test.go`): a delete
      of a referenced preset is rejected 409 with the referencing
      alarm(s) named and the preset remains, the same delete
      succeeds after the alarm is removed or repointed, and a
      built-in or unknown preset keeps its existing behavior

## 4. Server: per-alarm intro duration

- [x] 4.1 Add a nullable `boardIntroDuration` (whole seconds) to the
      alarm's Chromecast settings: SQLite migration
      `000010_alarm_board_intro_duration` (up/down), repository
      round-trip, and API payload acceptance with validation
      (absent/null or a positive value within the timeline max
      duration). Verify with repository tests
      (`server/internal/database/alarm_repository_test.go`) and API
      validation tests: unset round-trips as null, set values
      round-trip, and out-of-range values are rejected with the
      field named
- [x] 4.2 Apply the intro duration when a cast timeline resolves:
      when set, the resolved intro steps' durations are scaled so
      the intro totals the chosen duration (a single-view intro
      plays exactly that long); when unset, the resolved views'
      default durations apply as today. Verify with app tests
      (an `introFromExpression`/`ResolveForCast`-level test in
      `server/internal/app`): a single-view intro with a duration
      totals it, a multi-view intro shares it proportionally,
      unset keeps the default total, and `Timeline.IntroTotal()`
      reflects the override

## 5. Mobile board models and controller

- [ ] 5.1 Add `activePreset` to `BoardTimelineResponse` and its JSON
      parsing, extend the alarm model and its API service with
      `boardTimelinePreset` (nullable, preserved through saves that
      do not touch it), and rework `BoardController` for the
      preset-centric window: `applyPreset` becomes the
      tap-to-activate path, new create/update calls take an ordered
      segment list (view name with optional duration and refresh
      seconds) serialized through the `view:duration:refresh`
      expression grammar, and the updateView, setIntro,
      save-current-order, and set-order paths the window no longer
      uses are removed. Verify with controller tests
      (`test/features/board/application/board_controller_test.dart`),
      API service tests
      (`test/features/board/infra/board_api_service_test.dart`), and
      alarm model tests: activation adopts the acknowledged
      timeline, create/update post serialized segments and adopt
      the acknowledged preset list, segment serialization handles
      untimed views and timed ones, parsing a stored preset's
      composition recovers each segment's timing, and the alarm
      model round-trips the preset reference

## 6. Mobile board window: preset list

- [ ] 6.1 Reduce the board window to the preset list: keep the
      header, pull-to-refresh, and loading/error/empty states;
      each preset tile shows its composition summary and alarm
      usage as today, an active indicator driven by
      `activePreset`, tapping the tile activates the preset, and
      edit/delete actions appear per tile (delete hidden when a
      loaded alarm references the preset, confirmation retained,
      built-ins activatable only). Remove the views section, the
      intro section, the "new preset name" field, and the per
      preset Apply button; add a create-preset action that opens
      the builder. Verify with widget tests
      (`test/features/board/presentation/board_screen_test.dart`):
      tapping a preset activates it and the active indicator
      follows the acknowledged response, an in-use preset offers
      no delete, an unused preset deletes after confirmation,
      built-ins offer no edit or delete, and a 409 delete rejection
      is explained inline

## 7. Mobile preset builder

- [ ] 7.1 Build the preset builder screen (full route, create and
      edit variants): the offered catalog renders every
      `availableViews` entry grouped by source (reusing the
      existing grouping helpers), composing adds segments, the
      composed list supports drag-to-reorder and per-segment
      removal, and edit mode prefills from the stored preset's
      parsed segments. Verify with widget tests (a new
      `test/features/board/presentation/preset_builder_screen_test.dart`):
      calendar views are offered and savable, a composed preset
      saves and reopens with the same views in the same order, and
      a stored preset's segments prefill the builder
- [ ] 7.2 Add per-segment timing to the builder: each segment's
      duration and refresh are chosen from common-value dropdowns
      with a custom entry revealing a validated numeric input,
      untimed segments save as bare view names, and stored timing
      survives reorder and removal edits. Verify with widget tests
      (`preset_builder_screen_test.dart`): choosing offered timings
      saves them and they reappear on reopen, a custom value
      round-trips, an invalid custom value is explained without a
      request, and reordering retains retained segments' timing
- [ ] 7.3 Guard the builder's save: an empty composition is
      explained locally without a request, a composition beyond the
      server's maximum timeline size is explained locally, and the
      name field in create mode follows the server's preset name
      rules with a local explanation. Verify with widget tests
      (`preset_builder_screen_test.dart`): saving empty shows the
      message and sends nothing, exceeding the maximum shows the
      message, and an invalid name shows the rule before any
      request

## 8. Mobile alarm editor: preset reference and intro duration

- [ ] 8.1 Store the alarm editor's board timeline selection through
      the split fields, keeping the guided dropdown and structured
      picker as they are: choosing a preset saves the preset
      reference, and choosing the custom option saves the composed
      expression. Verify with widget tests
      (`test/features/alarms/presentation/widgets/chromecast_settings_sheet_test.dart`)
      and the form round trip
      (`test/features/alarms/presentation/alarms_form_screen_test.dart`):
      choosing a preset saves the reference and reloads selected,
      choosing the custom option saves the composed expression and
      reloads with the same views in the same order, and a stored
      custom order round-trips unchanged
- [ ] 8.2 Add the intro duration to the alarm's Chromecast
      settings: the editor controller carries
      `boardIntroDuration` (nullable seconds, preserved through
      saves that do not touch it), and the sheet's intro dropdown
      gains a duration dropdown of common values with a custom
      entry — shown only when the intro is not "None", following
      the display-timing dropdown pattern, with a stored
      out-of-list value surfaced through the custom entry. Verify
      with widget tests
      (`test/features/alarms/presentation/widgets/chromecast_settings_sheet_test.dart`)
      and the form round trip
      (`test/features/alarms/presentation/alarms_form_screen_test.dart`):
      choosing an intro and duration saves both and reloads
      selected, an alarm with no duration keeps it unset through an
      unedited save, and a stored custom duration round-trips
      unchanged

## 9. Integration verification

- [ ] 9.1 Run the full suites and smoke builds (`cd server &&
      go test ./... && go vet ./...` and `cd apps/pi_alarm_clock_mobile
      && flutter test && flutter analyze &&
      dart format --output=none --set-exit-if-changed . &&
      flutter build apk --debug`) and confirm green, including the
      reworked board window and builder tests replacing the removed
      views/intro section tests
- [ ] 9.2 Manual pass on a device: the board window lists presets
      with the active one identified, tapping activates, the builder
      composes a preset with calendar views and per-segment timing,
      editing a preset round-trips, deleting an in-use preset is
      unavailable and rejected server-side, an alarm choosing a
      preset stores the reference and casts that preset, and an
      alarm with an intro duration plays the intro for that duration
      when cast

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill),
  run the spec-review skill on the artifacts, then run the archive
  workflow (`openspec-archive-change`).
