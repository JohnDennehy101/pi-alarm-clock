# Design

## Context

The board timeline endpoints manage a list of named views with content,
their order, an intro string, and named presets of the whole timeline.
The calendar endpoints manage per-date entries, advent assignments
(per-date, leading up to Christmas), the image configuration, and a
seasonal video render whose progress is polled from its status
endpoint. The devices endpoints list paired devices (id, name) and
revoke one; the app itself authenticates with a device token from the
pairing flow, and a revoked token fails auth. The app's settings screen
exists at `lib/features/settings/`.

## Goals / Non-Goals

**Goals:**

- Board timeline editing and preset management from the app.
- Calendar day browsing, entry and advent management, image config, and
  video render with progress.
- Paired-device list and revoke in settings.

**Non-Goals:**

- The video renderer itself, image uploads beyond the config the
  endpoint accepts, or any server change.
- Alarm and services control — the two earlier changes.

## Decisions

**1. Two new feature modules, one tab each.** `lib/features/board/` and
`lib/features/calendar/` follow the app's established feature layout
and each get a navigation tab; device management slots into the existing
settings screen rather than a new module.

**2. Video render is poll-based.** The render endpoint starts the job
and returns; the app polls the status endpoint while the calendar
screen is visible and stops when the screen is not — the render itself
runs server-side and is unaffected by the app leaving. Restarting the
app mid-render resumes showing the status.

**3. Revoke-your-own-device is allowed but confirmed.** Revoking the
device the app runs on is valid (a stolen-phone case); the app confirms
the action, and the next 401 from the server routes to the pairing gate,
which the startup flow already handles.

**4. Edits are acknowledge-based**, matching the services change: view
content, intro, entries, and assignments send and settle to the
server's acknowledged response.

## Risks / Trade-offs

- [Two more tabs crowd the navigation] → The tab count reaches five;
  acceptable on phone widths, revisit with a "more" grouping if testing
  feels cramped.
- [Video render takes minutes and the app is backgrounded] → The render
  is server-side and resumable from status; the app never blocks on it.

## Migration Plan

App-side only; additive screens, tabs, and a settings section. Rollback
is reverting the app.

## Open Questions

- The exact image config payload shape (`PUT /api/v1/calendar/config/
  images`) — the implementation task confirms from the handler before
  building the form.
