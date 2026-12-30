# Design

## Context

See `proposal.md` for the motivation and scope. The current implementation has a few constraints that shape the approach:

- Non-command server code is already under `server/internal`. `internal` is a Go import-visibility boundary, not a layering mechanism; moving files into it would not improve cohesion or dependency direction.
- `cmd/api/main.go` and `cmd/dashboard/preview/main.go` contain substantial composition wiring, while `app.NewServices` also constructs, initializes, and connects much of the system. The preview command directly constructs app board/calendar services, so facade removal must include both callers. `app.Services` exposes concrete services and repositories and is mutated through setters after construction.
- `internal/api` imports `app` as well as concrete database, display, alarm, and device packages. Some use-case logic lives in handlers. `internal/app` also contains HTTP handlers for board and media serving.
- The largest production packages are `app` (about 9.8k lines), `display` and `database` (about 2.9k each), and `bus` (about 2.9k). Line count is a diagnostic, not a target to optimize by itself.
- Existing OpenSpec capabilities and the current Go tests describe behavior that must remain stable. The mobile app consumes existing JSON field names, status codes, and error messages, including endpoint-specific behavior that may look inconsistent.
- `server/third_party/` is a vendored, locally patched dependency and is excluded. Go commands use the repository-required separate `GOCACHE`.

## Goals / Non-Goals

**Goals:**

- Establish a feature-oriented modular monolith with explicit dependency direction and cohesive packages.
- Make HTTP transport replaceable and testable without constructing the whole application.
- Put use-case orchestration and business rules in application/domain code rather than handlers or repositories.
- Add test seams and characterization coverage before moving scheduling, persistence, device, parsing, or rendering behavior.
- Make construction and lifecycle explicit, with narrow ports at external I/O and persistence boundaries.
- Improve readability through typed contracts, focused files, consistent error translation, and restrained comments.
- Land each phase independently so it can be reviewed, tested, and reverted.

**Non-Goals:**

- No microservices, public Go package API, or move of the majority of code out of `internal`.
- No big-bang rewrite, arbitrary file-size quota, or interface for every concrete type.
- No intentional HTTP, JSON, persistence, scheduling, or device behavior change in this proposal.
- No silent bug fixes. A discovered defect is reported and handled as a separately tested change.
- No replacement of the bus wire formats, SQLite driver, vendored Chromecast library, or logging stack without a separate justified proposal.
- No coverage percentage pursued without tests that exercise meaningful behavior.

## Decisions

### 1. Keep `internal`; organize by feature and dependency direction

Use a modular monolith with the following responsibilities:

| Area | Responsibility | Allowed dependencies |
| --- | --- | --- |
| `cmd/*` | Composition roots, configuration loading, construction, startup, and shutdown | Imports transport, application, and infrastructure implementations; contains no business rules |
| `internal/api` | Routes, middleware, HTTP DTOs, decoding, response projection, and error-to-HTTP translation | Imports feature application packages and neutral domain types; must not import `database`, `display`, or concrete device clients |
| Feature application packages | Use cases, validation, orchestration, and consumer-defined ports for storage and external systems | Import neutral domain/shared DTO types and consumer-defined ports; must not import `net/http` or construct/call infrastructure implementations; type-only exceptions must be explicit |
| Domain/model packages | Stable types and pure business rules shared by features | No transport or infrastructure behavior; type-only shared contracts are allowed only as documented below |
| Infrastructure packages | SQLite repositories, renderers, device clients, bus codecs, weather clients, and other external adapters | Implement application ports and import the domain types they need; shared DTOs may remain here, but feature application logic must not consume their implementations directly; no HTTP route registration or use-case orchestration |
| `internal/scheduler` | Scheduling policy and firing engine with injected clock and executor port | Depends on alarm domain abstractions, not the composition root or HTTP transport |

