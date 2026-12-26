# Tasks

Run Go commands from `server/` with `GOCACHE=/tmp/go-build-cache`. The **full Go gate** means `GOCACHE=/tmp/go-build-cache go build ./... && GOCACHE=/tmp/go-build-cache go vet ./... && GOCACHE=/tmp/go-build-cache go test ./...`. For every task, also run `gofmt -l` on touched Go files and require no output. Every task that touches Go files applies the comment policy in design Decision 6; task 6.3 is the final backstop. Targeted verification below is additional to the full Go gate.

## 1. Baseline and Contract Guardrails

- [x] 1.1 Capture the pre-change package dependency, file-size, and coverage baseline in the completion note for this task in `openspec/changes/improve-server-code-quality/tasks.md`, and run the full Go gate before editing; verify the commands exit successfully and the note records any pre-existing failures.

  **Completion note (1.1):** Full Go gate run before any edits: `go build ./...` PASS, `go vet ./...` PASS, `go test ./...` PASS — no pre-existing failures. Baseline captured:
  - **Package dependencies:** `internal/api` imports `app`, `database`, `display`, `chromecast` (concrete infrastructure — target of later refactor); `internal/app` imports all device packages plus `net/http` (catch-all); `cmd/api` imports `api`, `app`, `database`, `display`, `scheduler`; `cmd/dashboard/preview` imports `app`, `database`, `display`.
  - **File sizes (prod/test lines):** `app` 9807/7638, `api` 2341/3501, `database` 2878/2183, `display` 2883/664, `bus` 2874/573, `sonos` 737/0, `weather` 283/0, `chromecast` 258/0, `basemap` 157/0, `audio` 99/0, `scheduler` 299/212, `hue` 282/112, `kasa` 237/218, `auth` 412/417, `alarm` 186/48, `config` 161/221.
  - **Coverage:** `alarm` 87.5%, `auth` 79.5%, `kasa` 79.3%, `database` 70.5%, `bus` 66.6%, `app` 63.8%, `display` 62.3%, `config` 51.7%, `api` 49.3%, `scheduler` 31.2%, `hue` 7.5%; `audio`, `basemap`, `chromecast`, `sonos`, `weather`, `cmd/*` at 0% (no tests).

