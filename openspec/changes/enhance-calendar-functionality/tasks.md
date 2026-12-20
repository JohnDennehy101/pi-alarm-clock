# Tasks

## 1. Server: storage and repositories

- [x] 1.1 Add migration `000012_calendar_type_and_alarm_reference`
      (up/down): the `calendars` table gains a `type` column
      restricted to `advent` and `standard` with `standard` as the
      default, and the up migration sets the imported `Advent`
      calendar's type to `advent`; the `alarms` table gains a
      nullable `chromecast_calendar_id` column referencing
      `calendars(id)` with `ON DELETE RESTRICT`; the
      `calendar_settings` table is dropped. The down migration
      recreates `calendar_settings` empty and removes both added
      columns. Verify with migration tests: up leaves the imported
      calendar typed `advent`, other calendars default `standard`,
      the alarm column is nullable, and down restores the previous
      schema
- [x] 1.2 Rework the calendar repository: create/update/list
      round-trip the type, the list reports each calendar's
      referencing alarms (id and name), the active pointer read and
      the activate write are removed, and a delete of a calendar an
      alarm references is refused by the database. Add a by-ID
      calendar lookup for the alarm validation and the per-request
      board resolution. Verify with repository tests
      (`server/internal/database/`): type round-trips and rejects
      an unknown value, the list carries the referencing alarms, an
      alarm-referenced calendar delete is refused, and the by-ID
      lookup answers known and unknown IDs
- [x] 1.3 Extend the alarm repository to store and read the
      calendar reference alongside the existing chromecast columns
      (empty stays no reference). Verify with the alarm repository
      tests: the reference round-trips through create and update,
      and an alarm without one stays unset
- [x] 1.4 Add the random sweep the proposal endpoint serves: for a
      calendar's range and pool, a mapping drawing every in-range
      date without repeats from the pool until it is exhausted
      (leftover dates unassigned), seeded per call so two calls
      differ. Verify with unit tests
      (`server/internal/app/calendar_advent_test.go` extended): the
      sweep covers the whole range without repeats, leaves dates
      unassigned when the pool is smaller than the range, and two
      calls for the same calendar produce different mappings

## 2. Server: API and per-request resolution

