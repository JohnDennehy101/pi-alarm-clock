# Tasks

## 1. Services feature module (`apps/pi_alarm_clock_mobile/lib/features/services/`)

- [x] 1.1 Scaffold the services feature (models, infra API service,
      application controller) with typed calls for every endpoint used:
      sonos status/groups/play/stop/volume/radio/stations, hue
      status/lights/on/off/brightness, kasa status/plugs/on/off,
      chromecast status/display/stop, audio play/stop/volume/stations.
      Verify with unit tests against a fake HTTP layer covering each
      call's method, path, and body
- [x] 1.2 Add the services screen and navigation tab, with per-service
      sections (Sonos, Hue, Kasa, Chromecast, audio) that render
      independently: status plus last error from each status endpoint,
      and a connect/rediscover action per service. Verify with widget
      tests: each section renders from a fake service, a section with an
      error shows it without affecting the others, and the connect
      action dispatches to the controller

## 2. Manual controls

- [x] 2.1 Sonos section: group play, stop, volume slider (acknowledge
      based), and radio playback with station list. Verify with widget
      tests: controls dispatch the right calls and reflect acknowledged
      responses; a failing call shows an inline error
- [x] 2.2 Hue section: lights on/off and brightness. Verify with widget
      tests covering dispatch and the error state
- [x] 2.3 Kasa section: plugs on/off per discovered plug. Verify with
      widget tests covering dispatch and the error state
- [x] 2.4 Chromecast section: board display and stop. Verify with widget
      tests covering dispatch and the error state
- [x] 2.5 Audio section: play, stop, volume, and station picker from
      `GET /api/v1/audio/radio-stations`. Verify with widget tests
      covering dispatch and the error state

## 3. Alarm stop control (`lib/features/home/`)

- [x] 3.1 Add the alarm-active state to the home controller: an alarm is
      shown as firing when the current time falls inside its fire
      window, computed from the alarm's settings (time, days/date,
      audio and Hue durations, Chromecast display duration). Verify
      with controller unit tests covering in-window, before-window,
      after-window, and disabled alarms
- [ ] 3.2 Add the stop control to the home screen when an alarm is
      firing: it concurrently calls audio stop, the alarm's Sonos group
      stop, Hue lights off, each selected Kasa plug off, and Chromecast
      stop; per-service failures are collected and shown without
      aborting the rest. Verify with controller unit tests against a
      fake API: all stops dispatched, one failing service does not block
      the others, and results are reported
- [ ] 3.3 Make the stop control expandable into one row per service the
      alarm controls, each row stopping just that service through the
      same call the stop-all control uses, with its own outcome and
      error display. Verify with controller and widget unit tests:
      stopping one service leaves the others untouched, a failing row
      does not affect the others' availability, and the rows reflect
      which services the alarm actually enabled
- [ ] 3.4 Surface the stop control from the services screen as well
      (always available, not only during the fire window). Verify with a
      widget test that it dispatches the same stop action

## 4. Integration verification

- [ ] 4.1 Run the full app test suite and analyzer
      (`cd apps/pi_alarm_clock_mobile && flutter test && flutter analyze`)
      and confirm it is green
- [ ] 4.2 End-to-end against the running server: fire a one-minute
      alarm, stop it from the app, and observe the plug, lights, board,
      and audio all stop; then exercise each services screen control
      manually and confirm the device responds

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill), then
  run the archive workflow (`openspec-archive-change`).
