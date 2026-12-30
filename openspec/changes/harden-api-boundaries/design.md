# Design: harden-api-boundaries

## Decisions

### 1. Consumer-owned ports in the transport layer

`internal/api` defines narrow port interfaces for each service the handlers consume. The ports live beside the handlers that use them (consumer-owned, per the existing project convention). `cmd/api` constructs concrete implementations and injects them through the `Services` struct.

```go
// internal/api/services.go
type Services struct {
    Sonos      SonosPlayer       // port, not *sonosapp.SonosService
    Hue        HueLighting       // port, not *hueapp.HueService
    Chromecast ChromecastCaster  // port, not *chromecastapp.ChromecastService
    // ...
}
```

Each port contains only the methods the API handlers actually call. Compile-time assertions in `cmd/api` verify the concrete types satisfy the ports.

**Alternatives considered:** keeping concrete types and adding more seam fields (rejected — doesn't scale past the two seams that exist today); a generic service locator (rejected — hides dependencies).

### 2. Typed response DTOs preserve the wire format

Every `map[string]any` response body becomes a named struct with JSON tags. The JSON field names, nesting, and omission behavior must be byte-for-byte identical. Existing contract tests verify this — they must pass unchanged.

```go
// Before:
writeJSON(w, http.StatusOK, map[string]any{"alarms": alarms})

// After:
type listAlarmsResponse struct {
    Alarms []alarm.Alarm `json:"alarms"`
}
writeJSON(w, http.StatusOK, listAlarmsResponse{Alarms: alarms})
```

**Alternatives considered:** code-generated DTOs (rejected — adds a generator dependency); leaving maps for open-ended responses (accepted only where the schema is genuinely open-ended, e.g., error detail fields).

### 3. Transport DTOs are separate from domain types

Request bodies decode into transport-layer DTOs, not domain types. The handler maps the transport DTO to the domain type before calling the service. This decouples the JSON contract from the domain model.

```go
// Before:
var req alarm.Alarm  // domain type as transport DTO
decodeBody(w, r, &req)

// After:
var req createAlarmRequest  // transport DTO
decodeBody(w, r, &req)
al := req.toDomain()
```

Transport DTOs may embed or alias domain types where the shapes are identical, but the transport layer owns the JSON tags.

**Alternatives considered:** keeping domain types as DTOs (rejected — couples wire format to domain model); a shared DTO package (rejected — transport and domain have different change drivers).

### 4. All errors through writeMappedError

Every handler uses the `writeMappedError` helper (from the previous change's task 3.3). Sentinel errors map to specific status codes and clean messages. Unknown errors return a generic client message; the full error is logged server-side.

```go
// Before:
writeError(w, http.StatusInternalServerError, err.Error())  // leaks internals

// After:
writeMappedError(w, err, []errorMapping{
    {err: alarm.ErrNotFound, status: http.StatusNotFound, message: "alarm not found"},
}, http.StatusInternalServerError, "internal error")
```

The fallback message for unknown errors changes from `err.Error()` to a generic string. This is a deliberate, minor behavior change — internal error details should not reach clients. Existing tests that assert on specific error body text for non-sentinel errors will need updating.

**Alternatives considered:** keeping `err.Error()` for backward compatibility (rejected — information leakage is a real concern); logging-and-returning-nothing (rejected — clients need some signal).

### 5. Media HTTP handler moves to internal/api

`media.NewHandler` and `resolveMediaPath` move from `internal/media/handler.go` to `internal/api/media_handler.go`. The `media` package retains only the `Service`, `Repository` port, `Item` type, and sentinel errors. `cmd/api` wires the handler into the media server mux.

**Alternatives considered:** leaving the handler in `media` (rejected — application package importing `net/http` inverts the dependency direction); a separate `mediatransport` package (rejected — unnecessary indirection for one handler).

### 6. Chromecast and board infrastructure ports

`chromecastapp` defines a `deviceDialer` port covering `Connect`, `DiscoverDevices`, and `FindDevice`. The production implementation delegates to the `chromecast` adapter package. Tests inject a fake dialer.

`board` replaces concrete struct fields with the port interfaces already defined in `board_ports.go` (`BoardTimetable`, `BoardRealtime`, `BoardRenderer`). The `presets` field gets a `BoardPresetStore` port. `display.ParsePanel` calls in `board` are replaced with local parsing or moved to a shared domain package.

These were documented as accepted violations in the previous change's task 6.2; this change addresses them.

**Alternatives considered:** leaving as accepted violations (rejected — they block fake-based testing of cast and board logic); moving all DTOs to a neutral model package (deferred — only done if cycles force it).

## Migration Plan

1. **Typed response DTOs** — mechanical, low-risk. Existing contract tests verify wire compatibility.
2. **Consistent error mapping** — changes unknown-error response bodies from `err.Error()` to generic messages. Update affected test assertions.
3. **Media handler move** — file move + import updates. No behavior change.
4. **Port interfaces for API services** — largest change. Define ports, update `Services` struct, update `cmd/api` wiring, rewrite API tests with fakes.
5. **Transport/domain DTO separation** — follows from port work; handlers already touch fewer types once ports are in place.
6. **Chromecast and board infrastructure ports** — most invasive; done last with full characterization tests in place.

Each step is independently buildable and revertible. The full Go gate (`build && vet && test`) plus `go test -race ./...` is the exit criterion for every step.
