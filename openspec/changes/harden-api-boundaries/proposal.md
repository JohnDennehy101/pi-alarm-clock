# Proposal: harden-api-boundaries

## Why

The `improve-server-code-quality` change decomposed the catch-all `internal/app` package into focused feature packages, but the API transport layer still has boundaries that make testing heavy and contracts implicit:

- `internal/api/Services` holds concrete service types (`*sonosapp.SonosService`, `*hueapp.HueService`, etc.), so API tests must construct real service instances rather than small fakes.
- Response bodies use `map[string]any` with string-literal field names — no compile-time checking of the wire contract, and typos compile silently.
- Handlers decode request bodies directly into domain types (`alarm.Alarm`), coupling the JSON wire format to the domain model.
- Several handlers write raw `err.Error()` to clients, leaking internal details (SQL errors, file paths, network addresses).
- `internal/media/handler.go` contains an HTTP handler inside an application package, inverting the dependency direction.
- `chromecastapp` calls `chromecast.Connect()`/`DiscoverDevices()`/`FindDevice()` directly, and `board` holds concrete `*database.BoardPresetRepository`, `*display.BoardRenderer`, `*bus.Timetable` — both documented as accepted violations in the previous change's task 6.2.

## What Changes

- Define consumer-owned port interfaces in `internal/api` for every service the handlers touch; `cmd/api` injects concrete implementations. API tests use small fakes for all handlers.
- Replace `map[string]any` response bodies with named typed DTOs across all endpoints, preserving the exact JSON wire format.
- Separate transport request DTOs from domain types; handlers decode into transport DTOs and map to domain types before calling services.
- Route every handler through the `writeMappedError` pattern; unknown errors return a generic client message with details logged server-side.
- Move the media HTTP handler from `internal/media` into `internal/api`.
- Define port interfaces for the chromecast dial/discover functions in `chromecastapp` and for board's repository/renderer/timetable dependencies.

This proposal does not intentionally change HTTP routes, JSON field names, status codes, persisted data, scheduling semantics, or device behavior. The JSON wire format must remain byte-for-byte compatible — verified by existing contract tests.

## Capabilities

### New Capabilities

None. This is a code-quality and testability change; it does not introduce new durable system behavior.

### Modified Capabilities

None. Existing specifications remain the behavioral baseline. The JSON wire format is a compatibility constraint verified by existing contract tests, not changed by this proposal.

## Impact

- Affected code: `server/internal/api`, `server/internal/media`, `server/internal/chromecastapp`, `server/internal/board`, `server/cmd/api`.
- Affected tests: existing API contract tests (must continue passing unchanged), plus new fake-based handler tests.
- External systems: the mobile app is a compatibility constraint — the JSON wire format must not change.
- Dependencies: standard library only; no new packages or generators.
- Excluded: `server/third_party/` and the vendored `go-chromecast`.
