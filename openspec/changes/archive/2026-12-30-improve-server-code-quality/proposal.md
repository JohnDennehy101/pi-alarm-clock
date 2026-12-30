# Proposal

## Why

The server has grown into a 40k-line Go codebase where `internal/api` and `internal/app` combine transport, use cases, domain rules, infrastructure, and device lifecycle management. This makes changes harder to reason about and test, while several high-risk areas—alarm scheduling, persistence mapping, device clients, and wire-format parsing—do not yet have adequate regression protection.

## What Changes

- Establish characterization tests and narrow, injectable seams before moving behavior, prioritizing scheduler firing, device clients, HTTP clients, and repository boundaries.
- Make HTTP transport a thin adapter: typed request/response contracts, centralized error mapping, and no direct handler access to repositories, renderers, or device implementations.
- Split the `app` service locator into cohesive application services organized around alarms, boards, calendars, media, and devices, with explicit ports for storage and external systems.
- Move HTTP handlers currently living in `app` into the transport layer and keep `cmd/*` entry points as composition roots that wire implementations and control startup/shutdown.
- Reduce high-risk complexity in the alarm repository, scheduler, bus codecs, and display rendering through small, tested refactors rather than a big-bang rewrite.
- Apply the repository comment policy during touched-file work: document exported identifiers and non-obvious decisions, not obvious control flow or implementation history.
- Deliver the work in independently buildable phases with compatibility adapters where needed and the full Go build, vet, and test suite as the exit gate for every phase.

This proposal does not intentionally change HTTP routes, JSON contracts, persisted data, scheduling semantics, or device behavior. Any defect fix or externally visible behavior change discovered during the work requires its own explicitly tested change rather than being silently folded into the refactor.

## Capabilities

### New Capabilities

None. This is a pure code-quality and structure change; it does not introduce a new durable system behavior.

### Modified Capabilities

None. Existing specifications remain the behavioral baseline; affected requirements are mapped to executable characterization or explicitly documented manual checks in task 1.4 rather than changed by this proposal.

## Impact

- Affected code: `server/cmd`, `server/internal/api`, `server/internal/app`, and the storage, rendering, scheduling, bus, auth, and device-adapter packages under `server/internal`.
- Affected tests: existing API/application/repository suites plus new characterization, fuzz, and golden tests where they protect risky behavior.
- External systems: the mobile app, HTTPS/API and media endpoints, SQLite data, and physical devices are compatibility constraints, not intended migration targets.
- Dependencies: prefer standard-library and existing-project seams; any new generator, library, or tool requires explicit justification in the design.
- Excluded: `server/third_party/` and the vendored, locally patched `go-chromecast` implementation.
