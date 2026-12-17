# Proposal

## Why

The preset builder offers views by name only: picking between
`bus.progress`, `calendar.grid`, or `calendar.reveal` means guessing
what each renders. The server already renders any single panel on
demand (`/display/board.png?panel=...` on the media server), but the
builder never shows it, so composing a preset is blind trial and
error that only pays off on the live board.

## What Changes

- The board timeline settings response gains, for every offered
  view, a preview URL pointing at the server's existing single-panel
  render of that view.
- The preset builder shows each offered view with a preview of what
  that view renders, fetched from the server, alongside its add
  action. A view whose preview cannot render (for example a view
  whose upstream data is unconfigured) keeps its name and add action
  with a neutral placeholder instead of failing the builder.
- Previews are live renders of current data: the calendar views
  preview whatever the board's calendar source currently shows.

## Capabilities

### New Capabilities

### Modified Capabilities

- `board-management`: the preset builder requirement set gains the
  per-view preview behavior — every offered view shows a preview
  fetched from the server, degrading to a placeholder without
  blocking composition.

## Impact

- Server: the board timeline settings response (which already lists
  the available views) is extended with per-view preview URLs built
  from the server's known media base URL — the same pattern the
  video render URL already uses. No new rendering code: the
  existing single-panel render endpoint serves the previews.
- Mobile: the board models and API service parse the preview URLs;
  the preset builder's catalog (and composed list) render previews;
  the app gains its first direct fetch from the media server, which
  is plain HTTP on the LAN, so the app may need cleartext traffic
  allowance for local addresses.
- Ordering with `calendar-window-rework`: independent — this change
  ships before or after it. After it, the calendar view previews
  show the active calendar's content instead of the implicit advent
  one; nothing in this change needs to know which.