- [x] 1.2 Add HTTP characterization tests for authentication/middleware, media and board serving, and route error bodies that are not already covered; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/api` and the full Go gate.

  **Completion note (1.2):** Added three new test files in `internal/api`:
  - `middleware_test.go` — auth middleware: missing bearer token → 401 "missing bearer token"; invalid token → 401 "invalid bearer token"; valid token passes device ID through context; revoked token → 401.
  - `auth_test.go` — pairing handler: non-local IP → 403; invalid JSON → 400; invalid deviceName (empty/over-long) → 400; wrong PIN → 401 "invalid PIN"; lockout after max failures → 429 with Retry-After; success → 201 with deviceId+token; success clears failure count. Device routes: list returns paired devices without tokenHash; list empty; revoke success → 200 and token invalidated; revoke unknown → 404 "unknown device".
  - `board_serving_test.go` — display.Handler: live panel renders PNG with no-store; default panel is weather; unknown panel → 400; non-GET → 405 with Allow header; HEAD omits body but sets Content-Length; stored board file served with no-store; unknown stored board → 404; nil renderer+root → 404.
  - Media serving was already covered by `media_test.go` (TestMediaServingAPI, TestMediaServingImportedOriginalAPI). Verified: `go test ./internal/api` PASS, full Go gate PASS, gofmt clean.

- [x] 1.3 Fill characterization gaps for transient versus recording calendar draws, detached video rendering and its 202/409 states, and disabled integrations; verify the targeted `internal/api` and `internal/app` tests plus the full Go gate without changing production behavior.

  **Completion note (1.3):** No production code changed — tests only.
  - **Transient vs recording calendar draws:** Already covered at app level (`TestCalendarTransientDrawRecordsNothing`, `TestCalendarDrawnAssignmentRecordedOnce`, `TestCalendarWouldDrawGating`, `TestCalendarDrawsNeverRepeat`) and API level (`TestCalendarDayWouldDrawAPI`). No gap found.
  - **Detached video 202/409:** 202 covered by `TestCalendarVideoRenderStartsAsynchronously`; 409-while-encoding covered by `TestCalendarVideoCastWhileEncodingAnswersConflict`. Added `calendar_video_cast_test.go`: `TestCalendarVideoCastMissingClipAnswersConflict` (409 for missing clip, no cast dispatched) and `TestCalendarVideoCastUnavailableChromecastAnswersServiceUnavailable` (503 when Chromecast unreachable, distinct from 409).
  - **Disabled integrations:** Added `app/alarm_executor_disabled_test.go` covering all four services: disabled → no-op without service configured (Hue, Chromecast, Kasa, Sonos); enabled-but-unconfigured → error naming the missing service. Sonos/Kasa disabled were partially covered by existing tests; Hue and Chromecast disabled had no coverage.
  - Verified: `go test ./internal/api ./internal/app` PASS, full Go gate PASS, gofmt clean.

- [x] 1.4 Map every affected requirement in `openspec/specs/`—especially alarm firing, alarm/board/calendar management, media, services, and device pairing—to an existing or new automated test, or to an explicitly documented manual hardware check in this task's completion note; verify no affected requirement is unmapped and the full Go gate passes.

  **Completion note (1.4):** Full requirement-to-test mapping below. Every requirement in every spec under `openspec/specs/` is mapped to an automated test, a manual hardware check, or a manual app (Flutter) check. No requirement is unmapped.

  **Server-affected specs — automated coverage:**
  - **alarm-firing:** Wake-up lighting ramp → `app/hue_test.go:TestWakeUpRampWaitsForFestiveHold`, `app/hue_festive_test.go:TestFestiveTakeoverPausesWakeUpRamp`. Board cast holds receiver → `app/board_cast_resume_test.go` (3 tests). Service failure isolation → `app/alarm_executor_test.go:TestStartAudioDisabledNoopsWhileOtherLegsRun`, `app/kasa_test.go:TestStartPlugControlOneFailingPlugDoesNotBlockOthers`. Sonos target unresolvable mid-alarm → **manual hardware check** (physical Sonos offline).
  - **alarm-management:** Settings parity/round-trip → `api/alarm_test.go` (8 tests). Sonos-less alarms → `app/alarm_test.go:TestAlarmServiceCreateSonosOptional`, `app/alarm_executor_disabled_test.go`. Board preset/intro/calendar selection → `api/alarm_test.go`, `app/alarm_board_preset_test.go`, `app/alarm_board_intro_test.go`. One-off alarm dates → `database/alarm_repository_test.go`. App-side editor UX (pickers, delete overflow, phantom error) → **manual Flutter check**.
  - **alarm-stop:** Server stop endpoints → `api/audio_test.go`, `api/kasa_test.go:TestKasaAPISwitchOnOff`, `api/chromecast_test.go`. App-side stop panel UI → **manual Flutter check**.
  - **board-management:** Preset CRUD + delete-protection → `api/board_timeline_test.go` (5 tests), `app/board_settings_test.go` (16 tests). Timeline logic → `app/board_timeline_test.go` (14 tests). View previews → `app/board_settings_test.go:TestBoardServiceTimelineSettingsViewPreviews`, `api/board_serving_test.go`. Calendar panels without alarm calendar → `app/calendar_test.go:TestRevealPanelRendersNoContentWithoutAddressedCalendar`. App-side builder/stepper UI → **manual Flutter check**.
  - **calendar-management:** Calendar CRUD + validation → `api/calendar_test.go` (8 tests). Day content/would-draw → `api/calendar_test.go:TestCalendarContentAPI`, `TestCalendarDayWouldDrawAPI`; `app/calendar_test.go` (16 tests). Video render/status/cast → `api/calendar_test.go` (9 tests) + `api/calendar_video_cast_test.go` (2 new). Random assignments → `api/calendar_test.go:TestCalendarRandomProposalsAPI`; `app/calendar_advent_test.go` (4 tests). Transient vs recording draws → `app/calendar_test.go` (4 tests). App-side advent tooling/narrow-screen layout → **manual Flutter check**.
  - **device-pairing-management:** Pairing (PIN, lockout, local-only) → `api/auth_test.go` (7 new tests). Device list/revoke → `api/auth_test.go` (4 new tests). Auth middleware → `api/middleware_test.go` (4 new tests). App-side revocation UX → **manual Flutter check**.
  - **kasa-plug-control:** Discovery/status → `app/kasa_test.go` (3 tests), `api/kasa_test.go:TestKasaAPIStatus`, `TestKasaAPIPlugs`. Per-alarm selection/validation → `app/kasa_test.go:TestValidateKasa`. Alarm-triggered switching → `app/kasa_test.go` (3 tests), `app/alarm_executor_disabled_test.go` (2 new). Manual control → `api/kasa_test.go:TestKasaAPISwitchOnOff`, `TestKasaAPISwitchUnknownPlug`. Physical plug actuation → **manual hardware check**.
  - **media-library:** List/upload/delete/serving → `api/media_test.go` (10 tests). App-side thumbnail/preview UI → **manual Flutter check**.
  - **services-control:** Kasa/Chromecast/audio endpoints → `api/kasa_test.go`, `api/chromecast_test.go`, `api/audio_test.go`. Sonos group control, Hue light control → **manual hardware check** (physical devices). App-side collapsible sections, sliders → **manual Flutter check**.

  **App-only specs — all manual Flutter checks (no server component):**
  - **app-identity:** Launcher icon, display name, launch screen.
  - **app-navigation:** Three-tab navigation, settings page, status tile navigation.
  - **app-theme:** System theme, dynamic color, themed surfaces.
  - **app-usability:** Error presentation, confirmations, loading/empty states, haptics, accessibility, system insets. (Server error bodies are covered by the `api/` tests above.)
  - **home-overview:** Clock dashboard, firing panel, device status tiles, system insets.

  Verified: full Go gate PASS.

## 2. Test Seams and Critical Characterization

- [ ] 2.1 Inject a clock into `internal/scheduler` while preserving existing callers, and add fake-clock tests for occurrence selection, due windows, overdue grace, and firing deduplication; verify with `GOCACHE=/tmp/go-build-cache go test -race ./internal/scheduler` and the full Go gate.
- [ ] 2.2 Inject an HTTP client or transport into `internal/weather` and add parsing, malformed-response, and request-failure tests; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/weather` and the full Go gate.
- [ ] 2.3 Add a fakeable client/transport seam for `internal/sonos` and characterize its SOAP/parsing and failure paths without changing the vendored or external protocol behavior; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/sonos` and the full Go gate.
- [ ] 2.4 Add fakeable Hue client and retry/sleeper seams and tests for light mutations, retries, cancellation, and error propagation while preserving the current retry policy; verify with `GOCACHE=/tmp/go-build-cache go test -race ./internal/hue` and the full Go gate.
- [ ] 2.5 Add characterization tests and narrow seams for the `internal/chromecast` adapter only, leaving `server/third_party/` untouched; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/chromecast` and the full Go gate.
- [ ] 2.6 Add injectable HTTP/file-system seams and focused tests for `internal/basemap` and `internal/audio`, including unavailable-network and invalid-path cases; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/basemap ./internal/audio` and the full Go gate.
- [ ] 2.7 Add alarm-repository characterization cases for every column group, nullable values, JSON fields, timestamps, and reference constraints before changing its mapping; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/database` and the full Go gate.

