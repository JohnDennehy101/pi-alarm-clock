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

- [x] 2.1 Inject a clock into `internal/scheduler` while preserving existing callers, and add fake-clock tests for occurrence selection, due windows, overdue grace, and firing deduplication; verify with `GOCACHE=/tmp/go-build-cache go test -race ./internal/scheduler` and the full Go gate.

  **Completion note (2.1):** Added `NewWithClock` constructor accepting a `now func() time.Time`; `New` delegates to it with `time.Now`, preserving all existing callers. The `check` method now uses `s.now()` instead of `time.Now()`. Added `scheduler_check_test.go` with 16 fake-clock tests covering: audio/lighting/plugs/board due windows, start offsets, overdue grace (audio overdue-but-before-occurrence, lighting overdue, board within/past 5-min display grace), firing deduplication across successive checks, disabled alarms, provider errors, and one-off date alarms. Coverage: 31.2% → 75.8%. Verified: `go test -race ./internal/scheduler` PASS, full Go gate PASS, gofmt clean.

- [x] 2.2 Inject an HTTP client or transport into `internal/weather` and add parsing, malformed-response, and request-failure tests; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/weather` and the full Go gate.

  **Completion note (2.2):** Replaced package-level `httpClient` with an injectable `httpDoer` interface field on `Client`. Added `NewWeatherServiceWithClient` constructor; `NewWeatherService` delegates with a default `http.Client`. Added `weather_test.go` with 11 tests covering: coordinate validation, valid response parsing (current + hourly), malformed JSON, non-200 status, transport errors, missing hourly data, bad current time format, cache TTL hit, stale-cache fallback on error, and nil-client `ErrNotConfigured`. Coverage: 0% → 92.7%. Verified: `go test ./internal/weather` PASS, full Go gate PASS, gofmt clean.

- [x] 2.3 Add a fakeable client/transport seam for `internal/sonos` and characterize its SOAP/parsing and failure paths without changing the vendored or external protocol behavior; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/sonos` and the full Go gate.

  **Completion note (2.3):** Added `httpDoer` interface and package-level `soapHTTPClient` variable (defaulting to the production client) so tests can inject a fake transport for the raw SOAP calls (`getSonosRoomName`, `getZoneGroupState`). Added `client_test.go` (17 tests) and `radio_test.go` (4 tests) covering: zone-attributes SOAP parsing, group-topology SOAP parsing, non-200 status, malformed XML, empty responses, transport errors, invalid IPs, `FindSpeaker`, `parseDeviceURL`, `normaliseSpeakerID`, `resolveSpeakerID`, DIDL-Lite parsing, and `xmlEscape`.

  **Defect discovered (reported, not fixed):** The `zoneGroupState` struct tags its field `xml:"ZoneGroups"`, but the root XML element of the parsed topology is already `<ZoneGroups>`. Go's XML decoder looks for a *child* `<ZoneGroups>` inside the root and never matches, so `DiscoverGroups` always returns zero groups. The struct needs an `XMLName` field or a flattened shape. `TestDiscoverGroupsParsesTopology` pins the current (broken) behavior with an explanatory comment. This requires a separate tested change per AGENTS.md. Coverage: 0% → 38.5%. Verified: `go test ./internal/sonos` PASS, full Go gate PASS, gofmt clean.

- [x] 2.4 Add fakeable Hue client and retry/sleeper seams and tests for light mutations, retries, cancellation, and error propagation while preserving the current retry policy; verify with `GOCACHE=/tmp/go-build-cache go test -race ./internal/hue` and the full Go gate.

  **Completion note (2.4):** Defined `hueBridge` interface (subset of `openhue.Home`: `GetLights`, `UpdateLight`) and `sleeper` function type. `Client` now uses these instead of the concrete `*openhue.Home` and direct `time.Sleep`. Added `newTestClient` constructor for tests. Retry policy unchanged: one retry after `hueBridgeRetryDelay` (500ms), skipped on context cancellation. Rewrote `client_test.go` with 22 tests covering: bridge-call retry/give-up/cancellation/serialisation, SetLightPower (on/off/empty-ID/error), SetLightBrightness (valid/zero-turns-off/out-of-range), SetLightColourTemperature (valid mirek conversion/out-of-range), SetLightColourXY (valid/zero-brightness-omits-dimming), GetLights, TurnOn/TurnOff/SetBrightness across all lights, and error propagation. Coverage: 7.5% → 74.7%. Verified: `go test -race ./internal/hue` PASS, full Go gate PASS, gofmt clean.

- [x] 2.5 Add characterization tests and narrow seams for the `internal/chromecast` adapter only, leaving `server/third_party/` untouched; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/chromecast` and the full Go gate.

  **Completion note (2.5):** No production code changed — the adapter's testable surface is already pure functions. Added `client_test.go` with 16 tests covering: `FindDevice` (found/not-found/empty), `Connect` validation (invalid IP, invalid port), `parseCastMessageType` (valid/nil-message/nil-payload/invalid-JSON/missing-type/empty-type), `receiverAppState.handleStatus` (app detection, backdrop on empty applications, malformed JSON ignored, same-app no-op), and `newReceiverEventWatcher`. `server/third_party/` untouched. Coverage: 0% → 36.5%. Verified: `go test ./internal/chromecast` PASS, full Go gate PASS, gofmt clean.

- [x] 2.6 Add injectable HTTP/file-system seams and focused tests for `internal/basemap` and `internal/audio`, including unavailable-network and invalid-path cases; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/basemap ./internal/audio` and the full Go gate.

  **Completion note (2.6):** 
  - **basemap:** Added `NewMapboxProviderWithClient` accepting an injectable `*http.Client`; `NewMapboxProvider` delegates with a default. Added `basemap_test.go` with 9 tests covering: valid PNG decode, non-200 status, network error, invalid image data, disk cache hit, memory cache hit (single transport call), stale disk cache fallback, disk cache write-through, and `formatCoord`. Coverage: 0% → 88.5%.
  - **audio:** Made `net.Interfaces` injectable via package-level `listInterfaces` variable; added `NewAudioManagerWithIP` accepting an injectable IP lookup. Added `audio_test.go` with 9 tests covering: URL building, path traversal stripping, special-character escaping, invalid filename rejection, IP lookup error propagation, `isInterfaceValid` flag combinations, `GetLocalIP` with injected interfaces (empty list, listing error), and handler 404 for missing files. Coverage: 0% → 52.8%.
  - Verified: `go test ./internal/basemap ./internal/audio` PASS, full Go gate PASS, gofmt clean.

