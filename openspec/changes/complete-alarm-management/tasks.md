# Tasks

## 1. Alarm model parity (`apps/pi_alarm_clock_mobile/lib/features/alarms/domain`)

- [x] 1.1 Add `KasaSettings` (enabled, plugIds) and `ChromecastSettings`
      (enabled, deviceId, displayOffset, duration, timeline, intro)
      domain models matching the server's JSON field names exactly
      (`kasa`, `chromecast` on the alarm). Verify with unit tests over
      fromJson/toJson round trips: an alarm payload captured from
      `GET /api/v1/alarms` decodes and re-encodes without losing or
      renaming any field
- [x] 1.2 Wire the new settings into the alarm model's fromJson/toJson
      so every settings group is always emitted on save. Verify with a
      unit test: a server alarm with Kasa/Chromecast settings round trips
      through the model byte-for-byte on the settings groups (the
      data-loss fix)

## 2. Editor integration (`lib/features/alarms`)

- [x] 2.1 Load Kasa plugs (`GET /api/v1/devices/kasa/plugs`) and
      Chromecast devices (`GET /api/v1/devices/chromecast`) in the
      device options controller alongside the existing Sonos/Hue
      loaders, each failing independently with an inline retry state.
      Verify with controller unit tests covering loaded, empty, and
      failed option loads
- [ ] 2.2 Add the Kasa settings sheet (enable toggle, discovered-plug
      multi-select) shaped like `hue_settings_sheet.dart`. Verify with
      widget tests: toggling and selection update the editor state, and
      a disabled toggle ignores the list
- [ ] 2.3 Add the Chromecast settings sheet (enable toggle, device
      select, display offset and duration fields, timeline and intro
      text) shaped like `sonos_settings_sheet.dart`. Verify with widget
      tests: selection and text edits update the editor state, and
      disabling ignores the fields
- [ ] 2.4 Map server validation errors to the relevant editor section
      (Kasa, Chromecast, or form-level fallback banner). Verify with
      widget tests: a 400 naming Kasa shows the error on the Kasa sheet,
      and an unmapped error shows the banner
- [ ] 2.5 Save/load path: creating and editing an alarm through the
      editor sends all four settings groups; editing an alarm created
      elsewhere preserves its untouched groups. Verify with editor
      controller unit tests against a fake API covering create, edit,
      and preservation cases

## 3. Integration verification

- [ ] 3.1 Fix the pre-existing analyzer and test breakage so the suite
      can gate this work: remove the unused import in
      `lib/features/home/infra/home_api_service.dart` and repair
      `test/widget_test.dart`, which references a `MyApp` class that does
      not exist (delete or replace the orphaned default test). Verify
      with `flutter analyze` reporting no issues before any new code
      lands
- [ ] 3.2 Run the full app test suite and analyzer
      (`cd apps/pi_alarm_clock_mobile && flutter test && flutter analyze`)
      and confirm it is green
- [ ] 3.3 End-to-end against the running server: create an alarm with
      Kasa plugs and a Chromecast device selected, edit it from the app,
      and confirm via `GET /api/v1/alarms` that every settings group
      survives the round trip; then edit that alarm's Hue brightness
      and confirm the Kasa/Chromecast settings are unchanged

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill), then
  run the archive workflow (`openspec-archive-change`).
