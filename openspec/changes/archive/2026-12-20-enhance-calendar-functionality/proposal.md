# Proposal

## Why

The calendar window works but manages content blind and ties every
board calendar panel to one global calendar. Media references render
as bare filenames in the calendar builder, the media picker, and the
advent day view, so the user cannot tell images apart without
expanding them by hand. Every calendar offers the advent link
whether or not it is an advent calendar, and one designated "active"
calendar silently drives every alarm's board cast — there is no way
to give two alarms different calendars. The advent view's video
render is a single blind button: it renders today's reveal clip for
the global active calendar, never previews in the app, and exposes
none of the render targets the API can address.

## What Changes

- Media previews become visual and expandable everywhere they are
  picked or shown: the calendar builder's pool rows and library
  picker sheet show each image's thumbnail, and tapping a thumbnail
  anywhere in the calendar window (media library included) expands
  a full-size preview.
- Calendars carry an advent/standard type, chosen in the builder
  and shown in the list. The pushed per-date view (day browsing,
  entry pinning, the assignment ledger, the random generator, and
  the video render workbench) offers the day and entry tools for
  every calendar, while the ledger, random generator, and render
  workbench are offered for advent calendars, from the type the
  listing acknowledges.
- **BREAKING**: the single global active calendar is replaced by
  per-alarm calendar selection. Each alarm's chromecast board cast
  carries an optional calendar reference; the firing alarm's
  calendar is what the board's calendar panels render. The activate
  endpoint and the list's active flag are removed, and a calendar
  referenced by an alarm cannot be deleted (409 naming the
  alarms). The calendar list shows each calendar's alarm
  association — none, one named alarm, or multiple.
- The per-date view shows each day's image: the day section
  resolves the date's image — pinned entry, recorded assignment, or
  the deterministic draw the board would make, reported without
  being recorded — and the assignment ledger renders thumbnails,
  not filenames.
- The per-date view gains a random assignment generator behind an
  explicit button: the server proposes a random date-to-image
  mapping from the calendar's pool, the app previews the proposal
  distinguishing the dates it would change, and applying records
  the proposal on its covered dates while leaving every other
  recorded assignment untouched.
- The video render section becomes a render workbench: the user
  picks a panel (countdown or reveal) and a date and triggers the
  clip for the addressed calendar on demand; the render starts in
  the background with the status polled while it encodes —
  including a failure state, so a failed render shows inline
  instead of spinning — and once the status reports the clip
  ready it can be previewed in the app or cast to the paired
  Chromecast for a full-screen check, with neither offered before
  the clip is ready. The render API becomes calendar-scoped and
  asynchronous-start; workbench clips are isolated preview
  artifacts, recorded nowhere and never rendered by an alarm's
  board cast, which always encodes its own clip. The workbench
  also surfaces the alarm cast's own cached clip for the chosen
  panel and date while the 24-hour clip cache still holds it, so
  an alarm's morning render stays viewable and castable after the
  alarm has ended.
- The board preset builder gains a preview-calendar choice whose
  selection feeds the calendar view previews, restoring live
  calendar content in the builder after the active calendar's
  removal.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `calendar-management`: visual media previews (thumbnails plus
  expandable full-size preview) in the builder pool, the library
  picker, the day view, and the assignment ledger; the calendar
  type (advent/standard) carried through the builder, the list,
  and the API; the per-date view with the day and entry tools for
  every calendar and the ledger, random generator, and render
  workbench for advent calendars; the
  alarm-association display in the calendar list replacing the
  active-calendar selection; the day view's recorded-free
  would-draw answer; the random assignment proposal flow with
  covered-only apply; and the dynamic per-calendar video render
  workbench with transient, isolated preview clips, a failed
  status, and ready-gated in-app and Chromecast preview.
- `alarm-management`: the alarm editor gains a calendar picker for
  the board cast, and the alarm's stored settings carry the
  calendar reference the board renders during the alarm.
- `board-management`: the board's calendar panels render the firing
  alarm's calendar instead of a global active calendar; calendar
  view previews render against the builder's chosen preview
  calendar and their no-content state when none is chosen.
- `media-library`: tapping a library item's thumbnail expands a
  full-size preview of the image.

## Impact

- Server: a SQLite migration adds the alarms' calendar reference
  (RESTRICT-backed), adds the calendars' advent/standard type
  column, and drops the active-calendar settings row; the
  calendar list response drops the active flag and adds the type
  and the referencing alarms; the
  calendar delete gains a 409 naming referencing alarms; the alarm
  create/update validation accepts a calendar reference;
  `CalendarService` resolves day content against a per-request
  calendar, with a transient no-write draw serving the day view's
  would-draw answer and preview renders; the render/status video
  endpoints become calendar-scoped with the panel and date
  parameters, the render starts the encode in the background
  instead of holding the request, and the status gains failed and
  unavailable states; the video cache key includes the calendar and
  the resolved media, with workbench clips namespaced apart from
  cast clips; a clip cast endpoint serves a ready clip to the
  paired Chromecast, refusing while it is not ready; a
  random-assignment proposal endpoint returns an unsaved mapping.
- Mobile: thumbnails and the expandable preview across the calendar
  window; the alarm editor
  calendar picker; the calendar list reworked (alarm
  association, type badge, no activate action); the builder's
  required type selector; the pushed view offering the day and
  entry tools for every calendar and the full per-date toolset
  for advent calendars, with the day and ledger
  previews plus the random proposal flow; the render workbench with
  ready-gated in-app clip playback (adds a video player dependency)
  and a Chromecast cast action; and the preset builder's
  preview-calendar choice.
- Board: the panels' composition is unchanged; only the calendar
  source per cast changes. Presets are unaffected.