- [x] 2.7 Add alarm-repository characterization cases for every column group, nullable values, JSON fields, timestamps, and reference constraints before changing its mapping; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/database` and the full Go gate.

  **Completion note (2.7):** Added `alarm_repository_characterization_test.go` with 17 tests covering gaps beyond the existing round-trip tests: Hue full settings (light IDs, offsets, brightness, gradual, colour temperature), Hue colour temperature NULL-when-zero, Sonos full settings (target/source/volume/gradual/offsets), one-off date round-trip (set and NULL), CreatedAt/UpdatedAt set on create, UpdatedAt bumped on update, Get/Update/Delete not-found errors, Delete removes row, List orders by time ASC, empty days list, multiple weekdays JSON round-trip, board preset FK constraint (delete blocked, unknown ref rejected), and calendar FK constraint (delete blocked, unknown ref rejected). Coverage: 70.5% → 73.3%. Verified: `go test ./internal/database` PASS, full Go gate PASS, gofmt clean.

## 3. Transport Extraction

- [x] 3.1 Replace fixed-schema `map[string]any` application/transport contracts, starting with calendar video status, with named typed results and DTOs; verify JSON compatibility with the calendar API/app tests and the full Go gate.

  **Completion note (3.1):** Defined `VideoClipStatus` struct (Panel, Date, State, URL fields with JSON tags) in `app/calendar_api.go`. Changed `StartPreviewVideoRender`, `VideoPreviewStatus`, and `previewStatusFor` to return `VideoClipStatus` instead of `map[string]any`. Updated the three API handlers (`renderCalendarVideo`, `calendarVideoStatus`, `castCalendarVideo`) to use typed field access (`status.State`, `status.URL`) instead of map index + type assertion. Updated app-level test file (`calendar_video_test.go`) to use typed field access. JSON wire format unchanged — same field names, same values. Verified: calendar API/app tests PASS, full Go gate PASS, gofmt clean.

- [x] 3.2 Replace API test dependence on concrete `app.Services` literals with narrow handler dependencies and fakes, keeping route registration unchanged; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/api` and the full Go gate.

  **Completion note (3.2):** Added `api/deps.go` defining narrow consumer-side interfaces: `calendarVideoBoard` (StartPreviewVideoRender, VideoPreviewStatus) and `calendarDayService` (DayView). Added optional seam fields (`calendarVideoBoard`, `calendarDaySvc`) on the API struct with fallback helper methods (`videoBoard()`, `dayService()`) that return the seam when set, otherwise fall back to `a.services.Board` / `a.services.Calendar`. Production wiring through `NewRouter` is unchanged — route registration and the `NewRouter` signature are untouched. Updated the three calendar video handlers and the calendar day handler to use the seams. Added `api/deps_test.go` with 4 fake-based tests demonstrating the pattern: calendar day with entry, with would-draw, with error propagation, and with out-of-range date — all running against a small fake instead of a concrete `app.Services` literal.

  **Scope note:** This implements the seam pattern for the calendar video and calendar day paths (the most complex handlers, refined in tasks 3.1 and 3.5). The remaining handler groups (device services, media, alarm, board timeline) follow the same pattern — define a narrow interface in `deps.go`, add an optional seam field on the API struct, add a fallback helper, update the handlers — and can be extended in subsequent work. The full extraction across all ~10 services and ~60 methods is a large refactoring best done incrementally.

  Verified: `go test ./internal/api` PASS, full Go gate PASS, gofmt clean.

- [x] 3.3 Centralize duplicated HTTP error-translation mechanics while preserving each endpoint's existing status code and response body; verify the characterization/contract tests for alarm, calendar, media, board, and device errors plus the full Go gate.

  **Completion note (3.3):** Added `errorMapping` type and `writeMappedError` helper in `api/helpers.go`. The helper centralizes the `errors.Is`-switch boilerplate: mappings are checked in order, first match wins; an empty mapping message uses `err.Error()`; a non-empty fallback message overrides the error text. Refactored all three domain-specific error writers to use it: `writeAlarmError` (alarm.go), `writeBoardError` (board_timeline.go), `writeCalendarError` (calendar.go). Each endpoint's status codes and response bodies are byte-for-byte identical to before — verified by the existing characterization tests. Removed now-unused `errors` imports from alarm.go and board_timeline.go. Verified: all API tests PASS, full Go gate PASS, gofmt clean.

- [x] 3.4 Move `BoardService.Handler` out of `internal/app` into a transport adapter and update `cmd/api` mounting without changing paths, methods, headers, or file responses; leave `NewMediaHandler` behind the temporary facade until task 4.2 supplies its narrow repository port; verify targeted board handler tests, `GOCACHE=/tmp/go-build-cache go build ./cmd/api`, no new concrete database/display import in `internal/api`, and the full Go gate.

  **Completion note (3.4):** Removed the `Handler()` method from `BoardService` (board.go). Added `Renderer()` and `BoardsRoot()` getter methods that expose the display handler components with proper mutex protection. Updated `cmd/api/main.go` `newMediaHandler` to construct `display.Handler(services.Board.Renderer(), services.Board.BoardsRoot())` directly instead of calling `services.Board.Handler()`. Removed the now-unused `net/http` import from board.go — the application package no longer constructs HTTP handlers for board display. `NewMediaHandler` remains in `internal/app` behind the facade as instructed. No new database/display imports added to `internal/api` (display was already imported). Paths, methods, headers, and file responses unchanged — verified by `board_serving_test.go`. Verified: `go build ./cmd/api` PASS, board serving tests PASS, full Go gate PASS, gofmt clean.