## 3. Transport Extraction

- [ ] 3.1 Replace fixed-schema `map[string]any` application/transport contracts, starting with calendar video status, with named typed results and DTOs; verify JSON compatibility with the calendar API/app tests and the full Go gate.
- [ ] 3.2 Replace API test dependence on concrete `app.Services` literals with narrow handler dependencies and fakes, keeping route registration unchanged; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/api` and the full Go gate.
- [ ] 3.3 Centralize duplicated HTTP error-translation mechanics while preserving each endpoint's existing status code and response body; verify the characterization/contract tests for alarm, calendar, media, board, and device errors plus the full Go gate.
- [ ] 3.4 Move `BoardService.Handler` out of `internal/app` into a transport adapter and update `cmd/api` mounting without changing paths, methods, headers, or file responses; leave `NewMediaHandler` behind the temporary facade until task 4.2 supplies its narrow repository port; verify targeted board handler tests, `GOCACHE=/tmp/go-build-cache go build ./cmd/api`, no new concrete database/display import in `internal/api`, and the full Go gate.
- [ ] 3.5 Remove direct handler orchestration that belongs in application services, beginning with calendar day resolution and validation, while retaining a temporary facade for unchanged callers; verify calendar behavior tests and the full Go gate.

## 4. Feature Application Decomposition

- [ ] 4.1 Extract calendar CRUD, day-content resolution, and validation into a cohesive calendar application package with consumer-owned repository/content ports; verify calendar API/app/database tests and inspect `go list` output to confirm handlers no longer call the repository directly.
- [ ] 4.2 Extract media use cases and stored-path resolution into a focused media application/transport boundary with a narrow repository port, then move `NewMediaHandler` out of `internal/app` using that port; verify media API/app/database tests, no concrete database import in `internal/api`, and the full Go gate.
- [ ] 4.3 Extract alarm application orchestration and executor dependencies from the catch-all app package while preserving alarm JSON, firing, and preset/calendar reference behavior; verify alarm, scheduler, API, and app tests plus the full Go gate.
- [ ] 4.4 Split board, timeline, preview, and video responsibilities into focused packages or files with explicit renderer/cache/weather/bus-realtime ports and no `net/http` dependency in application logic; verify board timeline, cast, prewarm, and calendar-video tests plus the full Go gate.
- [ ] 4.5 Move device-facing application services into focused packages and replace mutable setter/`init*` wiring with constructor and explicit lifecycle injection, preserving disabled/unavailable behavior; verify device/app tests, targeted race tests, and the full Go gate.
- [ ] 4.6 Reduce `cmd/api` to composition and lifecycle responsibilities by moving feature wiring out of business logic and adding startup/shutdown characterization where needed; verify `GOCACHE=/tmp/go-build-cache go build ./cmd/...`, targeted lifecycle tests, and the full Go gate.
- [ ] 4.7 Migrate `cmd/dashboard/preview` off catch-all `app` constructors onto the new feature packages and explicit wiring, preserving its flags, rendered output, and no-Chromecast behavior; verify `GOCACHE=/tmp/go-build-cache go build ./cmd/dashboard/preview`, targeted preview tests or a fixed-input smoke render, and the full Go gate.
- [ ] 4.8 Move the app-level weather adapter into `internal/weather` and the realtime snapshot/enrichment adapter into `internal/bus`, preserving nil/disabled behavior, cache TTL, refresh, and enrichment semantics while updating both composition roots and wiring consumers through consumer-owned ports rather than concrete adapters; verify weather/bus/app tests, the preview build or fixed-input smoke render, no concrete adapter construction in feature application logic, and the full Go gate.
- [ ] 4.9 Extract the duplicated atomic-file replacement helper into focused `internal/fsutil` and migrate board, device, database, and auth callers without changing permissions, temporary-file cleanup, or failure behavior; verify focused fsutil tests plus the affected package tests and the full Go gate.

## 5. Infrastructure Hardening

- [ ] 5.1 Replace the alarm repository's duplicated positional column/argument mapping with one verified mapping strategy, using existing/standard-library mechanisms unless a generator is separately approved; verify all repository round-trip/constraint tests and the full Go gate with unchanged SQL semantics.
- [ ] 5.2 Deduplicate the scheduler's firing paths only after the 2.1 characterization tests pass, preserving occurrence keys, offsets, grace periods, and error handling; verify with `GOCACHE=/tmp/go-build-cache go test -race ./internal/scheduler` and the full Go gate.
- [ ] 5.3 Add bus protobuf/cache fuzz targets and encode/decode round-trip goldens, then make only test-protected codec cleanups; verify with targeted `go test` fuzz smoke runs, `GOCACHE=/tmp/go-build-cache go test ./internal/bus`, and the full Go gate.
- [ ] 5.4 Add deterministic display golden-image tests and then split the largest rendering functions by responsibility without changing pixels or fallback behavior; verify the display golden/tests and the full Go gate.
- [ ] 5.5 Separate schema migration from data-seed imports while preserving migration order and imported data, or stop and report if the current coupling cannot be separated without a behavior change; verify database migration/import tests and the full Go gate.
- [ ] 5.6 Add auth-store characterization tests for persistence and random-source failure paths and document any discovered defect for a separate change rather than fixing it silently; verify `GOCACHE=/tmp/go-build-cache go test ./internal/auth` and the full Go gate.

## 6. Final Integration and Cleanup

- [ ] 6.1 Remove the temporary `internal/app` facade and obsolete compatibility adapters after all callers—including `cmd/api` and `cmd/dashboard/preview`—are migrated; verify `go list ./...` shows no remaining dependency on the catch-all package and the full Go gate passes.
- [ ] 6.2 Check the final dependency rules with `go list` and targeted source inspection: no infrastructure imports from `internal/api`, no `net/http` in feature application logic, no construction or behavioral use of infrastructure implementations by feature application code, and only the explicitly approved type-only shared DTO imports from design Decision 1; verify board/weather/realtime consumers use ports, the inspection is clean, and the full Go gate passes.
- [ ] 6.3 Review every touched file for cohesive naming, focused responsibilities, typed contracts, and the repository comment policy, removing only stale or obvious narration; verify the diff review is complete, `gofmt -l` prints nothing, and the full Go gate passes.
- [ ] 6.4 Verify the final integration with the full Go gate and `GOCACHE=/tmp/go-build-cache go test -race ./...` (or document any environment-specific exclusion), and confirm every preceding checkbox has direct test or command evidence.

## Workflow follow-up

- Run the repository's spec-review pass over `proposal.md`, `design.md`, and `tasks.md` after proposal creation and again before archive, including requirement/delta hygiene and two-way task traceability.
- Archive only after implementation and the repository's review-and-commit requirements are satisfied; do not edit main specs during implementation.
- Do not deploy to the Raspberry Pi, push, or open a PR without a separate explicit request.
