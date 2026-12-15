# Tasks

## 1. Theme and shared components

- [x] 1.1 Add the dark theme and Material You dynamic color (the
      `dynamic_color` package, with the existing seed as the fallback
      for both modes) and bring the startup gate, pairing screen, PIN
      input, and certificate verification dialog onto theme roles and
      text styles, removing every hardcoded color. Verify with widget
      tests: the pairing screen and gate render correctly under both
      light and dark `ThemeData`, and `flutter analyze` is clean
- [x] 1.2 Add the shared `SectionCard`, `InlineError`, and
      `NextAlarmCard` components in `lib/widgets/shared/` and replace
      the per-feature section shells and the two next-alarm cards with
      them, without changing any screen's behavior. Verify with the
      existing widget tests (adapted where they find widgets by
      constructor) plus new component tests, all green

## 2. Navigation

- [x] 2.1 Restructure to three bottom tabs (Home, Alarms, Manage) with
      the services, board, and calendar screens as stateful sub-views of
      Manage, and settings as an app-bar action pushing a `/settings`
      route. Verify with widget tests: switching tabs and sub-views
      preserves each view's state, and the settings page opens over and
      returns to the current screen
- [x] 2.2 Make the home screen's device status tiles navigate to their
      service's section on the Manage tab, with that section expanded.
      Verify with widget tests: tapping a tile opens the services
      sub-view with the matching section expanded and the others
      collapsed

## 3. Home screen

- [x] 3.1 Rebuild the home screen clock-first: the current time becomes
      the largest element, with the date, the next alarm, and the
      device status beneath it in descending prominence. Verify with
      widget tests: the clock renders as the dominant element with the
      remaining sections in order, all five device status tiles (Pi,
      Sonos, Hue, Kasa, Chromecast) are shown, and pull-to-refresh
      still works
- [x] 3.2 Make a firing alarm take over the home screen: while an alarm
      fires, the screen shows the alarm's name and time with a dominant
      full-width stop control and the existing expandable per-service
      rows, keeping the one-tap stop and per-service outcomes. The
      takeover ends when every service the alarm controls has stopped,
      and remains while any is still running. Verify with widget tests:
      the takeover replaces the dashboard content while firing and
      restores it after, one tap dispatches every stop call, expanding
      still exposes per-service stops with their own outcomes, stopping
      everything dismisses the takeover within the fire window, and a
      partial stop keeps it up

## 4. Services declutter

- [x] 4.1 Make each service section collapsible with its status shown
      while collapsed, at most one section expanded at a time, section
      state preserved across collapse, and the stop-all control outside
      the sections. Verify with widget tests: sections collapsed by
      default, expanding one collapses the other, an expanded section
      keeps its acknowledged control state, and stop-all still
      dispatches

## 5. Calendar declutter

- [x] 5.1 Move the image configuration and video render sections behind
      a media subpage reached from the calendar screen, keeping day
      browsing, entries, and advent assignments on the main screen.
      Verify with widget tests: the main screen shows only the three
      remaining sections, the subpage renders both moved sections with
      their existing behavior, and the video polling tests still pass
- [x] 5.2 Replace the raw date text fields (day browsing, advent
      assignment) with a date picker. Verify with widget tests: picking
      a date dispatches the load/assignment for that date and an
      invalid date cannot be entered

## 6. Errors and feedback

- [x] 6.1 Add the shared `userMessage` helper, make controllers store
      error objects instead of `toString()` text, and show every
      load/action error through `InlineError` with a retry action and
      dismissibility (board, calendar, services, settings, home device
      status). Verify with widget tests: a failing load shows the
      friendly message with Retry, retry dispatches the reload, and
      dismiss clears the error
- [x] 6.2 Add the `confirmDestructive` helper and wire it to preset
      delete, calendar entry delete, and the services screen's stop-all
      (the home firing-alarm stop stays one tap; device revoke keeps
      its existing dialog). Verify with widget tests: each action asks
      confirmation naming the target, cancelling sends no request,
      confirming dispatches, and the alarm stop dispatches without any
      confirmation
- [x] 6.3 Show a snackbar when an acknowledged mutation succeeds
      (board, calendar, services edits), and give haptic feedback on
      alarm toggle, stop controls, and save. Verify with widget tests:
      an acknowledged edit shows the confirmation message alongside the
      settled state, and the haptic calls fire on toggle, stop, and
      save
- [x] 6.4 Replace the bare loading text lines on board, calendar, and
      settings with the shared loading indication, and give every list
      an empty state when it has nothing to display. Verify with widget
      tests: a loading screen shows the shared indicator, and a list
      with no entries shows its empty state

## 7. Inputs and accessibility

- [x] 7.1 Replace the board timing free-text fields with common-value
      pickers (30 seconds, 1, 2, 5 minutes) plus a validated custom
      option. Verify with widget tests: picking a common value
      dispatches it, a custom value saves when valid, and an invalid
      custom value shows a message with no request sent
- [x] 7.2 Raise touch targets to the 48dp minimum, add tooltips and
      semantics labels to icon-only actions, and make device status
      tiles state their status in text, not color alone. Verify with
      widget tests for the labels and text status, plus a manual pass

## 8. Alarm form cleanup

- [ ] 8.1 Remove the redundant EDITING badge from the alarm form app
      bar and unify the four device settings sheets onto the shared
      component style. Verify with the existing alarm form widget
      tests, adapted and green

## 9. Integration verification

- [ ] 9.1 Run the full app suite, analyzer, and debug APK smoke build
      (`cd apps/pi_alarm_clock_mobile && flutter test && flutter
      analyze && flutter build apk --debug`) and confirm green
- [ ] 9.2 Manual UX pass on a device in both light and dark themes:
      navigate all tabs and sub-views, exercise the services controls,
      the calendar media subpage, an alarm edit, the home clock layout,
      a firing alarm's takeover stop, and the pairing gate, and confirm
      the app feels cohesive and uncluttered

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill), then
  run the archive workflow (`openspec-archive-change`).