- [x] 2.1.1 Extend the calendar API's type surface: create and
      update accept and validate `type` (naming the field on an
      unknown value), and the list and get views carry `type` and
      `alarms` (the referencing alarms' ids and names) while
      dropping the active flag. Verify with API tests
      (`server/internal/api/calendar_test.go` reworked): the type
      round-trips with the validation error naming the field, the
      list carries type and alarm associations, and no view emits
      an active flag
- [x] 2.1.2 Remove the activate endpoint and add the delete guard:
      the activate route is removed from the router, and `DELETE
      /api/v1/calendars/{id}` answers 409 naming the referencing
      alarms when the database refuses the delete. Verify with API
      tests (`server/internal/api/calendar_test.go`): activation is
      gone from the router, a referenced delete answers 409 naming
      the alarm and keeps the calendar, and an unreferenced one
      deletes
- [x] 2.2 Extend the alarm API: create and update accept
      `chromecast.calendarId` (empty meaning none), and validation
      rejects an unknown calendar ID naming the field, through the
      same store-lookup pattern the preset reference check uses.
      Verify with API tests (`server/internal/api/alarm_test.go`
      extended): the reference round-trips, an empty value stays
      unset, and an unknown ID is rejected with the field named
- [x] 2.3.1 Resolve the calendar service against an addressed
      calendar: `activeCalendar()` and the settings-row read are
      replaced by the repository's by-ID lookup, and the content,
      key, season, and grid/theme resolution take the addressed
      calendar — an empty or unknown reference resolving to no
      content, so the panels render their off-season fallbacks.
      Verify with app tests
      (`server/internal/app/calendar_test.go` reworked): day
      content resolves against the named calendar, and an empty or
      unknown reference resolves no content
- [x] 2.3.2 Add the transient draw and the day endpoint's
      would-draw answer: a no-write variant of the one choice
      function (pinned entry, then recorded assignment, then the
      deterministic draw) resolves the same choice without
      writing, and the day endpoint reports the would-draw image
      for an in-range date with no entry or assignment without
      recording it. Verify with app and API tests
      (`server/internal/app/calendar_test.go`,
      `server/internal/api/calendar_test.go`): the transient draw
      resolves the choice without writing an assignment, the day
      endpoint's would-draw records nothing, and the recording
      draw still writes as today
- [x] 2.3.3 Wire the alarm's calendar through the board cast:
      `BoardRenderRequest` gains the calendar reference, the alarm
      executor passes the firing alarm's stored reference into the
      cast, the board prewarm passes the same reference so the
      warm clip matches the alarm's render, and the manual
      order-based board cast renders no calendar content. Verify
      with app tests (`server/internal/app/alarm_executor_test.go`,
      `board_prewarm_test.go`, `alarm_board_preset_test.go`
      reworked): the executor and prewarm carry the alarm's stored
      reference, and a cast without one renders no calendar content
- [x] 2.3.4 Scope the preview render and the video cache key: the
      single-panel render used by view previews accepts an
      optional calendar parameter (rendering the no-content state
      without one), and the video cache key includes the calendar
      and the resolved media. Verify with app tests (the board
      render tests reworked): the preview render renders a named
      calendar's content and no content without the parameter,
      and two calendars never share a cache key
- [x] 2.4 Add the random proposal endpoint: `POST
      /api/v1/calendars/{id}/assignments/random` answers the
      proposed mapping for the addressed calendar without
      recording anything, 404 for an unknown calendar. Verify with
      API tests: the proposal covers the calendar's range without
      repeats, the recorded assignments are unchanged by a
      proposal, and an unknown calendar answers 404
- [x] 2.5.1 Move the video endpoints under the calendar scope with
      the preview namespace: both endpoints move to
      `/api/v1/calendars/{id}/video/render` and `.../status` with
      the existing `panel` and `date` query parameters (same
      defaults and validation), resolving the addressed calendar's
      date content through the transient draw (task 2.3.2) so
      previewing records no assignment. Workbench clips are keyed
      and stored in their own preview namespace — the key carries
      the workbench render's moment and a preview marker — so an
      alarm cast never reuses or plays a preview clip. The old
      `/api/v1/calendar/video/*` routes are removed. Verify with
      API and app tests (`server/internal/api/calendar_test.go`,
      `server/internal/app/calendar_video_test.go` reworked): a
      render of an unassigned date records no assignment, a bad
      panel or date answers 400, an unknown calendar answers 404,
      and the old routes are gone
- [x] 2.5.2 Make the render asynchronous-start: the render starts
      the encode on a context detached from the request (the
      prewarm without-cancel pattern), registers the in-flight key
      before answering, and answers 202 with the status object
      instead of holding the request — the in-flight single-flight
      still answers the encoding status. Verify with API and app
      tests (`server/internal/api/calendar_test.go`,
      `server/internal/app/calendar_video_test.go`): the render
      answers immediately with an encoding status, a second
      trigger of the in-flight clip answers the encoding status
      rather than double-encoding, and an encode started by a
      render survives its request ending
- [x] 2.5.3 Rework the status resolution: the status state derives
      from the in-memory in-flight set as well as the cache files,
      resolves its target in the cast namespace first — a cached
      clip the alarm's board cast rendered for the same calendar,
      panel, and date answers ready with its URL without encoding
      (the cast cache retains clips for 24 hours, so the morning's
      render stays viewable after its alarm), falling back to the
      preview clip when none exists — and gains a `failed` state
      from the encoder's failure count and an `unavailable` state
      once the encoder has disabled itself, so a failed encode no
      longer reads as `missing`. Verify with API and app tests
      (`server/internal/api/calendar_test.go`,
      `server/internal/app/calendar_video_test.go`): a status for a
      target whose alarm-cast clip is cached answers ready with
      that clip's URL without encoding, the status reaches ready
      with the clip fetchable, a failed encode reports failed (and
      unavailable after the threshold) rather than reverting to
      missing, and an alarm cast after a workbench render encodes
      its own clip rather than reusing the preview's
- [x] 2.6 Add the clip cast endpoint: `POST
      /api/v1/calendars/{id}/video/cast?panel=&date=` casts the
      finished clip to the paired Chromecast device through the
      existing connect-and-load pattern, answering 409 with the
      not-ready reason while the addressed clip is encoding, failed,
      or missing, 404 for an unknown calendar, and 400 for a bad
      panel or date. Verify with API tests
      (`server/internal/api/calendar_test.go` extended): casting a
      ready clip targets the selected device with the clip's URL,
      a cast while the clip is encoding answers 409 naming the
      state, and an unknown calendar answers 404

## 3. Mobile: visual media previews

- [x] 3.1 Add the shared expandable preview widget (a full-size
      view of a media item's original image with a dismiss
      affordance, usable from any thumbnail) and wire it into the
      media library grid: tapping a tile expands the preview, and
      dismissing it returns to the grid with the tile's actions
      unchanged. Verify with widget tests
      (`test/features/calendar/presentation/media_library_screen_test.dart`
      extended): tapping a thumbnail expands the image, dismissing
      closes it, and the tile's actions still work
- [x] 3.2 Show thumbnails in the calendar builder: each pool row
      renders its item's thumbnail next to the reorder and remove
      actions, and each row in the library picker sheet renders its
      item's thumbnail next to the name; both expand the preview on
      tap. Verify with widget tests
      (`test/features/calendar/presentation/calendar_builder_screen_test.dart`
      extended): pool rows and picker rows render thumbnails
      (placeholder on a failing fetch), tapping expands the
      preview, and reorder and remove stay usable
- [x] 3.3 Show thumbnails in the per-date view: the day section
      renders the resolved image (entry first, then assignment,
      then the would-draw the day endpoint reports, marked as not
      yet recorded) as a thumbnail, and each ledger row renders its
      assignment's thumbnail; both expand the preview on tap.
      Verify with widget tests
      (`test/features/calendar/presentation/advent_view_test.dart`
      extended): the day section shows the resolved image with its
      state, an unassigned day shows the would-draw marked as
      such, ledger rows show thumbnails, a day with no image to
      show renders no thumbnail without failing, and taps expand
      the preview

## 4. Mobile: calendar type and list rework

- [x] 4.1 Extend the calendar models and API service: `type` on
      the calendar model and draft, the listing's alarm
      associations (ids and names), and removal of the active flag
      and the activate call. Verify with model and service tests
      (`test/features/calendar/infra/calendar_api_service_test.dart`
      reworked): the type and associations parse, an absent
      association list parses as none, and an active field in a
      response is ignored
- [x] 4.2.1 Rework the calendar list screen: the list tiles show
      the type and the alarm association (no alarm, the alarm's
      name, or the count of alarms), the activate action and
      active badge are removed, the per-date view entry point
      renders for every calendar, and a refused delete explains
      the referencing alarms inline. Verify with widget tests
      (`test/features/calendar/presentation/calendar_screen_test.dart`
      reworked): the association display covers none/one/multiple,
      activation is gone, and a 409 delete is explained naming the
      alarms
- [x] 4.2.2 Add the type selector to the calendar builder: a
      required standard/advent selector, prefilled on edit and
      validating on save. Verify with widget tests
      (`test/features/calendar/presentation/calendar_builder_screen_test.dart`
      reworked and
      `test/features/calendar/application/calendar_controller_test.dart`
      extended): creating without a type is explained at the
      builder, and a chosen type round-trips through create and
      edit
- [x] 4.3 Split the pushed view's sections by calendar type: the
      day browsing and entry pinning sections render for every
      calendar, while the assignment ledger, the random generator,
      and the video render sections render only for advent
      calendars, from the type the listing acknowledges. Verify
      with widget tests
      (`test/features/calendar/presentation/advent_view_test.dart`
      extended): an advent calendar shows all sections, a standard
      calendar shows only the day and entry sections with the
      advent ceremony absent, and the day and entry actions work
      for both types
- [x] 4.4 Add the preview-calendar choice to the board preset
      builder: a picker offering no calendar plus the server's
      calendars (defaulting to none), its choice appended as the
      calendar parameter on the calendar view preview URLs only —
      non-calendar previews are unaffected, and a failed calendar
      listing keeps the choice at none with previews degrading to
      the no-content state. Verify with widget tests
      (`test/features/board/presentation/preset_builder_screen_test.dart`
      extended): the default shows no day content in calendar
      previews, choosing a calendar refetches the calendar previews
      with the parameter and shows that calendar's content, and
      non-calendar previews do not change

## 5. Mobile: alarm editor calendar picker

- [x] 5.1 Extend the alarm models and API service to carry
      `chromecast.calendarId` (empty meaning none) through create,
      update, and reads. Verify with model and service tests
      (`test/features/alarms/domain/models/alarm_test.dart` and
      `test/features/alarms/infra/alarm_api_service_test.dart`
      extended): the reference round-trips, and an absent field
      parses as none
- [x] 5.2 Add the calendar picker to the alarm editor's Chromecast
      settings: a dropdown offering no calendar plus the server's
      calendars (loaded from the calendar listing), prefilled from
      the stored alarm; a listing that fails to load explains
      inline and keeps the stored selection saving back unchanged;
      a server rejection of an unknown calendar names the field
      inline. Verify with widget tests
      (`test/features/alarms/presentation/widgets/chromecast_settings_sheet_test.dart`
      extended): choosing a calendar saves the reference and
      reloads selected, the none option saves none, a failed listing
      keeps the stored reference, and the rejection shows inline

## 6. Mobile: advent random proposal flow

- [x] 6.1.1 Add the random proposal call to the calendar API
      service: fetching the proposal for the addressed calendar and
      parsing the proposed mapping. Verify with service tests
      (`test/features/calendar/infra/calendar_api_service_test.dart`
      extended): the call targets the calendar and parses the
      proposal, and an unknown calendar surfaces the server's
      error
- [x] 6.1.2 Add the proposal flow to the advent controller:
      fetching stores the proposal as preview state without
      touching the ledger, applying merges the proposal onto the
      recorded ledger — the proposal wins on the dates it covers,
      recorded assignments on uncovered dates are carried
      through — and saves the merged ledger through the existing
      assignment PUT, settling on its answer, and discarding
      clears the preview. Verify with controller tests (a new
      `test/features/calendar/application/advent_controller_test.dart`):
      a proposal stays unrecorded until applied, applying overwrites
      only the covered dates and leaves uncovered assignments
      unchanged, applying settles on the acknowledged ledger, and
      discarding leaves the ledger unchanged
- [x] 6.2 Add the random-assignment UI to the advent view: a
      generate action behind an explicit button, the proposed
      mapping previewed against the ledger (each proposed date
      with its image thumbnail, the dates it would change
      distinguished from the recorded assignments), and
      apply/discard actions on the preview. Verify with widget
      tests (`test/features/calendar/presentation/advent_view_test.dart`
      extended): generating previews the proposal without
      recording, applying updates the covered dates while
      uncovered assignments persist, discarding restores the
      ledger, and no proposal appears without the button

## 7. Mobile: video render workbench

- [x] 7.1.1 Rework the render models and API service for the
      calendar-scoped render: the render call targets the
      addressed calendar with panel and date parameters and
      expects the immediate status answer, the status parse covers
      the `failed` and `unavailable` states, and the cast call
      carries the panel and date. Verify with service tests
      (`test/features/calendar/infra/calendar_api_service_test.dart`
      extended): the render and cast calls carry the panel and
      date, and the status parse covers every state including a
      refusal's error
- [x] 7.1.2 Rework the advent controller's render state: the
      controller owns the picked panel and date, the trigger, the
      cast call for a ready clip, and the existing poll lifecycle
      (paused in background, resumed from status), stopping the
      poll on a ready or failed/unavailable status and resetting
      the shown status when the panel or date changes. Verify with
      controller tests
      (`test/features/calendar/application/advent_controller_test.dart`
      extended): the poll starts on trigger and stops on ready or
      failed, a cast surfaces its answer or refusal, and changing
      the panel or date resets the shown status
- [x] 7.2.1 Add the in-app clip player: the `video_player`
      dependency added to the app, a clip player widget rendering
      a clip URL with the local-network cleartext allowance
      extended to the clip URL's domain when it is plain HTTP.
      Verify with a widget test and the smoke build
      (`flutter build apk --debug`): the player widget renders a
      clip URL and reports an unloadable clip without crashing
- [x] 7.2.2 Rework the render section UI into the workbench: panel
      dropdown (reveal, countdown), date field, render trigger,
      the generating indicator while the polled status is not
      resolved, and — both enabled only on a ready status — the
      in-app player for the finished clip and a cast action
      sending the cast endpoint with the server's answer shown (a
      refusal explained inline). A failed or unavailable status
      shows inline with retry instead of a stuck generating
      indicator. Verify with widget tests
      (`test/features/calendar/presentation/advent_view_test.dart`
      extended): picking panel and date and triggering shows
      generating until ready, neither the player nor the cast is
      offered while generating or after a failure, the ready clip
      renders the player with the returned URL and offers the
      cast, a cast refusal shows inline, and the section keeps
      working while polls pause and resume

