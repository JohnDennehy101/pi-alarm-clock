# Tasks

## 1. Alarms load without a phantom error

- [x] 1.1 Move the eager `HomeController` and `AlarmController` loads
      out of `bootstrap.dart` and trigger them from the startup gate
      once `initialise()` returns the overview destination, so no
      request fires before `configureServer` has run. Verify with
      widget tests: a startup that configures the server and lands on
      the overview triggers both loads, and no load is dispatched
      while the server is unconfigured (extend
      `test/app/startup/startup_gate_test.dart` and the bootstrap/
      navigation tests)
- [x] 1.2 Cover the alarms view's first entry against the fixed
      wiring. Verify with widget tests in
      `test/features/alarms/presentation/alarms_screen_test.dart`:
      navigating to the alarms view with the server configured shows
      the loaded alarms without an error state appearing first, and a
      load that genuinely fails still shows the error state whose
      retry loads the alarms

## 2. Alarm deletion moves behind an overflow action

- [ ] 2.1 Replace the delete icon in `alarm_list_item.dart` with a
      compact `more_vert` overflow menu whose single "Delete alarm"
      item triggers the existing flow, with no standalone delete icon
      in the row. Verify with widget tests
      (`alarms_screen_test.dart`): the row shows no delete icon by
      default, the overflow menu offers delete, confirming sends the
      delete and removes the alarm, cancelling sends nothing, and a
      failing delete shows the error

## 3. Board timeline groups views by source

- [ ] 3.1 Group the timeline list in `timeline_views_section.dart`:
      insert non-draggable group header rows where a view's source
      (the `.`-prefix; undotted views are their own group) differs
      from the previous view's, and show each item's short name with
      its timing subtitle. Verify with widget tests: views render
      under Bus/Weather/Calendar headers (no dotted names in the
      titles), header rows cannot be dragged, and dragging an item
      across a header boundary still dispatches the correct flat
      order through `onReorder`
- [ ] 3.2 Keep the edit dialog consistent with the grouped list.
      Verify with widget tests: the edit dialog still opens per view
      and saving dispatches the acknowledged timing as before

## 4. Per-alarm presets visible at both ends

- [ ] 4.1 Add a preset list read to `DeviceOptionsController` through
      the board feature's existing list-presets endpoint and model,
      with loading, error, and empty states. Verify with controller
      tests (`test/features/alarms/application/
      device_options_controller_test.dart`): the presets load, a
      failure is reported without throwing, and an empty preset list
      is surfaced as empty rather than an error
- [ ] 4.2 Replace the Chromecast sheet's free-text board timeline
      field with a preset dropdown plus a "Custom…" entry that
      reveals the previous text field. Select the saved preset when
      the alarm's `boardTimeline` matches a preset name exactly, and
      show "Custom…" with the raw value otherwise. Verify with widget
      tests (`chromecast_settings_sheet_test.dart`,
      `alarms_form_screen_test.dart`): choosing a preset and saving
      sends the preset name as `boardTimeline` and reloads with the
      same preset selected, a custom order round-trips, and a failed
      preset load still allows entering a custom order
- [ ] 4.3 Annotate each preset on the board screen with the alarms
      that reference it: compute preset name to alarm names from
      `AlarmController.alarms` (Chromecast enabled and `boardTimeline`
      exactly the preset name) and render "Used by …" or a
      not-in-use note in `presets_section.dart`. Verify with widget
      tests (`board_screen_test.dart`): a preset referenced by alarms
      names them, an unreferenced preset shows the not-in-use note,
      and the annotation refreshes when the alarm list changes

## 5. Integration verification

- [ ] 5.1 Run the full suite and smoke build
      (`cd apps/pi_alarm_clock_mobile && flutter test && flutter
      analyze && flutter build apk --debug`) and confirm green
- [ ] 5.2 Manual pass on a device: first navigation to the alarms view
      shows alarms with no error state, delete is reachable only
      through the row's overflow menu and still confirms, the board
      timeline reads as grouped Bus/Weather/Calendar sections with
      reorder and timing edits intact, the alarm editor's Chromecast
      settings pick a preset (and a custom order), and the board
      presets list names the alarms using each preset

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill), run
  the spec-review skill on the artifacts, then run the archive
  workflow (`openspec-archive-change`).
