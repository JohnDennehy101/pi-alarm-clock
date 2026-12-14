# Tasks

## 1. Board feature (`apps/pi_alarm_clock_mobile/lib/features/board/`)

- [x] 1.1 Scaffold the board feature (models, infra API service,
      controller) with typed calls for the board timeline endpoints:
      get timeline, update a view, set order, set intro, and preset
      list/create/get/update/delete. Verify with unit tests against a
      fake HTTP layer covering each call's method, path, and body
- [x] 1.2 Build the board screen and tab: timeline list with view
      content editing, drag-to-reorder (settling to the acknowledged
      order), intro editing, and a presets section (list, save current
      as preset, apply, update, delete). Verify with widget tests:
      edits dispatch the right calls and settle to acknowledged state,
      preset CRUD dispatches correctly, and a failing call shows an
      inline error without breaking the screen

## 2. Calendar feature (`lib/features/calendar/`)

- [ ] 2.1 Scaffold the calendar feature with typed calls for: get
      config, update images, get day, put/delete entry, list/put advent
      assignments, render video, video status. Confirm the image config
      payload shape from the server handler first. Verify with unit
      tests against a fake HTTP layer
- [ ] 2.2 Build the calendar screen and tab: day browsing with the day
      view, entry create/delete for the selected date, advent assignment
      list and per-date assignment, and image config editing. Verify
      with widget tests covering dispatch, acknowledged state, and
      error states
- [ ] 2.3 Video render: trigger the render and poll the status endpoint
      while the screen is visible, showing progress and completion or
      failure. Verify with controller unit tests: polling starts on
      trigger, stops on completion/failure or when the screen is not
      visible, and resumes from status

## 3. Device management (`lib/features/settings/`)

- [ ] 3.1 Add the paired-devices section to settings: list devices
      (`GET /api/v1/devices`) and revoke (`DELETE /api/v1/devices/{id}`),
      with a confirmation dialog that explicitly warns when revoking the
      device in use. Verify with widget tests: list rendering, revoke
      dispatch, confirmation flow, and the list refreshing after revoke
- [ ] 3.2 On a revoked-or-expired token (401 from the server), route the
      app back to the pairing gate. Verify with a controller/widget test
      simulating a 401 on a device-list call

## 4. Integration verification

- [ ] 4.1 Run the full app test suite and analyzer
      (`cd apps/pi_alarm_clock_mobile && flutter test && flutter analyze`)
      and confirm it is green
- [ ] 4.2 End-to-end against the running server: edit a board view and
      see it on the Chromecast display; add a calendar entry and see it
      in the day view; trigger the video render and watch its status;
      pair a second device, revoke it, and confirm its token stops
      working while the app's own device still does

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill), then
  run the archive workflow (`openspec-archive-change`).