## 8. Manual pass fixes

- [x] 8.1 Enlarge the day section's resolved-image preview: the
      thumbnail the per-date view shows for the resolved image
      (entry, assignment, or would-draw) renders large enough to
      read at first render — a preview-sized card rather than a
      list thumbnail — keeping the tap-to-expand preview and the
      would-draw marking. Verify with widget tests
      (`test/features/calendar/presentation/advent_view_test.dart`
      extended): the day section renders the image at the preview
      size with its state, and the expand-on-tap behaviour is
      unchanged
- [x] 8.2 Align the render workbench's inputs: the date field and
      the panel dropdown share one row, vertically aligned, with
      the render trigger. Verify with the workbench widget tests
      (`test/features/calendar/presentation/advent_view_test.dart`)
      still green and a manual check of the aligned row
- [x] 8.3 Give the cast action feedback that survives the
      connect: the cast button shows a pending state immediately,
      the cast call's client timeout is long enough for the
      Chromecast connect-and-load (mirroring the render call's
      dedicated timeout), the acknowledged cast is surfaced as a
      success message, and a real refusal or timeout is explained
      inline instead of the generic server-timeout error. Verify
      with service and widget tests
      (`test/features/calendar/infra/calendar_api_service_test.dart`
      and
      `test/features/calendar/presentation/advent_view_test.dart`
      extended): the cast call uses the dedicated timeout, the
      button shows pending until the answer lands, an
      acknowledged cast shows the success message, and a refusal
      shows the server's reason inline
