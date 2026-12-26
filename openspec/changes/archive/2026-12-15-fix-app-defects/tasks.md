# Tasks

## 1. Server contract fixes

- [x] 1.1 Make `chromecastDeviceID` in `server/internal/api/chromecast.go`
      fall back to the first discovered device before rejecting with
      "deviceId is required", rejecting only when no device is
      discovered (fixes bugs 1 and 5). Verify with server tests: a stop
      and a board display with an empty request deviceId and one
      discovered device target that device, and the request still 400s
      with no devices; `cd server && go build ./... && go test ./...`
- [x] 1.2 Make `switchPlug` in `server/internal/app/kasa.go` update the
      cached plug's `On` after a successful `SetRelayState` (fixes bug
      4). Verify with server tests: the existing switch test extended
      to assert the cache's `On` changed for on and off, plus a plugs
      list read reflecting the new state
- [x] 1.3 Make `ConfigSettings` in `server/internal/app/calendar_api.go`
      resolve the config and always project a non-nil `Entries` slice
      (fixes bug 7). Verify with server tests: a fresh service's config
      response decodes with a non-null `entries`, and
      `TestCalendarConfigAPI` asserts `entries`
- [x] 1.4 Add `GET /api/v1/audio/volume` returning the current volume,
      with the existing no-speaker error when unavailable (serves bug
      2). Verify with server tests: the handler returns the speaker's
      volume and 503 with its message when no speaker is connected;
      `go test ./...` green
- [x] 1.5 Make Sonos optional on alarms (fixes bug 10): migration adding
      `sonos_enabled` (default 1), `Enabled` on `SonosSettings`
      (absent means enabled), `validateSonos` skipped when disabled,
      scheduler and `StartAudio` gated on it. Verify with server tests:
      a disabled-Sonos alarm saves without a group or station, a
      repository round-trip preserves `sonos_enabled`, and the
      executor's audio leg no-ops when disabled while other legs still
      run; `go build ./... && go test ./...` green

## 2. Honest errors

- [x] 2.1 Carry the server's `error` field on the API client's
      `HttpException` and make `userMessage` prefer it over the generic
      sentence while still excluding raw exception and stack text
      (fixes the masking behind bugs 5 and 6). Verify with widget and
      unit tests: an error response with a message shows that message,
      one without falls back to the generic sentence, and
      `flutter analyze` is clean

## 3. Services screen state truth

- [x] 3.1 Seed the audio volume from the new volume read on load and
      change the slider's unknown fallback from 100 to 0 (fixes bug 2,
      audio half). Verify with widget tests: the slider shows the loaded
      volume after load, and an unavailable read leaves it at 0
- [x] 3.2 Load the Hue lights in the services load, show the current
      on/off state on the Hue controls, and seed brightness from the
      lights with an unknown fallback of 1 (fixes bugs 2 and 3). Verify
      with widget tests: lights on shows the on state and a successful
      off changes it, and brightness reflects the loaded value
- [x] 3.3 Show a now-playing line in the audio section on a successful
      station play and clear it on stop, and correct the section's doc
      comments about where playback runs (fixes bug 6's feedback gap).
      Verify with widget tests: a successful play shows the station,
      stop clears it, and a failing play shows the server's message
- [x] 3.4 Cover the Kasa settle against the fixed server contract
      (completes bug 4). Verify with widget tests: toggling a plug
      settles the switch on the acknowledged on and off states

## 4. Alarm management

- [x] 4.1 Add a delete action to the alarm list item, wired through
      `confirmDestructive` to the existing `AlarmController.delete`
      (fixes bug 9). Verify with widget tests: confirming sends the
      delete and removes the alarm from the list, cancelling sends
      nothing, and the failure path shows an error
- [x] 4.2 Make Sonos optional in the alarm editor (fixes bug 10): the
      Sonos settings sheet gains enable/disable like the other devices,
      the summary shows "Disabled" when off, and validation stops
      requiring a group or station when disabled. Verify with widget
      and controller tests: an alarm saves with Sonos disabled and
      round-trips, and enabling still requires the group and station
- [x] 4.3 Send the one-off alarm date as RFC3339 UTC
      (`<date>T00:00:00Z`) in `alarm.dart`'s `toJson` (fixes bug 11).
      Verify with model and controller tests: a one-off alarm's save
      payload carries the RFC3339 date, and a one-off alarm round-trips
      through `fromJson`/`toJson` with its date intact

## 5. Home firing alarm

- [x] 5.1 Give `HomeController` a 15-second periodic tick that re-runs
      the firing evaluation from the cached alarm list using the
      injected clock, starting with the controller and cancelled on
      dispose (fixes bug 12). Verify with controller and widget tests:
      an alarm's window beginning between ticks makes the firing state
      appear without any load or user action
- [x] 5.2 Turn the takeover into a panel: render it above the
      dashboard instead of replacing it, restyle from error colors to
      `primaryContainer` roles, keep the dominant stop control and
      per-service rows with their outcomes (fixes bug 13). Verify with
      widget tests: while firing the dashboard stays visible beneath
      the panel, the panel uses theme colors not error colors, stop-all
      still dispatches, and stopping everything dismisses the panel
      while a partial stop keeps it
- [x] 5.3 Keep the home firing cache fresh (manual-testing follow-up:
      the panel never appeared without pull-to-refresh): add
      `HomeController.replaceAlarms` that swaps the cached alarm list
      and re-evaluates the firing state, and wire
      `AlarmController`'s listener to it in `bootstrap.dart` so
      alarms saved or deleted on the alarms tab refresh the home
      cache immediately. Verify with controller tests: an alarm
      pushed after load fires without any reload, removing a firing
      alarm ends the firing state, and the push notifies listeners

## 6. Settings and calendar

- [x] 6.1 Make `PairedDevicesController.revoke` report its outcome and
      show feedback: a success snackbar on acknowledgment, the inline
      error on failure, and a sign-out explanation when the revoked
      device is the one in use (fixes bug 8). Verify with widget
      tests: a successful revoke shows the confirmation and refreshes
      the list, a failed revoke shows the error, and revoking the
      device in use explains the sign-out on the way to pairing
- [x] 6.2 Make the calendar config parse treat a missing `entries` list
      as empty (hardens bug 7 against older servers). Verify with unit
      tests: a config payload without `entries` parses to an empty
      list

## 7. Integration verification

- [x] 7.1 Run both suites and the smoke build
      (`cd server && go build ./... && go test ./...` and
      `cd apps/pi_alarm_clock_mobile && flutter test && flutter
      analyze && flutter build apk --debug`) and confirm green
- [x] 7.2 Manual pass on a device against a freshly restarted server:
      stop-all and board display with no selected Chromecast, volume
      and brightness sliders showing real values, Hue on/off state,
      Kasa toggle settling, audio play/stop feedback and its error
      when no speaker is connected, alarm delete, a Sonos-less one-off
      alarm saving and firing, the firing panel appearing on its own
      and blocking nothing, calendar first entry, and a revoke of
      another device

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill), run
  the spec-review skill on the artifacts, then run the archive workflow
  (`openspec-archive-change`).
