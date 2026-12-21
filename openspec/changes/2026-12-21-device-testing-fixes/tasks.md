# Tasks

## 1. Safe-area layout on the Manage shell and settings screen

- [x] 1.1 Wrap `ManageScreen`'s column in a single `SafeArea` (segmented control plus all sub-views) and remove `ServicesScreen`'s now-redundant `SafeArea` so no sub-view double-pads; verify with `flutter test test/` (widget tests asserting the shell insets content and the services sub-view is not inset twice) and `flutter analyze`
- [x] 1.2 Wrap `SettingsScreen`'s content in `SafeArea` matching the `AlarmsScreen` pattern; verify with `flutter test test/` (widget test asserting the SafeArea wraps the content, plus a behavioral test with a fake view padding) and `flutter analyze`

## 2. Responsive video render controls

- [x] 2.1 Rework `video_render_section.dart`'s control row with a `LayoutBuilder`: below a named width breakpoint the panel, date, and render controls stack vertically, at or above it the existing row is kept; verify with `flutter test test/` (widget tests at narrow and wide widths) and `flutter analyze`

## 3. Preset usage counting and preset preview

- [x] 3.1 Extend `_presetUsage` in `board_screen.dart` to also count alarms whose `chromecast.boardIntro` names the preset; verify with `flutter test test/` covering timeline-only, intro-only, both, and neither
- [x] 3.2 Remove the preset row tap-to-apply wiring and the active-preset indicator from the board window's preset list (keep edit, delete, and the API method for the preview's test cast); verify with `flutter test test/` (updated board window and navigation tests) and `flutter analyze`
- [x] 3.3 Add the per-preset preview: a step-through view showing each segment's live-rendered view (reusing the timeline response's preview URLs) with its duration/refresh label (segment override or the view's default timing) and a step position indicator, navigable previous/next; verify with `flutter test test/` (widget tests for stepping, labels, and default-timing fallback) and `flutter analyze`
- [x] 3.4 Add the preview's explicit test-cast action reusing `setTimelinePresetOrder` so the idle board casts the preset to the paired Chromecast; verify with `flutter test test/` (hand-written fake asserting the order call fires only from the explicit action) and `flutter analyze`

## 4. Configurable haptics

- [x] 4.1 Add a device-local haptics preference store: device-level master switch plus per-alarm override and start-delay offset keyed by alarm ID; verify with `flutter test test/` covering defaults, persistence round-trip, and missing-alarm lookups
- [x] 4.2 Add the haptics section to the settings window (master switch) and route every existing haptic call site (stop tap, alarm toggles, saves) through the master setting; verify with `flutter test test/` (master off silences a stop-tap haptic, master on keeps it) and `flutter analyze`
- [x] 4.3 Add the per-alarm haptics section to the alarm editor (on/off override plus start-delay offset in minutes, mirroring the existing offset field patterns); verify with `flutter test test/` and `flutter analyze`
- [x] 4.4 Dispatch the firing haptic from the home controller's firing-transition observation, gated by the master and the alarm's override, delayed by the alarm's offset; verify with `flutter test test/` covering enabled, master-off, override-off, and delayed dispatch, and `flutter analyze`

## 5. Stop window mirrors the alarm's configured targets

- [x] 5.1 Resolve the firing alarm's target names in the home controller when an alarm starts firing — Sonos speaker/group names, Chromecast device name, Hue light names — mirroring the existing Kasa alias refresh pattern, with generic-label fallbacks when a listing fails; verify with `flutter test test/` covering resolution success and failure fallbacks
- [x] 5.2 Rebuild `_stopTargetsFor` to emit one row per configured target named as the alarm settings name it (Sonos target by name with the audio backstop folded into its call, one row per Kasa plug, Chromecast device by name, one Hue row naming the configured lights) and no row for unconfigured services; verify with `flutter test test/` covering group target, speaker target, Sonos disabled, each unconfigured service, and stop-all calling exactly the shown rows' calls
- [ ] 5.3 Update the firing panel and stop-target labels to render the resolved names; verify with `flutter test test/` (widget tests for the expanded rows) and `flutter analyze`

## 6. Advent set-entry image picker fix

- [ ] 6.1 Show the media library picker sheet on the root navigator (`useRootNavigator: true`) so it presents above the set-entry dialog instead of underneath it; verify with `flutter test test/` (widget test: from the set-entry dialog, Pick image presents the sheet above the dialog and a pick returns the chosen item to the dialog) and `flutter analyze`

## 7. Server: wake-up ramp integrity against festive lighting

- [ ] 7.1 Pass the firing alarm's Hue light IDs through to the board cast's festive lighting start and exclude them from the festive set, so festive snapshot-restore cannot overwrite the ramp's final state; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/app/` covering the exclusion and a regression test for the ramp-then-restore interleaving
- [ ] 7.2 Run `GOCACHE=/tmp/go-build-cache go build ./...`, `go vet ./...`, the full `go test ./...`, and `gofmt -l` on touched files from `server/`; all must pass

## 8. Server: board cast receiver stability

- [ ] 8.1 Diagnose why the receiver app exits before the ~10-minute preventive restart (the 2026-12-21 logs show it already on backdrop at each restart); record the cause in the change's design notes or a comment at the fix site
- [ ] 8.2 Implement the fix in `internal/app/chromecast.go` (not the vendored library) so the board holds the receiver for the whole display window and resumes within a bounded time if the app exits; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/app/` covering the resume behavior
- [ ] 8.3 Run `GOCACHE=/tmp/go-build-cache go build ./...`, `go vet ./...`, the full `go test ./...`, and `gofmt -l` on touched files from `server/`; all must pass

## 9. Integration and on-device verification

- [ ] 9.1 From `apps/pi_alarm_clock_mobile/`: `flutter analyze`, `flutter test`, `dart format --output=none --set-exit-if-changed .`, and `flutter build apk --debug`; all must pass
- [ ] 9.2 Install the debug APK on the Pixel and confirm: Manage shell and settings content clear the cutout, the render controls stack at phone width, the preset preview steps with labels and the test cast reaches the Chromecast, the haptics settings behave per the spec scenarios, the stop window shows exactly the firing alarm's configured targets by name, and Pick image works from the advent set-entry dialog
- [ ] 9.3 Redeploy the server via `server/deploy/deploy.sh` and confirm on the next firing: the Hue ramp reaches its target brightness, the board holds the receiver for the window, and the alarm's other services still start when one fails

## Manual steps (no code)

- Re-select the alarm's Sonos target group in the alarm editor — the stored group ID `uuid:RINCON_949F3EF125D601400` no longer exists on the network, which is why audio never started on 2026-12-21.
- Closed-app vibration (foreground service, exact alarms) is a separate follow-up change; generate its spec after this one is archived.

## Workflow follow-up

- Run the spec-review skill on this change's artifacts before implementation, per AGENTS.md.
- Archive the change after implementation is reviewed and committed, per AGENTS.md.
