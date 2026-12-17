# Tasks

## 1. Server: preview URLs in the settings response

- [x] 1.1 Extend the board timeline settings response with a
      `viewPreviews` map: one entry per `availableViews` view, its
      value the media base URL plus the existing single-panel render
      path with the view mapped to its panel parameter
      (`bus.schedule` → `schedule`, `bus.map` → `bus-map`,
      `bus.progress` → `progress`, `weather` and `calendar.*` passing
      through), built with the same base-URL ownership the video
      render URL uses. Verify with server tests
      (`server/internal/app/board_settings_test.go` and the settings
      API test): every offered view carries a preview URL resolving
      to its panel, the URLs follow the configured media base URL,
      and a server without a base URL omits or empties the map
      without failing the settings response

## 2. Mobile: builder previews

- [x] 2.1 Parse `viewPreviews` in the board timeline response model
      and expose each view's preview URL to the board controller and
      preset builder. Verify with model and API service tests
      (`test/features/board/infra/board_api_service_test.dart` and
      the board controller tests): the map parses alongside
      `availableViews`, an absent map parses empty, and the
      controller carries preview URLs for offered and composed views
- [x] 2.2 Show previews in the preset builder: each offered view tile
      in the grouped catalog renders its preview image with a
      neutral placeholder (icon plus name) on load failure, keeping
      the add action usable; each composed segment shows the same
      preview next to its reorder and timing actions; previews fetch
      lazily as tiles become visible. Add the local-network
      cleartext allowance the plain-HTTP media fetch needs
      (scoped network security config). Verify with widget tests
      (`test/features/board/presentation/preset_builder_screen_test.dart`
      extended): a view with a preview URL renders it, a view
      without one or a failing one shows the placeholder and stays
      composable, and a composed segment shows its preview without
      disturbing reorder or timing edits

## 3. Integration verification

- [x] 3.1 Run the full suites and smoke builds (`cd server &&
      go test ./... && go vet ./...` and `cd apps/pi_alarm_clock_mobile
      && flutter test && flutter analyze &&
      dart format --output=none --set-exit-if-changed . &&
      flutter build apk --debug`) and confirm green
- [x] 3.2 Manual pass on a device: opening the preset builder shows
      a live preview for every offered view (weather and bus views
      with their data configured, calendar views showing the board's
      current calendar content), a view with unconfigured data keeps
      its placeholder and composes, and a built preset casts
      unchanged

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill),
  run the spec-review skill on the artifacts, then run the archive
  workflow (`openspec-archive-change`).