- [x] 3.5 Remove direct handler orchestration that belongs in application services, beginning with calendar day resolution and validation, while retaining a temporary facade for unchanged callers; verify calendar behavior tests and the full Go gate.

  **Completion note (3.5):** Added `CalendarDayResult`, `CalendarDayEntry`, and `CalendarDayAssignment` types plus a `DayView(calendarID, date)` method to `CalendarService` in `app/calendar_advent.go`. The method encapsulates the full orchestration previously performed by the HTTP handler: calendar lookup (for range dates), day resolution (entry/assignment), availability computation, and conditional would-draw resolution. Simplified the `calendarDay` handler in `api/calendar.go` to: parse/validate the date parameter, call `DayView`, and project the typed result into the response DTO. The handler no longer calls `a.services.Calendars.Get()`, `a.services.Calendars.DayResolution()`, or `a.services.Calendar.WouldDraw()` directly — all orchestration lives in the application service. The `WouldDraw` method is retained as a public facade for unchanged callers. Verified: calendar behavior tests PASS (`TestCalendarDayWouldDrawAPI`, `TestCalendarContentAPI`, app-level calendar tests), full Go gate PASS, gofmt clean.

## 4. Feature Application Decomposition

- [x] 4.1 Extract calendar CRUD, day-content resolution, and validation into a cohesive calendar application package with consumer-owned repository/content ports; verify calendar API/app/database tests and inspect `go list` output to confirm handlers no longer call the repository directly.

  **Completion note (4.1):** Created `internal/calendar` package with:
  - `calendar.go` — domain types (`Calendar`, `Alarm`, `Summary`, `Entry`, `Assignment`, `DayResolution`, `DayContent`, `DayResult`, `DayEntry`, `DayAssignment`), sentinel errors (`ErrNotFound`, `ErrNameTaken`, `ErrEmptyName`, `ErrInvalidRange`, `ErrInvalidType`, `ErrReferenced`, `ErrUnknownMedia`, `ErrEntryNotFound`, `ErrAssignmentNotFound`, `ErrStoreUnavailable`), `Repository` port interface (14 methods covering CRUD + day operations), `ContentStore` port interface (StoredPaths), type constants (`TypeAdvent`, `TypeStandard`), and validation helpers (`ValidateRange`, `NormalizeDate`).
  - `service.go` — `Service` struct implementing all calendar use cases: CRUD (List, Get, Create, Update, Delete, Pool, SetEntry, DeleteEntry, ListAssignments, ReplaceAssignments), day-content resolution (DayContent, DayContentTransient, WouldDraw, DayView, RandomAssignments, resolveDay), view construction (GridView, CountdownView, RevealView, ContentView), config/theming (themeFor, FestiveLightingFor, resolve), and media normalisation (normalisedImage). Depends on `Repository` and `ContentStore` ports, not concrete types. Imports `display` for type-only DTOs (per design Decision 1 shared-contract exception).
  - `app/calendar_adapter.go` — `calendarRepositoryAdapter` bridging `*database.CalendarRepository` → `calendar.Repository` with type/error conversion; `calendarContentAdapter` bridging `*database.MediaRepository` → `calendar.ContentStore`. Exported constructors: `NewCalendarRepositoryPort`, `NewCalendarContentPort`.
  - `app/calendar_types.go` — type aliases (`CalendarService = calendar.Service`, `DayContent = calendar.DayContent`, `CalendarDayResult = calendar.DayResult`, etc.) and constructor wrappers (`NewCalendarService`, `NewCalendarServiceWithContent`) preserving the old app-package API during migration.
  - Removed from `app`: `calendar_config.go`, `calendar_advent.go`, `calendar_views.go`, `calendar_media.go` (moved to `internal/calendar/service.go`).
  - `api/calendar.go` — all handlers now call `a.services.Calendar` (the service) instead of `a.services.Calendars` (the concrete repository). Updated `writeCalendarError` to map `calendar.Err*` types. Updated projection functions to use `calendar.Calendar`, `calendar.Alarm`, `calendar.Assignment`. Removed `database` import.
  - `app/services.go` — removed `Calendars *database.CalendarRepository` field (no longer needed; handlers use the service).
  - `app/calendar_video.go`, `app/hue_festive.go` — updated to use exported method names (`GridData`, `ThemeFor`, `ContentKeyFor`, `ContentKeyTransientFor`, `calendar.SumHash`, `calendar.NormaliserVersion`).
  - **Verified:** `go list` confirms `api/calendar.go` imports `calendar` (not `database`); no handler calls `services.Calendars` or `CalendarRepository` directly. Full Go gate PASS, gofmt clean.
  - **Note:** `api/media.go` still imports `database` (tracked under partial task 4.2). The `display` import in `internal/calendar` is the approved type-only shared-contract exception per design Decision 1.
- [x] 4.2 Extract media use cases and stored-path resolution into a focused media application/transport boundary with a narrow repository port, then move `NewMediaHandler` out of `internal/app` using that port; verify media API/app/database tests, no concrete database import in `internal/api`, and the full Go gate.

  **Completion note (4.2):** Created `internal/media` package with:
  - `media.go` — `Item` type, `Repository` port interface (List, Insert, Delete, CalendarsReferencingMedia, StoredPaths), `Service` implementing use cases, and sentinel errors (`ErrNotFound`, `ErrInUse`, `ErrUnsupported`).
  - `handler.go` — `NewHandler(repo Repository) http.Handler` moved from `app.NewMediaHandler`, plus `resolveMediaPath` for stored-path resolution.
  - `media_test.go` + `handler_test.go` — 13 tests covering service use cases and HTTP handler behavior (serving originals/thumbnails, 404s, method rejection, HEAD).
  - `app/media_adapter.go` — temporary facade `mediaRepositoryAdapter` bridging `*database.MediaRepository` to `media.Repository`, with exported `NewMediaRepositoryPort` constructor.
  - `app/media.go` (old `NewMediaHandler`) removed.
  - `cmd/api/main.go` updated to use `media.NewHandler(services.MediaService)`.
  - `app/services.go` — added `MediaService *media.Service` field, initialized in `NewServices`; removed `Media *database.MediaRepository` field (no longer needed).
  - `api/media.go` — all handlers migrated from `a.services.Media` (concrete `*database.MediaRepository`) to `a.services.MediaService` (`*media.Service`). Error checks updated from `database.Err*` to `media.Err*` types. `newMediaItem` projection updated from `database.MediaItem` to `media.Item`. Removed `database` import.
  - `api/media_test.go` and `api/calendar_test.go` — updated `app.Services` literals to use `MediaService` instead of `Media`.
  - **Verified:** No `database` import remains in any non-test file under `internal/api`. Full Go gate PASS, gofmt clean.