- [x] 8.4 Show thumbnails in the per-date view's pick-image sheet:
      the sheet the assignments and day editing use to choose an
      image renders each item's thumbnail next to its name, with
      tap-to-expand, matching the builder's library picker sheet.
      Verify with widget tests
      (`test/features/calendar/presentation/advent_view_test.dart`
      extended): the sheet's rows render thumbnails (placeholder on
      a failing fetch), tapping a thumbnail expands the preview, and
      selection stays usable
- [x] 8.5 Pluralize the calendar list's content summary: one pool
      item reads "1 pool item", counts other than one keep the
      plural. Verify with widget tests
      (`test/features/calendar/presentation/calendar_screen_test.dart`
      extended): a one-item pool summary reads singular and a
      multi-item pool summary reads plural
- [x] 8.6 Show the alarm editor's calendar picker only for board
      compositions with calendar views: the picker appears while
      the chosen preset or composed custom order includes a
      calendar view and is hidden otherwise, and a stored calendar
      reference on a composition without calendar views is kept
      unchanged and saved back as is. Verify with widget tests
      (`test/features/alarms/presentation/widgets/chromecast_settings_sheet_test.dart`
      extended): the picker is hidden for a composition without
      calendar views, appears when a calendar view is added,
      disappears when none remains, and a hidden picker saves the
      stored reference unchanged

