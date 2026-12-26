# Tasks: harden-api-boundaries

Run Go commands from `server/` with `GOCACHE=/tmp/go-build-cache`. The **full Go gate** means `GOCACHE=/tmp/go-build-cache go build ./... && GOCACHE=/tmp/go-build-cache go vet ./... && GOCACHE=/tmp/go-build-cache go test ./...`. For every task, also run `gofmt -l` on touched Go files and require no output. Apply the repository comment policy (doc comments on exported identifiers, comments for non-obvious choices only, no narration).

## 1. Typed Response DTOs

- [x] 1.1 Replace `map[string]any` response bodies with named typed DTOs in all `internal/api` handlers (alarm, board, calendar, media, device, audio, kasa, chromecast, sonos, hue). Preserve exact JSON field names, nesting, and omission behavior. Verify existing API contract tests pass unchanged and the full Go gate passes.

  **Completion note (1.1):** Created `internal/api/dto.go` with ~30 named response DTOs. Converted all 24 `map[string]any`/`map[string]string`/`map[string]int` response bodies across 13 handler files. Updated `writeError` to use typed `errorResponse`. Removed duplicate type declarations from `calendar_test.go`. All existing contract tests pass unchanged — wire format verified byte-for-byte compatible. Commit `91456c4`.

## 2. Consistent Error Mapping

- [x] 2.1 Route every handler through `writeMappedError`. Replace raw `err.Error()` responses with mapped sentinel errors or a generic fallback message. Log full error details server-side. Update test assertions that depend on raw error text for non-sentinel errors. Verify the full Go gate passes.

  **Completion note (2.1):** Added `writeInternalError` helper (logs server-side, returns generic message). Modified `writeMappedError` so 500 fallbacks log server-side and return "internal error" instead of `err.Error()`. Replaced all direct `writeError(500, err.Error())` calls. 503 and 400 `err.Error()` calls retained — they convey client-facing device state and validation messages. All tests pass. Commit `b6c1f56`.

## 3. Move Media HTTP Handler

- [x] 3.1 Move `NewHandler` and `resolveMediaPath` from `internal/media/handler.go` to `internal/api/media_handler.go`. Update `cmd/api/main.go` wiring. `internal/media` must no longer import `net/http`. Verify media API tests and the full Go gate pass.

  **Completion note (3.1):** Moved handler and test to `internal/api` as `NewMediaHandler`. Added local `fakeMediaRepository` in the test. Updated `cmd/api/main.go` and `media_test.go` wiring. `internal/media` no longer imports `net/http`. All tests pass. Commit `01e69e8`.

## 4. Port Interfaces for API Services

- [x] 4.1 Define consumer-owned port interfaces in `internal/api/services.go` for every service the handlers call (Sonos, Hue, Kasa, Chromecast, Board, Calendar, Media, Alarm, Audio). Each port contains only the methods handlers actually use. Add compile-time assertions in `cmd/api` that concrete types satisfy the ports.

  **Completion note (4.1):** Defined 8 port interfaces in `internal/api/services.go`: `AlarmService`, `MediaLibrary`, `CalendarService`, `KasaController`, `SonosController`, `HueController`, `ChromecastController`, `BoardController`. Each contains only the methods API handlers call. `openhue.LightGet` accepted as type-only DTO dependency. Commit `e53825a`.

- [x] 4.2 Update the `Services` struct to use port interfaces instead of concrete types. Update `cmd/api/main.go` `newServices()` to inject concrete implementations through the ports.

  **Completion note (4.2):** `Services` struct now uses port interfaces for all fields except `Executor` (scheduler concern, not API handler concern). Restructured `cmd/api/main.go`: `newServices` works with concrete types for cross-wiring and lifecycle, then constructs `api.Services` with ports. `startServices` takes concrete type parameters. `newMediaHandler` takes `boardSvc` and `mediaSvc` directly. All existing tests pass — concrete types satisfy ports structurally. Commit `e53825a`.
- [ ] 4.3 Rewrite API test files to construct handlers with small fakes implementing the port interfaces, instead of real service instances. Remove the seam-field pattern from `deps.go` (ports make it redundant). Verify all API tests and the full Go gate pass.

## 5. Transport/Domain DTO Separation

- [ ] 5.1 Create transport request DTOs for endpoints that currently decode into domain types (alarm create/update, calendar create/update, board timeline settings, device connect). Handlers map transport DTOs to domain types before calling services. Preserve exact JSON wire format. Verify contract tests and the full Go gate pass.

## 6. Chromecast and Board Infrastructure Ports

- [ ] 6.1 Define a `deviceDialer` port in `chromecastapp` covering `Connect`, `DiscoverDevices`, and `FindDevice`. Production implementation delegates to the `chromecast` adapter. Update `ChromecastService` to use the port. Add fake-dialer tests for connect/discover/restore paths. Verify chromecastapp tests and the full Go gate pass.
- [ ] 6.2 Replace `board.BoardService` concrete struct fields (`*database.BoardPresetRepository`, `*display.BoardRenderer`, `*bus.Timetable`, `*bus.RealtimeService`) with the port interfaces from `board_ports.go`. Add a `BoardPresetStore` port for the presets field. Update `cmd/api` wiring. Verify board tests and the full Go gate pass.
- [ ] 6.3 Replace `display.ParsePanel` behavioral calls in `internal/board` with local parsing logic or move panel parsing to a neutral domain location. Replace `display.IsCalendarPanel` in `chromecastapp` with a local equivalent. Verify the full Go gate passes.

## 7. Final Verification

- [ ] 7.1 Run the full Go gate and `GOCACHE=/tmp/go-build-cache go test -race ./...`. Confirm all API contract tests pass unchanged (wire format compatibility). Confirm `gofmt -l` prints nothing on all touched files. Confirm `go list -deps` shows no new infrastructure imports in `internal/api` beyond the approved type-only DTO exceptions.

## Workflow follow-up

- Run the repository's spec-review pass over `proposal.md`, `design.md`, and `tasks.md` after proposal creation and again before archive.
- Archive only after implementation and the repository's review-and-commit requirements are satisfied; do not edit main specs during implementation.
- Do not deploy to the Raspberry Pi, push, or open a PR without a separate explicit request.
