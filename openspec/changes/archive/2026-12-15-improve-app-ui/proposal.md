# Proposal

## Why

The app's functionality is complete, but the UI grew screen by screen: three near-identical section-card widgets, a light-only theme with hardcoded colors on the startup and pairing surfaces, six bottom tabs on a phone, two always-expanded heavy screens (Services, Calendar), raw `error.toString()` text shown to users, and destructive actions that fire without confirmation. The app needs a cohesive, calmer interface before it ships as the v1 UI.

## What Changes

- **Design system**: one shared section-card and error-display component set used by every feature; a dark theme that follows the system setting and Material You dynamic color when the platform provides it (seed-derived light and dark as fallback); the startup gate, pairing screen, PIN input, and certificate dialog brought into the app theme (no more hardcoded purple/red/orange).
- **Navigation**: restructure to three bottom tabs — Home, Alarms, and Manage — where Manage hosts Services, Board, and Calendar as switchable sub-views; Settings becomes a pushed page reached from an app-bar action instead of a tab.
- **Home as a clock**: the current time becomes the home screen's hero element with date, next alarm, and device status beneath it; while an alarm fires, the stop control takes over the screen — still one tap, per-service detail still reachable.
- **Decluttering**: services sections become individually collapsible, expanded one at a time; the calendar screen keeps day browsing, entries, and advent assignments, with image configuration and video render moved behind a subpage; the alarm form drops the redundant EDITING badge and unifies its four device settings sheets.
- **Errors and feedback**: all user-facing errors are human-readable sentences with a retry action and dismissibility, replacing raw exception text; destructive actions (preset delete, entry delete, stop-all on the services screen) require confirmation while the firing-alarm stop stays one tap; successes give snackbar feedback; loading and empty states are consistent across screens; key actions (alarm toggle, stop, save) give haptic feedback.
- **Inputs and accessibility**: date selection through a date picker instead of raw `YYYY-MM-DD` text fields; board view timing chosen from common-value pickers instead of free-text numbers; touch targets meet 48dp minimums, with tooltips and semantics labels on interactive elements.

## Capabilities

### New Capabilities

- `app-theme`: the app renders in light or dark following the system setting, and every surface — including startup, pairing, and certificate verification — uses the one theme.
- `app-usability`: how the app communicates with the user — human-readable errors with retry, confirmation for destructive actions, success feedback, validated and picker-based inputs, and accessibility minimums.
- `app-navigation`: the three-tab structure (Home, Alarms, Manage), the Manage sub-views, Settings as a pushed page, and the home status tiles linking into their services.
- `home-overview`: the home screen as a clock-first dashboard, and the firing-alarm takeover of that screen.

### Modified Capabilities

- `services-control`: adds collapsible service sections so the screen stays compact.
- `calendar-management`: image configuration and video render move behind a subpage reached from the calendar screen.
- `board-management`: view timing is chosen from common-value pickers instead of typed.

## Impact

- **Code**: presentation layer only — `lib/app/`, `lib/features/*/presentation/`, and `lib/widgets/shared/`. Controllers, API services, and the server are untouched; the acknowledge-settle state model is kept as-is.
- **API**: none.
- **Dependencies**: one new — `dynamic_color` for Material You; everything else uses Flutter's built-in `ThemeData`, `showDatePicker`, snackbars, and `ExpansionTile`/`ExpansionCard`.
- **Deploy target**: no server change.
