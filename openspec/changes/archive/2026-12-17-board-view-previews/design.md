# Design

## Context

See proposal.md for motivation. The pieces already in place:

- The media server (`server/internal/display/http.go`) serves
  `GET /display/board.png?panel=<panel>` — a live render of any
  single panel, mapping every view in the catalog: `weather`,
  `schedule`, `bus-map`, `progress`, and the four `calendar.*`
  panels (`ParsePanel`).
- The server knows its externally reachable media URL and already
  hands such URLs to clients (`services.go` `initBoardURL`, and the
  video render's `url` built from `baseURL` in
  `calendar_api.go`).
- The board timeline settings response already lists
  `availableViews`; the preset builder groups and offers them.

## Goals / Non-Goals

**Goals:**

- Every view the builder offers is visually identifiable before it
  is composed.
- No new render path: previews reuse the single-panel endpoint
  as-is.

**Non-Goals:**

- Static/canned thumbnails — previews are live renders.
- Changing what the panels render, the view catalog, or preset
  composition semantics.
- Previews on the board window's preset list tiles (a candidate
  later follow-up).

## Decisions

### 1. The settings response carries per-view preview URLs

The board timeline settings response gains a `viewPreviews` map from
each `availableViews` entry to its preview URL. The server builds
them by mapping the view name to the render endpoint's panel
parameter (`bus.schedule` → `schedule`, `bus.map` → `bus-map`,
`bus.progress` → `progress`, `calendar.*` and `weather` pass
through) and prefixing its known media base URL — the same ownership
pattern as the video render URL. `availableViews` stays unchanged,
so existing clients are unaffected.

Alternative considered: the app constructs preview URLs from a media
base URL field. Rejected — the app would then own the view-name →
panel mapping, duplicating server knowledge; and the app today never
talks to the media server directly, so the server handing complete
URLs keeps it that way.

Alternative considered: an API endpoint returning PNG bytes per
view. Rejected — it would bypass the existing media server, add
payload size through the authenticated API, and discard an endpoint
that exists precisely for this render.

### 2. The builder renders previews as plain network images

Each offered view tile (and composed segment) shows an
`Image.network` of its preview URL with the existing grouped layout
retained; load failure falls back to a neutral placeholder (icon +
name) via the image widget's error builder. Previews refetch on each
builder open; the render endpoint is `no-store` by design, matching
its live-data purpose.

### 3. Cleartext fetch to the media server

The media server is plain HTTP on the LAN (the board URL the server
hands to Chromecasts is `http://<ip>:<mediaPort>/...`). Fetching it
from the app is the app's first direct media-server call. Android
needs a cleartext-traffic allowance scoped to local network
addresses (network security config rather than a blanket
`usesCleartextTraffic`); iOS allows it by default for plain HTTP on
LAN. If the deployed media URL is ever HTTPS, nothing in the client
changes.

## Risks / Trade-offs

- [Preview depends on upstream data] `bus.*` previews need the bus
  API configured, weather needs weather configured → the placeholder
  degradation covers it, and the view remains composable regardless.
- [Render cost on builder open] Nine live panels at once, some
  hitting upstream APIs (the map panel) → previews fetch lazily as
  tiles become visible and the failure path is silent, keeping the
  builder responsive; if it proves heavy, add server-side caching
  later without contract change.
- [Previews reveal live data] A preview shows real current content
  (calendar reveal included) → this is the point of a preview; the
  same data is already served unauthenticated on the media port
  today.

## Migration Plan

Additive: a new response field, no storage, no breaking endpoint
change. Server and app deploy in either order — until the app
update lands, the field is ignored; until the server update lands,
the builder keeps its current name-only tiles (a missing preview is
treated as the placeholder case).

## Open Questions

- Preview aspect and sizing inside the existing tile layout (crop vs
  letterbox) — picked during implementation.
- Whether the composed segment list reuses the same preview fetch or
  shares one cached image per view per builder session — resolved in
  the implementation task.