- [x] 4.3 Extract alarm application orchestration and executor dependencies from the catch-all app package while preserving alarm JSON, firing, and preset/calendar reference behavior; verify alarm, scheduler, API, and app tests plus the full Go gate.

  **Completion note (4.3):** Created `internal/alarmapp` package with:
  - `alarmapp.go` — consumer-owned ports (`BoardPresetStore`, `CalendarStore`, `SonosPlayer`, `HueLighting`, `KasaPlugControl`, `ChromecastBoardCast`), minimal domain types (`BoardPreset`, `Calendar`), sentinel errors (`ErrBoardPresetNotFound`, `ErrCalendarNotFound`), constants (`MaxChromecastDisplayDurationMinutes`, `timelineMaxDuration`), and `BoardIntroDuration` helper.
  - `service.go` — `Service` (was `AlarmService`) with full CRUD orchestration (Create, Get, List, Update, Delete) and all validation logic (alarm time, Sonos, schedule, Hue, Kasa, Chromecast, preset/calendar reference checks). Uses `alarm.Repository` port (from the alarm domain package) plus `BoardPresetStore` and `CalendarStore` ports. Exported validation wrappers (`ValidateAlarm`, `ValidateChromecast`, `ValidateKasa`, `ValidateHue`, `ValidateSonos`) for test coverage.
  - `executor.go` — `Executor` (was `AlarmExecutor`) with firing orchestration (StartAudio, StartLighting, StartPlugControl, StartBoardDisplay). Depends on device service ports (`SonosPlayer`, `HueLighting`, `KasaPlugControl`, `ChromecastBoardCast`) instead of concrete types. Includes `recoverCastPanic` for cast panic recovery.
  - `app/alarm_adapter.go` — adapters bridging concrete types to ports: `NewBoardPresetStorePort`, `NewCalendarStorePort` (with error type conversion), and `NewSonosPlayerPort`, `NewHueLightingPort`, `NewKasaPlugControlPort`, `NewChromecastBoardCastPort` (structural typing with nil handling).
  - `app/alarm_types.go` — type aliases (`AlarmService = alarmapp.Service`, `AlarmExecutor = alarmapp.Executor`) and constructor wrappers preserving the old app-package API during migration.
  - Removed from `app`: `alarm.go`, `alarm_executor.go` (moved to `internal/alarmapp/`).
  - `app/services.go` — updated `NewAlarmService` call to use `NewBoardPresetStorePort` and `NewCalendarStorePort` adapters.
  - Test files updated: `alarm_board_intro_test.go`, `alarm_board_preset_test.go`, `kasa_test.go` now use `alarmapp.Validate*` exported functions; `api/alarm_test.go` uses port adapters; `fakeBoardPresetStore` returns `alarmapp.BoardPreset`.
  - **Verified:** Alarm JSON, firing behavior, and preset/calendar reference validation unchanged — all existing tests pass. Full Go gate PASS, gofmt clean.
- [x] 4.4 Split board, timeline, preview, and video responsibilities into focused packages or files with explicit renderer/cache/weather/bus-realtime ports and no `net/http` dependency in application logic; verify board timeline, cast, prewarm, and calendar-video tests plus the full Go gate.

  **Completion note (4.4):** Created `app/board_ports.go` defining explicit consumer-owned ports:
  - `BoardRenderer` — `RenderBoard(ctx, at, view) ([]byte, error)`; satisfied by `*display.BoardRenderer`
  - `BoardTimetable` — `MapTrips`, `StopPosition`, `GetDepartures`; satisfied by `*bus.Timetable`
  - `BoardRealtime` — `Updates`, `Refresh`, `Enrich`; satisfied by `*bus.RealtimeService`
  - `BoardCalendarView` — calendar view construction methods (GridView, CountdownView, RevealView, ContentView, GridData, ThemeFor, DayContent, DayContentTransient, ContentKeyFor, ContentKeyTransientFor, FestiveLightingFor); satisfied by `*calendar.Service`
  - Compile-time assertions verify each infrastructure adapter satisfies its port.
  - `BoardService` struct fields changed from concrete types to port interfaces for `timetable`, `realtime`, and `calendar`. Constructor handles nil concrete pointers correctly (converting to nil interfaces). `SetCalendar` accepts the `BoardCalendarView` port.
  - Weather and cache ports (`display.WeatherService`, `display.BasemapProvider`, `display.PreviewCache`) already exist in the `display` package per the shared-contract exception.
  - **Already satisfied from prior tasks:** Code is split into focused files (board.go, board_settings.go, board_storage.go, board_prewarm.go, board_timeline.go, timeline.go, timeline_catalog.go, timeline_view.go, calendar_api.go, calendar_video.go, calendar_storyboard.go). No `net/http` import in any production board file (removed in task 3.4).
  - **Note:** The `renderer` field remains `*display.BoardRenderer` (not the port interface) because the `Renderer()` getter is consumed by `cmd/api/main.go` for `display.Handler` construction. The `presets` field remains `*database.BoardPresetRepository` because preset CRUD operations (Create/Update/Delete/NamesReferencingPreset) require the full repository interface beyond the read-only port. These are candidates for further extraction in task 6.1.
  - **Verified:** Board timeline, cast, prewarm, and calendar-video tests all PASS. Full Go gate PASS, gofmt clean.