The initial feature boundaries are alarms, boards/timelines, calendars, media, and device-facing use cases. Existing focused packages such as `alarm`, `sonos`, `hue`, `kasa`, and `chromecast` are retained where they already have a coherent responsibility; new packages are introduced only when extraction gives a clear owner. The app-level weather adapter belongs in `internal/weather`, which already owns the forecast types used by `display`; the realtime snapshot/enrichment adapter belongs in `internal/bus`, which already owns its data types. Atomic file replacement belongs in a focused `internal/fsutil` package shared by storage, auth, board, and device adapters. These owners avoid reverse imports and prevent small helpers from being left behind when the facade is removed. Avoid a new catch-all `common`, `util`, or permanent `app` package.

**Shared-contract exception:** `display` panel/view DTOs, `weather` forecast/condition DTOs, and `bus` departure/realtime/timetable DTOs may be imported for types only. Their clients, renderers, repositories, and realtime snapshot/enrichment implementation are not neutral contracts: consumers define ports and composition roots inject the adapters. If a shared type cannot be separated without a cycle, record the type-only dependency in the final review rather than creating a broad model/util package. Task 6.2 checks actual usage as well as import paths.

`internal/app` may remain temporarily as a facade while callers are migrated. Its removal is an explicit final-phase task, not an accidental end state.

**Alternatives considered:** a purely technical layered layout would keep the current large packages and encourage cross-feature coupling; public packages would expose implementation details unnecessarily; microservices would add deployment and network complexity without addressing the current problem.

### 2. Inject dependencies and separate construction from lifecycle

Constructors receive the repositories, clients, clocks, renderers, and executors they need. Define interfaces at the consumer side for external I/O, persistence, time, and scheduling execution. Pure functions and small domain types remain concrete.

Replace mutable post-construction setters and `init*` sequences with explicit construction phases where practical:

1. Construct pure/domain objects and adapters.
2. Wire dependencies through constructors.
3. Start network discovery, restoration, schedulers, and prewarmers through an explicit lifecycle method.
4. Close resources in reverse order during shutdown.

Optional integrations need an explicit disabled/unavailable state and status behavior; nil pointers must not become implicit business logic. During migration, a facade or adapter may preserve the old `app.Services` shape, but new code must not add more mutable wiring to it.

**Alternatives considered:** retaining the service locator minimizes immediate diff size but preserves the testability and initialization-order problems; global singletons would make isolation worse; comprehensive generic dependency-injection framework adoption is unnecessary for this codebase.

### 3. Make transport contracts typed without changing the wire contract

Move request and response shapes into named transport DTOs and application result types. Replace `map[string]any` at application/transport boundaries where a fixed schema exists, and remove runtime type assertions on values such as video render state. Keep maps only for genuinely open-ended data.

Application services return typed results and sentinel or typed errors. The transport layer owns HTTP status and body translation. Centralize duplicated mapping mechanics, but preserve each existing endpoint's current status and message until a separate behavior change specifies otherwise; in particular, do not globally normalize the current alarm, calendar, media, and device error responses.

Move `BoardService.Handler` out of the application package during transport extraction. Move `NewMediaHandler` only after its narrow media repository port exists, so the transport adapter never needs a concrete database import. API tests should construct handlers with small fakes rather than literals of the full concrete `app.Services` struct.

**Alternatives considered:** retaining anonymous maps reduces initial editing but leaves rename and type errors until runtime; a single global error mapper that changes all statuses would be simpler but would violate the compatibility constraint.

### 4. Build the safety net before restructuring

Use the existing suites as the first characterization layer, then add tests at the lowest level that captures the behavior:

- HTTP contract tests for routes, JSON, status codes, authentication, and error bodies.
- Application tests with fake ports for orchestration and validation.
- SQLite integration tests for repository mappings and constraints.
- A fake clock and fake executor for scheduler due-window, overdue, and deduplication behavior.
- Injected HTTP transports/client interfaces for weather, Sonos, Hue, Chromecast, and basemap parsing and failure paths.
- Fuzz targets and round-trip/golden tests for bus protobuf and cache decoding before any codec refactor.
- Stable golden-image tests for display rendering before splitting rendering functions.

Run the full build, vet, and test suite at every phase boundary, with targeted race tests for concurrency changes. Record coverage for touched packages and require meaningful tests for new or moved logic rather than an arbitrary universal threshold.

**Alternatives considered:** refactoring first and adding tests afterward would put the highest-risk code at risk; relying only on coverage percentages would miss contract and timing regressions.

