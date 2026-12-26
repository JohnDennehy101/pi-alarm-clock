# Tasks

Run Go commands from `server/` with `GOCACHE=/tmp/go-build-cache`. The **full Go gate** means `GOCACHE=/tmp/go-build-cache go build ./... && GOCACHE=/tmp/go-build-cache go vet ./... && GOCACHE=/tmp/go-build-cache go test ./...`. For every task, also run `gofmt -l` on touched Go files and require no output. Every task that touches Go files applies the comment policy in design Decision 6; task 6.3 is the final backstop. Targeted verification below is additional to the full Go gate.

## 1. Baseline and Contract Guardrails

- [ ] 1.1 Capture the pre-change package dependency, file-size, and coverage baseline in the completion note for this task in `openspec/changes/improve-server-code-quality/tasks.md`, and run the full Go gate before editing; verify the commands exit successfully and the note records any pre-existing failures.
- [ ] 1.2 Add HTTP characterization tests for authentication/middleware, media and board serving, and route error bodies that are not already covered; verify with `GOCACHE=/tmp/go-build-cache go test ./internal/api` and the full Go gate.
- [ ] 1.3 Fill characterization gaps for transient versus recording calendar draws, detached video rendering and its 202/409 states, and disabled integrations; verify the targeted `internal/api` and `internal/app` tests plus the full Go gate without changing production behavior.
- [ ] 1.4 Map every affected requirement in `openspec/specs/`—especially alarm firing, alarm/board/calendar management, media, services, and device pairing—to an existing or new automated test, or to an explicitly documented manual hardware check in this task's completion note; verify no affected requirement is unmapped and the full Go gate passes.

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