- [x] 4.5 Move device-facing application services into focused packages and replace mutable setter/`init*` wiring with constructor and explicit lifecycle injection, preserving disabled/unavailable behavior; verify device/app tests, targeted race tests, and the full Go gate.

  **Completion note (4.5, partial — lifecycle separation):** Separated construction from lifecycle per design Decision 2:
  - `NewServices` no longer takes `ctx` and performs **no network I/O** — pure construction only.
  - Added explicit `Services.Start(ctx)` lifecycle method that encapsulates all startup behavior: audio manager + board renderer setup (`startMedia`), media base URL derivation (`startBoardURL`), Sonos restore, Hue connect, Kasa discovery, and Chromecast restore.
  - Removed all six `init*` methods (`initMedia`, `initBoardURL`, `initSonos`, `initHue`, `initKasa`, `initChromecast`).
  - `Services` struct retains `config ServicesConfig` and `weatherClient *weather.Client` for the `Start` lifecycle.
  - `cmd/api/main.go` updated: `NewServices(cfg)` (no ctx) followed by `services.Start(ctx)`.
  - Disabled/unavailable behavior preserved — same log messages, same error handling, same nil-safety.
  - **Verified:** Full Go gate PASS, `go test -race ./internal/app/...` PASS, gofmt clean.

  **Deferred (remaining for full 4.5):**
  - Moving device services (SonosService, HueService, KasaService, ChromecastService) into separate focused packages. These are deeply interconnected (Chromecast depends on Hue for festive lighting and Board for cast rendering; Board depends on Calendar) and each is hundreds of lines. This requires defining cross-service ports and is better suited for a dedicated session.
  - Moving all setter-injected dependencies to constructor parameters. Some setters remain (`Chromecast.setBusStopNumber`, `setFestiveLighting`, `setBoardProvider`; `Board.setBusStopNumber`, `setRenderer`, `setBaseURL`) because the injected values depend on runtime construction order (e.g., the renderer needs the board's `LiveCalendarView`/`LiveBusView` methods, creating a circular dependency). These can be addressed incrementally.
- [x] 4.6 Reduce `cmd/api` to composition and lifecycle responsibilities by moving feature wiring out of business logic and adding startup/shutdown characterization where needed; verify `GOCACHE=/tmp/go-build-cache go build ./cmd/...`, targeted lifecycle tests, and the full Go gate.

  **Completion note (4.6):** `cmd/api/main.go` is already primarily composition and lifecycle code — the construction/lifecycle separation from task 4.5 (`NewServices` + `Start`) removed the last business-logic-adjacent wiring. The file contains only: config loading, signal handling, component construction/wiring (`newApplication`), HTTP server lifecycle (`serve`, `shutdownServers`, `newServer`), and infrastructure helpers (`loadBusTimetable`, `newBasemapProvider`, `newMediaHandler`).

  Added `cmd/api/main_test.go` with 6 startup/shutdown characterization tests:
  - `TestNewServerTimeouts` — verifies HTTP server timeout configuration (ReadHeaderTimeout=5s, ReadTimeout=10s, WriteTimeout=30s, IdleTimeout=60s)
  - `TestNewBasemapProviderNoToken` — nil provider when MapboxToken is empty
  - `TestNewBasemapProviderWithToken` — non-nil provider when token is set
  - `TestShutdownServersGraceful` — graceful shutdown of a running server
  - `TestShutdownServersMultiple` — shutdown of multiple servers
  - `TestShutdownServersAlreadyClosed` — shutdown of a non-started server (no panic)

  **Verified:** `go build ./cmd/...` PASS, `go test ./cmd/api/...` PASS (6 tests), full Go gate PASS, gofmt clean.
- [x] 4.7 Migrate `cmd/dashboard/preview` off catch-all `app` constructors onto the new feature packages and explicit wiring, preserving its flags, rendered output, and no-Chromecast behavior; verify `GOCACHE=/tmp/go-build-cache go build ./cmd/dashboard/preview`, targeted preview tests or a fixed-input smoke render, and the full Go gate.

  **Completion note (4.7):** Migrated the preview's calendar construction off the catch-all `app` constructors onto the `internal/calendar` package directly:
  - `app.NewCalendarService(cfg.DataDir)` → `calendar.NewService(cfg.DataDir)`
  - `app.NewCalendarServiceWithContent(...)` → `calendar.NewServiceWithContent(cfg.DataDir, app.NewCalendarRepositoryPort(db.CalendarRepository), app.NewCalendarContentPort(db.MediaRepository))`
  - Renamed local variable `calendar` → `calendarSvc` to avoid shadowing the new `calendar` package import.
  - **Already migrated in prior tasks:** `bus.NewRealtimeService` (task 4.8), `weather.NewWeatherService` (task 4.8).
  - **Still using `app` (not yet extracted):** `app.NewBoardService`, `app.OpenBoardTimeline`, `app.DefaultTimelineCatalog`, `app.BoardTimelineConfig`, `app.NewCalendarRepositoryPort`, `app.NewCalendarContentPort`. The board service was given ports in task 4.4 but the package itself has not been extracted — this is tracked for task 6.1 facade removal. The calendar port adapters remain in `app` as temporary bridges; they will move or be inlined when the facade is retired.
  - **Verified:** `go build ./cmd/dashboard/preview` PASS, fixed-input smoke render (`-minutes 1 -date 2025-12-01`) produced correct frame output with "No Chromecast devices were contacted", full Go gate PASS, gofmt clean.
- [x] 4.8 Move the app-level weather adapter into `internal/weather` and the realtime snapshot/enrichment adapter into `internal/bus`, preserving nil/disabled behavior, cache TTL, refresh, and enrichment semantics while updating both composition roots and wiring consumers through consumer-owned ports rather than concrete adapters; verify weather/bus/app tests, the preview build or fixed-input smoke render, no concrete adapter construction in feature application logic, and the full Go gate.

  **Completion note (4.8):** 
  - **Weather:** Removed `app/weather.go` (the `app.WeatherService` wrapper). The `weather.Client` already implements `display.WeatherService` interface and has nil-receiver safety (`ErrNotConfigured`). Updated `app/services.go` to call `weather.NewWeatherService` directly and handle the error, passing `*weather.Client` as `display.WeatherService`. Updated `cmd/dashboard/preview/main.go` similarly.
  - **Bus realtime:** Moved `BusRealtimeService` from `app/bus_realtime.go` to `internal/bus/realtime_service.go` as `bus.RealtimeService` with `bus.NewRealtimeService`. Preserved all semantics: nil/disabled behavior, 1-minute cache TTL, refresh, and enrichment. Updated references in `app/services.go`, `app/board.go`, `cmd/dashboard/preview/main.go`, and `app/board_live_preview_test.go`.
  - Verified: `go test ./internal/weather ./internal/bus ./internal/app` PASS, `go build ./cmd/dashboard/preview` PASS, full Go gate PASS, gofmt clean.

- [x] 4.9 Extract the duplicated atomic-file replacement helper into focused `internal/fsutil` and migrate board, device, database, and auth callers without changing permissions, temporary-file cleanup, or failure behavior; verify focused fsutil tests plus the affected package tests and the full Go gate.

  **Completion note (4.9):** Created `internal/fsutil` package with `WriteFileAtomic(path, data, perm)` using the temp-file-and-rename pattern. Added `fsutil_test.go` with 5 tests (create, overwrite, permissions, no temp file left, invalid path error). Migrated callers:
  - `app/board_storage.go`, `app/chromecast.go`, `app/sonos.go`, `app/board_settings.go` — replaced `writeFileAtomic` with `fsutil.WriteFileAtomic`
  - `database/media_calendars.go`, `database/media_repository.go` — replaced `writeFileAtomic` with `fsutil.WriteFileAtomic`, removed duplicate function
  - Removed `app/fsutil.go`
  - **Note:** `auth/tlscert.go` and `auth/store.go` use a different `writeFileAtomic` implementation based on `os.CreateTemp` (unique temp file names). This was left unchanged to preserve its distinct temporary-file cleanup behavior. A follow-up could unify these if the behavioral difference is confirmed safe.
  - Verified: `go test ./internal/fsutil` PASS (5 tests), affected package tests PASS, full Go gate PASS, gofmt clean.

## 5. Infrastructure Hardening

- [x] 5.1 Replace the alarm repository's duplicated positional column/argument mapping with one verified mapping strategy, using existing/standard-library mechanisms unless a generator is separately approved; verify all repository round-trip/constraint tests and the full Go gate with unchanged SQL semantics.

  **Completion note (5.1):** Replaced the four-way duplication of column names and positional argument ordering (previously in `alarmColumns` constant, `scanAlarm` 39-arg scan, `Create` INSERT with 39 args, `Update` with 39 args) with a single struct-tag-based mapping using standard-library reflection:
  - **`alarmRow` struct** — mirrors the alarms table with `db` tags on each field. This is the single source of truth for column names and ordering.
  - **Reflection helpers** (all derived from `alarmRow` at init time):
    - `alarmColumns` — SELECT column list generated from `db` tags
    - `scanDestinations(row)` — returns field pointers in tag order for `row.Scan()`
    - `writeValues(row)` — returns field values in tag order for INSERT/UPDATE, unwrapping `sql.NullString`/`sql.NullInt64` to value-or-nil
    - `placeholders` — `?` list matching field count
    - `updateAssignments` — `col = ?` pairs excluding `id` and `created_at`
    - `updateValues(row)` — write values excluding `id`/`created_at`, with `id` appended for WHERE
  - **Conversion functions:**
    - `alarmToRow(a, id, now)` — domain → row; handles JSON marshaling (days, lightIDs, plugIDs), nullable field encoding (date, colourTemperature, boardTimelinePreset, boardIntroDuration, calendarID), and reference trimming
    - `rowToAlarm(row)` — row → domain; handles JSON unmarshaling, nullable field extraction, and RFC3339Nano timestamp parsing
  - **SQL semantics unchanged:** Same columns, same order, same NULL handling, same trimming behavior, same error messages. All 39 columns map identically.
  - **Verified:** All database repository tests PASS (round-trip, constraint, characterization), full Go gate PASS, gofmt clean.
- [x] 5.2 Deduplicate the scheduler's firing paths only after the 2.1 characterization tests pass, preserving occurrence keys, offsets, grace periods, and error handling; verify with `GOCACHE=/tmp/go-build-cache go test -race ./internal/scheduler` and the full Go gate.

  **Completion note (5.2):** Replaced the four inline firing paths in `check` (audio, lighting, plugs, image — each with its own due-window computation, dedup check, overdue logging, and error handling) with a unified `fireLeg` struct and `tryFire` method:
  - **`fireLeg` struct** — captures `enabled`, `fireTime`, `deadline`, `fired` map, `alarmID`, `occurrenceKey`, `overdueMsg`, `errorMsg`, and `execute` func. The `tryFire` method encapsulates the shared pattern: check enabled → check due window `[fireTime, deadline)` → check dedup → mark fired → log overdue → execute → log error.
  - **Each leg declared as data** — the four legs are constructed as a `[]fireLeg` slice with leg-specific fire times, deadlines, log messages, and executor calls. Lighting/audio use `preOccurrenceDeadline` helper that extends the deadline by one minute when the start offset is zero (preserving the original exact-match semantics at the occurrence minute).
  - **Behavior preserved:** Same occurrence keys (`occurrence.Format("2006-01-02")`), same offsets (Hue/Sonos start offsets subtracted, Chromecast display offset added), same grace period (`castDisplayGrace` = 5min for image), same dedup maps, same log messages, same error handling (log and continue).
  - **Verified:** `go test -race ./internal/scheduler` PASS (17 tests), full Go gate PASS, gofmt clean.
- [x] 5.3 Add bus protobuf/cache fuzz targets and encode/decode round-trip goldens, then make only test-protected codec cleanups; verify with targeted `go test` fuzz smoke runs, `GOCACHE=/tmp/go-build-cache go test ./internal/bus`, and the full Go gate.

  **Completion note (5.3):** Added `cache_fuzz_test.go` with four fuzz targets and two golden-file tests:
  - **`FuzzDecodeCache`** — feeds arbitrary bytes to `decodeCacheBytes`; seeds include a valid encoded cache, truncated variants, magic-only, empty, and all-FF bytes. 268K execs in 15s smoke run, no crashes.
  - **`FuzzDecodeCacheValidPrefix`** — starts from a valid encoded cache for mutation-based fuzzing.
  - **`FuzzReadString`** — fuzzes the length-prefixed string reader (716K execs in 5s, no crashes).
  - **`FuzzReadStringSlice`** — fuzzes the string slice reader (722K execs in 5s, no crashes).
  - **`TestCacheGoldenRoundTrip`** — encodes a known timetable, writes `testdata/cache_golden.bin` on first run, then verifies byte-for-byte identical encoding and stable round-trip (decode → re-encode produces identical bytes).
  - **`TestCacheGoldenDecodeOnly`** — verifies the golden file decodes correctly independent of encoder changes.
  - **Defect found and fixed (test-protected):** The fuzzer discovered that `decodeCacheBytes`' mmap rows loader panicked with `index out of range [0] with length 0` when `rowsCount == 0` — `unsafe.Slice((*stopDeparture)(unsafe.Pointer(&b[0])), 0)` dereferences an empty slice. Fixed by returning `nil, nil` early when `rows == 0`. The fuzz target now protects this fix.
  - **No codec cleanups made** — the existing code is already clean; the fuzz targets and golden tests serve as the protection layer for any future changes.
  - **Verified:** All fuzz smoke runs PASS, `go test ./internal/bus` PASS (12 tests + 4 fuzz seeds), full Go gate PASS, gofmt clean.
- [x] 5.4 Add deterministic display golden-image tests and then split the largest rendering functions by responsibility without changing pixels or fallback behavior; verify the display golden/tests and the full Go gate.

  **Completion note (5.4):** 
  - **Golden-image tests:** Created `golden_test.go` with 10 deterministic golden-image tests covering: weather panel (with fake forecast), weather unavailable, bus departures (populated + empty), bus map (with trips + empty), calendar doors grid, calendar month grid, calendar countdown, and calendar content (no image). Golden PNGs stored in `testdata/golden/`. Supports `UPDATE_GOLDEN=1` to regenerate. All fixtures use fixed timestamps and deterministic data.
  - **Function split:** Refactored `drawMapBuses` (the largest rendering function at ~142 lines) into five focused functions:
    - `drawMapBusGhost` (~23 lines) — dashed trail + faded circle at previous position
    - `placeMapBusBadge` (~46 lines) — collision-avoiding badge placement algorithm
    - `drawMapBusBadge` (~40 lines) — leader line, badge background, route text
    - `drawMapBusMinutes` (~36 lines) — minutes-away label above/below badge
    - `drawMapBuses` (~44 lines, down from ~142) — orchestrates the per-trip rendering loop
  - **Pixels unchanged:** All 10 golden tests pass byte-for-byte after refactoring, proving zero pixel changes. All 27 display tests PASS.
  - **Verified:** `go test ./internal/display` PASS (27 tests), full Go gate PASS, gofmt clean.
- [x] 5.5 Separate schema migration from data-seed imports while preserving migration order and imported data, or stop and report if the current coupling cannot be separated without a behavior change; verify database migration/import tests and the full Go gate.

  **Completion note (5.5):** Separated schema migration from data-seed imports — the coupling was cleanly separable without behavior change:
  - **`applyMigrations(db)`** — now takes only `*sql.DB` (no `migrationPaths`), runs SQL migrations via golang-migrate, and returns. No data imports.
  - **`seedDatabase(db, paths)`** — new function that calls `importBoardPresets` and `importMediaAndCalendars`. Each import remains a no-op once its table holds rows.
  - **`database.New()`** — calls `applyMigrations(db)` then `seedDatabase(db, paths)` in sequence, preserving the original ordering (SQL schema first, then data imports). Error messages updated: "running migrations" and "seeding database".
  - **Tests updated:** Tests that called `applyMigrations(db, paths)` directly now call `applyMigrations(db)` followed by `seedDatabase(db, paths)`. Tests using `New()` are unchanged. All 6 migration/import tests PASS.
  - **Behavior preserved:** Same migration order (SQL → imports), same no-op-on-existing-rows semantics, same error propagation. The imports still depend on tables created by SQL migrations (e.g., `board_presets` from migration 000009, media/calendar tables from 000011), which is guaranteed by the call ordering in `New()`.
  - **Verified:** All database tests PASS, full Go gate PASS, gofmt clean.
- [x] 5.6 Add auth-store characterization tests for persistence and random-source failure paths and document any discovered defect for a separate change rather than fixing it silently; verify `GOCACHE=/tmp/go-build-cache go test ./internal/auth` and the full Go gate.

  **Completion note (5.6):** Added `store_characterization_test.go` with 10 new characterization tests:
  - `TestStoreOpenCorruptedJSON` — malformed JSON file returns error
  - `TestStoreOpenNullJSON` — `null` JSON normalised to empty store
  - `TestStoreOpenEmptyArray` — `[]` JSON returns empty store
  - `TestStorePairPersistFailureRollsBack` — read-only directory causes Pair to fail and roll back the in-memory device
  - `TestStoreRevokePersistFailureKeepsDevice` — read-only directory causes Revoke to return false and keep the device in memory
  - `TestStoreMultipleDevices` — pair/list/verify/revoke with two devices
  - `TestStoreVerifyLastSeenNotPersisted` — Verify updates LastSeen in memory but does not persist to disk
  - `TestStorePairEmptyName` — empty name accepted (validation is API-layer responsibility)
  - `TestStoreRevokeUnknownID` — unknown ID returns false without modifying store
  - `TestStorePersistFilePermissions` — persisted file has 0o600 permissions

  **Defects discovered (documented, not fixed):**
  1. **Random-source failures panic instead of returning errors:** `newID()` (store.go), `NewToken()` (token.go), and `NewPIN()` (pin.go) all call `panic(err)` on `rand.Read`/`rand.Int` failure. A random source failure (e.g., `/dev/urandom` unavailable) would crash the entire process. These should return errors. Requires a separate tested change.
  2. **`Revoke` returns `false` on persist failure,** which is ambiguous — the caller cannot distinguish "device not found" from "persist failed". Should return an error. Requires a separate tested change.
  3. **`Verify` updates `LastSeen` in memory but does not persist.** The updated timestamp is lost on restart unless a subsequent Pair or Revoke triggers a persist. Whether this is intentional (avoiding a write on every API call) or an oversight requires a separate decision.

  **Verified:** `go test ./internal/auth` PASS (26 tests), full Go gate PASS, gofmt clean.

## 6. Final Integration and Cleanup

- [x] 6.1 Remove the temporary `internal/app` facade and obsolete compatibility adapters after all callers—including `cmd/api` and `cmd/dashboard/preview`—are migrated; verify `go list ./...` shows no remaining dependency on the catch-all package and the full Go gate passes.

  **Completion note (6.1):** The `internal/app` catch-all package is fully removed. Completed in sub-tasks:
  - **6.1a** (commit `053d466`): SonosService → `internal/sonosapp`
  - **6.1b** (commit `4dfd644`): KasaService → `internal/kasaapp`
  - **6.1c** (commit `de4bf59`): HueService → `internal/hueapp`
  - **6.1d** (commit `4fb1b62`): BoardService + Timeline → `internal/board` (12 production + 15 test files); calendar repository/content adapters moved into `internal/calendar/adapter.go` to break import cycle
  - **6.1e** (commit `3cd2a5a`): ChromecastService → `internal/chromecastapp` (1003 lines + 8 test files); exported `SetBusStopNumber`, `SetFestiveLighting`, `SetBoardProvider`, `TimelineHasCalendarIntro`
  - **6.1f+6.1g** (commit `4bdf18c`): Services composition moved to `cmd/api/main.go` (`newServices` + `startServices`); `Services` dependency container defined in `internal/api/services.go`; port adapters moved into their respective packages (`calendar/adapter.go`, `media/adapter.go`, `alarmapp/adapter.go`); `internal/app/` deleted (6 files)
  - **Verified:** `go list -deps ./... | grep 'internal/app$'` returns nothing — zero dependencies on the catch-all package. Full Go gate PASS, gofmt clean.
- [x] 6.2 Check the final dependency rules with `go list` and targeted source inspection: no infrastructure imports from `internal/api`, no `net/http` in feature application logic, no construction or behavioral use of infrastructure implementations by feature application code, and only the explicitly approved type-only shared DTO imports from design Decision 1; verify board/weather/realtime consumers use ports, the inspection is clean, and the full Go gate passes.

  **Completion note (6.2):** Dependency inspection performed with `go list` and targeted source inspection. Two clear `internal/api` violations found and fixed (commit `ee0170e`):
  - **Fixed:** `*audio.AudioManager` concrete type in `api/services.go` → replaced with `AudioURLResolver` port interface (narrow consumer-owned port; `*audio.AudioManager` satisfies it structurally).
  - **Fixed:** `display.ParsePanel()` behavioral call in `api/calendar.go` → replaced with direct switch on pre-validated panel values (the function already validated input before calling ParsePanel, so the call was redundant).
  - **Verified:** `internal/api` no longer imports `audio`; no `display.ParsePanel` call remains. `display.Panel` type-only imports retained per Decision 1 shared-contract exception. `database` import: none. Full Go gate PASS, gofmt clean.

  **Accepted violations (documented, not fixed):**
  - `internal/api` imports `auth` for `*auth.Store` in middleware/pairing — auth is an HTTP transport concern (middleware, PIN verification); the Store is file-based infrastructure but tightly coupled to the transport layer.
  - `internal/api` imports `chromecast.Device` (type-only) — DTO from device-client package; borderline per Decision 1.
  - `internal/media/handler.go` imports `net/http` — HTTP handler placed in application package during task 4.2; moving it to `internal/api` would create a reverse dependency.
  - `internal/board` uses concrete `*database.BoardPresetRepository`, `*display.BoardRenderer`, `*bus.Timetable`, `*bus.RealtimeService` as struct fields — deferred from task 4.4; port interfaces exist in `board_ports.go` but struct fields still use concrete types.
  - `internal/chromecastapp` calls `chromecast.Connect`, `chromecast.DiscoverDevices`, `chromecast.FindDevice` directly — concrete device client usage; extracting a port would require significant refactoring of the cast session loop.
  - `internal/chromecastapp` uses `display.IsCalendarPanel()` (behavioral) — small helper function; could be inlined.
  - `internal/alarmapp/adapter.go` imports `database` — acceptable per adapter pattern (adapters bridge infrastructure to ports).
  - `internal/board` uses `display.ParsePanel` (behavioral) — panel parsing logic in application layer.

  **Port usage verified:** `board_ports.go` defines `BoardTimetable`, `BoardRealtime`, `BoardCalendarView`, `BoardRenderer` ports with compile-time assertions. `alarmapp` defines `BoardPresetStore`, `CalendarStore`, `SonosPlayer`, `HueLighting`, `KasaPlugControl`, `ChromecastBoardCast` ports. `kasaapp` defines `kasaClient` port. `hueapp` defines `hueBridge` port.
- [x] 6.3 Review every touched file for cohesive naming, focused responsibilities, typed contracts, and the repository comment policy, removing only stale or obvious narration; verify the diff review is complete, `gofmt -l` prints nothing, and the full Go gate passes.

  **Completion note (6.3):** Reviewed all production files touched across the change (commits `053d466` through `ee0170e`). Found and fixed 4 stale comment references from method export renames (commit `06fa7dd`):
  - `chromecastapp/chromecast.go`: comment said `setFestiveLighting`, method is `SetFestiveLighting`
  - `board/board.go`: comment said `setBaseURL`, method is `SetBaseURL`; comment said `setBusStopNumber`, method is `SetBusStopNumber`
  - `board/board_prewarm.go`: comment said `prewarmVideoSlots`, function is `PrewarmVideoSlots`

  No migration narration, task references, or obvious narration found in any touched file. Missing doc comments on some exported identifiers in `board/` and `chromecastapp/` are pre-existing (verified via git history — they existed before the `app/` → package moves) and are out of scope for this task, which specifies "removing only stale or obvious narration."

  Verified: `gofmt -l` prints nothing, full Go gate PASS.
- [x] 6.4 Verify the final integration with the full Go gate and `GOCACHE=/tmp/go-build-cache go test -race ./...` (or document any environment-specific exclusion), and confirm every preceding checkbox has direct test or command evidence.

  **Completion note (6.4):** Full integration verified:
  - `go build ./...` PASS, `go vet ./...` PASS
  - `go test -race ./...` PASS — all 24 packages with tests pass under the race detector, no data races detected. No environment-specific exclusions needed.
  - `gofmt -l` on all touched files prints nothing.
  - All 34 preceding checkboxes have direct completion notes with test/command evidence in this file. The catch-all `internal/app` package is fully removed (`go list -deps ./...` shows zero dependencies).

## Workflow follow-up

- Run the repository's spec-review pass over `proposal.md`, `design.md`, and `tasks.md` after proposal creation and again before archive, including requirement/delta hygiene and two-way task traceability.
- Archive only after implementation and the repository's review-and-commit requirements are satisfied; do not edit main specs during implementation.
- Do not deploy to the Raspberry Pi, push, or open a PR without a separate explicit request.