### 5. Reduce infrastructure risk with small, reversible refactors

Prioritize the following in order of defect risk, not aesthetic preference:

1. Replace the alarm repository's repeated positional column/argument mapping with a single verified mapping strategy. Prefer a standard-library or existing-project approach; introduce a generator such as sqlc only if its generated-code and dependency costs are explicitly approved. Keep SQL semantics and migration behavior unchanged.
2. Characterize and then deduplicate scheduler firing paths without changing occurrence, grace-period, or deduplication semantics.
3. Add fuzz and round-trip protection to bus parsers before considering any format replacement.
4. Split large display functions by rendering responsibility only after golden tests exist.
5. Separate schema migration from data seeding and address auth-store inconsistencies only through explicitly scoped tasks; do not hide behavior fixes inside structural edits.

### 6. Treat comments as maintenance, not narration

Follow the repository policy in every touched file: doc comments for exported identifiers and comments for non-obvious protocol, hardware, concurrency, or compatibility decisions. Remove stale or obvious narration when moving code, but do not conduct a repository-wide comment-only cleanup. Names, small functions, and typed contracts should carry information that comments currently repeat.

## Risks / Trade-offs

- [A multi-phase restructure can still regress behavior] → Add characterization tests before each move, keep phases small, and require the full build/vet/test gate plus targeted race tests.
- [A temporary `app` facade can become permanent] → Restrict it to compatibility wiring, track its callers, and include an explicit removal/dependency-check task.
- [Too many ports can make simple code harder to follow] → Define interfaces only at external I/O, persistence, time, and execution boundaries; keep pure domain code concrete.
- [Shared DTOs remain in packages that also contain adapters] → Permit only the named type-only contracts in Decision 1, inspect actual usage in task 6.2, and split out a neutral model package only when ownership or cycles require it.
- [Typed DTOs can accidentally alter JSON] → Use contract tests that compare field names, omission behavior, status codes, and error bodies before and after extraction.
- [Centralizing errors can change mobile-app behavior] → Encode the existing endpoint-specific mapping in tests first; change it only in a separate behavior proposal.
- [Constructor/lifecycle cleanup can expose initialization-order assumptions] → Preserve current startup failure and disabled-service behavior with characterization tests and explicit availability states.
- [Golden images and timing tests can be flaky] → Fix clocks, locations, fonts, inputs, and environment; use targeted retries only for genuinely external integration tests, not to hide deterministic failures.
- [A new generator or library adds operational cost] → Require an explicit design justification and keep the existing dependency set unless approved.
- [Refactoring reveals a real defect] → Stop that portion, report the behavior discrepancy, and create a separate tested change as required by `AGENTS.md`.

## Migration Plan

1. **Baseline and guardrails:** record package/dependency and coverage baselines; run `GOCACHE=/tmp/go-build-cache go build ./...`, `go vet ./...`, and `go test ./...` from `server/`; map affected existing spec requirements to contract tests or explicit manual checks and add coverage for any behavior not already protected.
2. **Seams and characterization:** inject clocks and external clients, add scheduler/device/parser/repository tests, and make no intentional structural or behavior changes.
3. **Transport extraction:** introduce typed DTOs and fakeable handler dependencies, centralize existing error translation, and move the board HTTP handler out of `app` behind compatibility wiring. Defer the media handler until its port exists.
4. **Feature extraction:** migrate calendar, media, and alarm use cases first, then board/timeline/video and device-facing services. Introduce consumer-owned ports, move the media handler once its port is ready, assign the weather/realtime/atomic-file helpers to their named owners, and update both `cmd/api` and `cmd/dashboard/preview` composition wiring incrementally.
5. **Infrastructure hardening:** perform the repository, scheduler, bus, and display refactors in separate reviewed steps after their safety nets are present.
6. **Final cleanup:** remove the temporary facade and obsolete adapters, verify the dependency rules and comment policy, run formatting/build/vet/full tests and targeted race tests, then review the complete diff before any deployment.

Each phase must be independently revertible. Compatibility facades and adapters provide the rollback path during caller migration; no data migration is planned. Deployment to the Raspberry Pi remains a separate action after the complete change is reviewed and verified.