- [x] 8.7 Load bus data on the single-panel preview render: the
      preview handler resolves the bus panels' data through the
      board service's loaders — departures for the schedule, the
      map board, and the progress — with the configured bus stop,
      the same source the cast path uses, so the bus views'
      previews show what the board renders; with no stop
      configured the panels render their no-data state instead of
      failing. Verify with app and display tests: a schedule,
      bus-map, and progress preview render with the configured
      stop's data, and with no stop configured each answers 200
      rendering the panel's no-data state
- [ ] 8.8 Cache the preview renders: the single-panel render stores
      each rendered PNG keyed by panel and calendar parameter and
      serves the stored image for a short TTL (5 minutes), so
      repeated builder fetches neither re-render on the Pi nor
      repeat the upstream weather and bus calls; the first request
      after expiry re-renders, and the calendar parameter keeps
      different calendars' previews apart. Verify with app tests:
      two preview requests within the TTL render once and serve
      the stored bytes, a request after the TTL re-renders, and
      two calendars' preview requests are cached apart
- [ ] 8.9 Expand preset builder previews full-screen: the shared
      expandable preview widget (task 3.1) is generalized from
      media items to any image URL, and both the offered view tiles
      and the composed segment previews in the preset builder
      expand on tap to a dismissable full-screen view, leaving the
      add, reorder, and timing actions unchanged; a failing preview
      keeps its placeholder and does not expand. Verify with widget
      tests (`test/features/board/presentation/preset_builder_screen_test.dart`
      extended): tapping an offered view's preview expands it,
      tapping a composed segment's preview expands it, dismissing
      returns to the builder with the actions usable, and a
      placeholder preview does not expand

