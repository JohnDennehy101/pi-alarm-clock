# Design

## Context

The presentation layer has grown per-feature: three structurally
identical section-card widgets (`BoardSection`, `CalendarSection`,
`ServiceSection`), two different next-alarm cards, three different
error display conventions, and a pre-theme pairing/startup surface with
hardcoded colors. State handling is good and stays: controllers keep
the acknowledge-settle model (`isLoading` / load error / per-action
`actionError`), and screens render only server-acknowledged state.
GoRouter already runs a `StatefulShellRoute.indexedStack` with six
branches and a stateful form route.

## Goals / Non-Goals

Goals: one shared component vocabulary, a dark theme with zero new
dependencies, three bottom tabs with per-view state preserved, calmer
services and calendar screens, readable errors with recovery, friction
on destructive actions, and input/a11y minimums — all presentation
layer.

Non-goals: no controller or API-service behavior changes (one
exception, below: controllers store error objects instead of
pre-stringified text), no server changes, no new packages beyond
`dynamic_color`, no localization framework. The alarm stop control's
behavior is unchanged — one tap, per-service rows, partial-failure
reporting — but its presentation is redesigned as a firing takeover
(task 3.2); no undo for deletions (confirmation only).

## Decisions

### 1. Shared components in `lib/widgets/shared/`

- `SectionCard`: the one card shell (icon + title + optional trailing +
  child), replacing `BoardSection`, `CalendarSection`, and
  `ServiceSection`. Feature widgets keep their per-feature sections;
  only the shell is shared.
- `InlineError`: one error line with message, optional Retry, and a
  dismiss affordance, replacing the three current conventions
  (full-screen error state stays only for the alarms list).
- `NextAlarmCard`: one card, used by Home and Alarms.
- Alternative considered: keep per-feature shells and only fix the
  worst inconsistencies — rejected; the duplication is what drifts.

### 2. Theme: dynamic color with a seed fallback

The `dynamic_color` package's `DynamicColorBuilder` supplies the
platform's light and dark `ColorScheme` on Android 12+; when it reports
none, both modes fall back to `ColorScheme.fromSeed(0xFF456B85)`. No
`themeMode` override, so the system setting wins. Pairing, startup gate,
PIN input, and the certificate dialog are rewritten to `Theme.of(context)`
roles and `textTheme` styles only — no hardcoded colors anywhere. A
small spacing token set is not introduced; M3 roles plus existing
literal spacing are kept to limit diff size.

### 3. Navigation: three branches, nested manage shell

- Bottom bar: Home, Alarms, Manage — three `StatefulShellBranch`es.
- The Manage branch hosts a nested stateful shell (segmented control or
  an `IndexedStack` keyed by a `ManageTabController`) over the existing
  Services, Board, and Calendar screens, so each sub-view keeps its
  state; sub-views are not separate bottom tabs.
- Settings leaves the tab bar: an app-bar action pushes `/settings` as
  a plain route above the shell (same pattern as the alarm form).
- Routes: `/`, `/alarms` (+ existing form routes), `/manage/services`,
  `/manage/board`, `/manage/calendar`, `/settings`. Board/calendar
  widgets move under their existing feature packages unchanged.
- Alternative considered: merging Board and Calendar into one tab with
  Services kept separate — rejected; the user asked for three tabs.

### 4. Services: collapsible, single expansion

Each service section becomes an expandable card: collapsed shows the
status line; expanded shows controls. A `ServicesExpansionController`
(or simple state on `ServicesController`) enforces one-expanded-at-a-time
and preserves section state across collapse. The stop-all control stays
outside the sections.

### 5. Calendar: media subpage

Image configuration and video render move to a `/manage/calendar/media`
route (pushed page, like settings) reached from the calendar screen;
day browsing, entries, and advent assignments stay. The video polling
controller behavior is unchanged.

### 6. Home: clock-first layout and firing takeover

- The home screen is rebuilt around the time: a `displayLarge`-scale
  live clock, then date, the shared `NextAlarmCard`, and the device
  status tiles. The page header shrinks to the date line; the "Overview"
  title goes away — the clock is the title.
- While `HomeController.isAlarmFiring` is true, the screen replaces its
  dashboard content with a takeover surface: alarm name and time, a
  full-width stop button, and the existing expandable per-service rows
  below it. `AlarmStopCard`'s widgets and controller contracts are
  reused as the takeover's body; the one-tap guarantee and
  partial-failure display are untouched.
- Alternative considered: keep the stop card inline and only enlarge it
  — rejected; mid-scroll placement is the failure mode half-asleep.

### 7. Errors: store objects, render sentences

Controllers store the caught error object (not `error.toString()`); a
shared `userMessage(Object error)` helper in `lib/widgets/shared/`
maps known types (`HttpException`, `TimeoutException`, `SocketException`,
`FormatException`, `UnauthorizedException`) to short sentences with an
unknown-error fallback. Raw text stays out of the UI. `InlineError`
takes the retry callback the controller already exposes.

### 8. Feedback, confirmation, inputs, a11y

- SnackBar on acknowledged mutations (board/calendar/services edits),
  alongside the existing settle behavior, and `HapticFeedback` calls on
  alarm toggle, stop controls, and save.
- `confirmDestructive(context, what)` helper wrapping `AlertDialog`,
  used by preset delete, entry delete, and the services screen's
  stop-all; the home screen's firing-alarm stop is explicitly
  exempt and stays one tap; device revoke keeps its existing dialog.
- Shared `LoadingIndicator` and `EmptyState` widgets replace the bare
  "Loading…" text lines on board/calendar/settings and fill the
  null-and-not-loading gaps with empty-state copy.
- `showDatePicker` for the calendar day field and the advent assignment
  date; the board timing dialog becomes common-value dropdowns
  (30s/1m/2m/5m) with a validated custom field, replacing free text.
- 48dp minimum touch targets (constraints on small icon buttons and the
  day circles), tooltips on icon-only actions, and a status word — not
  color alone — on the device status tiles. Tapping a home status tile
  navigates to the Manage tab with that service's section expanded
  (the expansion controller accepts an initial expanded section).

## Risks / Trade-offs

- **Widget-test churn**: the nav restructure, services collapse, and
  calendar split touch most screen tests; each task updates its tests
  in the same commit, and the suite must stay green per task.
- **Discoverability**: burying Board/Calendar/Services under Manage
  costs one tap; mitigated by the segmented control showing all three
  labels.
- **Dark theme visual QA**: both modes need a manual pass at the end
  (task in tasks.md), for the fallback seed palette and for dynamic
  color where the device provides it; seed- or wallpaper-derived dark
  palettes occasionally need container-color overrides.
- **Error mapping coverage**: unknown exception types render a generic
  message; the helper keeps a debug-visible detail line behind an
  assert so bugs stay diagnosable without shipping stack text.