- [ ] 8.10.1 Remove the calendar type from the server: a migration
      drops the `type` column (amending `000012` while the change
      is unarchived, or a follow-up migration, whichever is
      cleaner against the already-applied migration), and the
      calendar API drops the `type` field from the create and
      update payloads, their validation, and the list and get
      views. Verify with migration and API tests
      (`server/internal/api/calendar_test.go` adjusted): the
      column and the field are gone, a payload carrying a `type`
      field is accepted with the field ignored, and the list
      answers name, range, content summary, and alarm associations
      without a type
- [ ] 8.10.2 Remove the calendar type from the app and ungate the
      per-date view: the model, draft, and API service drop the
      type, the builder loses its type selector, the list tiles
      lose the type badge, and every per-date view section — day,
      entry, ledger, random generator, render — renders for every
      calendar. Verify with widget and controller tests
      (`test/features/calendar/infra/calendar_api_service_test.dart`,
      `calendar_builder_screen_test.dart`,
      `calendar_screen_test.dart`, and
      `test/features/calendar/presentation/advent_view_test.dart`
      adjusted): the builder saves without a type, the list shows
      no type, an API answer carrying a type field parses with it
      ignored, and every calendar's per-date view shows all
      sections with the tools working

## 9. Integration verification

- [ ] 9.1 Run the full suites and smoke builds (`cd server &&
      GOCACHE=/tmp/go-build-cache go build ./... &&
      GOCACHE=/tmp/go-build-cache go vet ./... &&
      GOCACHE=/tmp/go-build-cache go test ./...` and `cd
      apps/pi_alarm_clock_mobile && flutter test && flutter
      analyze && dart format --output=none --set-exit-if-changed .
      && flutter build apk --debug`) and confirm green
- [ ] 9.2 Manual pass on a device: calendars show their alarm
      association, an alarm's board cast renders that alarm's
      calendar while the idle board shows no calendar content,
      thumbnails and expanded previews work across the window, an
      unassigned day previews its would-draw without recording it,
      the random proposal previews, applies only its covered
      dates, and is discardable, every calendar offers the full
      per-date toolset — day, entry, ledger, random generator, and
      render — with no calendar type anywhere in the window, the
      preset builder previews a chosen calendar's content and its
      bus views preview live data, and tapping any builder preview
      expands it full-screen, and the
      render workbench generates a clip for a chosen panel and date
      that previews in the app and casts full screen to the
      Chromecast once ready, with neither offered before the clip
      is ready and a failed render shown inline; after the
      morning's alarm has ended, opening the workbench for the
      same panel and date offers the alarm's cached clip ready for
      preview and cast without re-rendering

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill),
  run the spec-review skill on the artifacts, then run the archive
  workflow (`openspec-archive-change`).
