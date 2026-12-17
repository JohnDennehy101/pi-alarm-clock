# Tasks

## 1. Server: media and calendar storage

- [x] 1.1 Add migration `000011_media_and_calendars` (up/down): the
      `media_items` table (id, name, file path, thumbnail path, byte
      size, created at), the `calendars` table (id, unique name,
      inclusive start/end dates), `calendar_pool` (calendar, media,
      position), `calendar_entries` (calendar, date, nullable media,
      message; keyed by calendar and date), `calendar_assignments`
      (calendar, date, media; keyed by calendar and date), and a
      single-row `calendar_settings` table holding the active
      calendar — every media reference and the active pointer use
      `ON DELETE RESTRICT`. The up migration imports existing state:
      every image file under the resolved advent directory becomes a
      media row with a generated thumbnail, an `Advent` calendar is
      created with the configured (or default Dec 1–24) range and
      the imported images as its pool, the YAML entries and the
      current season's ledger JSON import with references to
      matching media rows (an entry naming a missing file keeps its
      message with no media link), and the active pointer is set to
      it. Verify with migration and repository tests: up leaves the
      imported calendar, pool, entries, and assignments as rows with
      the active pointer set; down drops the new tables and leaves
      the YAML and ledger files untouched
- [x] 1.2 Add a media repository: list (with the calendars
      referencing each item), insert (storing the original
      normalised to the board canvas and a generated thumbnail under
      the media data directory), and delete (refused by the database
      when any calendar references the item). Add a calendar
      repository: list (with active flag and content summary),
      create, update, delete, activate, and per-calendar content
      reads/writes (entries, assignments, day resolution inputs).
      Verify with repository tests
      (`server/internal/database/`): media CRUD round-trips with
      reference counts, a referenced media delete is refused, and
      calendar CRUD plus content mutations round-trip through the
      tables

## 2. Server: media and calendar API

- [x] 2.1 Add the media listing and serving: `GET /api/v1/media`
      lists every item with its preview URL and referencing
      calendars, and the existing media server serves library
      originals and thumbnails under `/media/` (same pattern as the
      existing `/display/` file serving). Verify with API tests
      (`server/internal/api/`): a listing answers items with their
      reference info, and a library original and its thumbnail are
      fetchable from the media server
- [x] 2.2 Add the media upload endpoint: `POST /api/v1/media`
      accepts a multipart image upload and stores it through the
      media repository, rejecting an unsupported or over-cap file
      with a named explanation. Verify with API tests
      (`server/internal/api/`): an upload round-trips into the
      listing with a served preview, and a bad upload is rejected
      with the reason and stores nothing
- [x] 2.3 Add the media delete endpoint: `DELETE /api/v1/media/{id}`
      answers 409 naming the referencing calendars when the database
      refuses the delete, 204 otherwise. Verify with API tests
      (`server/internal/api/`): a referenced delete answers 409
      naming the calendar and keeps the item, while an unused delete
      answers 204 and removes the item and its files
- [ ] 2.4 Replace the calendar endpoints with the calendar-scoped
      surface: `GET /api/v1/calendars` (list with active flag and
      content summary), `POST /api/v1/calendars`, `PUT
      /api/v1/calendars/{id}`, `DELETE /api/v1/calendars/{id}` (409
      while the calendar is active), `POST
      /api/v1/calendars/{id}/activate`, `GET
      /api/v1/calendars/{id}/day?date=`, `POST|DELETE
      /api/v1/calendars/{id}/entries/{date}` (entry carries a
      `mediaId`), and `GET|PUT
      /api/v1/calendars/{id}/assignments`. Validation rejects an
      empty name, an inverted date range, and an unknown media ID,
      naming the offending field. The old `/calendar/config*`, day,
      entry, and assignment endpoints are removed. Verify with API
      tests (`server/internal/api/calendar_test.go` reworked):
      calendar CRUD round-trips with validation errors naming
      fields, activation is reflected in the list, the active
      calendar cannot be deleted, and the day/entry/assignment calls
      scope to the addressed calendar

## 3. Server: content resolution against the active calendar

- [ ] 3.1 Rework `CalendarService` to resolve content from the
      repositories instead of the YAML: a date inside the active
      calendar's range resolves pinned entry first, then an existing
      assignment, then a no-repeat shuffle draw from the calendar's
      pool recorded as an assignment row; a date outside the range
      resolves to no content so the board panels render their
      existing off-season fallbacks. The YAML file keeps only the
      theme, grid, and Hue styling sections — its advent range,
      image directory, and entries sections are no longer read.
      Verify with app tests (`server/internal/app/calendar_test.go`
      reworked): a pinned entry wins, a drawn assignment is recorded
      once and repeats on re-read, a pool-exhausted date resolves
      without content, an out-of-range date resolves to no content,
      and `DayContent` follows the active calendar after activation
      changes
- [ ] 3.2 Confirm the board panels and video render keep their
      behavior through the reworked service: the four calendar
      panels and the reveal video render consume the same
      `CalendarService` interface, so no board code changes. Verify
      with the existing board panel tests
      (`server/internal/app/board_cast_walk_test.go` and the
      calendar storyboard/video tests) running green without edits,
      plus one new app test asserting the reveal panel renders the
      active calendar's imported content end to end

## 4. Mobile: media library

- [ ] 4.1 Add the media models and API service calls (list, upload
      as multipart, delete) with parsing of the item's preview URL
      and referencing calendars, and add the `image_picker`
      dependency with its platform setup. Verify with API service
      tests (`test/features/calendar/infra/calendar_api_service_test.dart`
      or a sibling media service test): the listing parses items with
      reference info, an upload posts multipart and adopts the
      acknowledged item, and a delete surfaces the 409 explanation
- [ ] 4.2 Build the media library screen (replacing the old media
      subpage): a thumbnail grid served from the media server, each
      item's link state shown (referenced calendars or
      unreferenced), an upload action that picks an image from the
      device and uploads it with inline explanation on refusal, and
      a delete action with confirmation, no delete offered for a
      referenced item, and a 409 explained inline. Verify with
      widget tests (a new
      `test/features/calendar/presentation/media_library_screen_test.dart`):
      the grid renders acknowledged items with their link state,
      uploading adopts the acknowledged item into the grid, a
      referenced item offers no delete, an unused item deletes after
      confirmation, and a rejected upload is explained inline
      without clearing the grid

## 5. Mobile: calendar list and builder

- [ ] 5.1 Rework the calendar feature's models and controller for
      the new surface: calendar list items (name, range, content
      summary, active flag), calendar create/update payloads (name,
      range, ordered pool of media IDs), activation, and per
      calendar day/entry/assignment calls carrying `mediaId`. The
      old config-images, filename-based entry, and filename-based
      assignment calls are removed. Verify with controller tests
      (`test/features/calendar/application/calendar_controller_test.dart`
      reworked): list loads with the active flag, activation adopts
      the acknowledged list, create/update post the composed
      payload and adopt the acknowledged calendar, and the delete
      refusal (409 for the active calendar) surfaces as an
      actionable error
- [ ] 5.2 Rebuild the calendar window's main screen as the calendar
      list: calendar tiles showing name, date range, and content
      summary, the active calendar identified with tap-to-activate
      following the acknowledged response, edit/delete actions per
      tile (delete hidden for the active calendar, confirmation
      retained), a create action opening the builder, and entry
      points to the media library and to a calendar's advent view.
      Remove the day section, entry section, and assignment section
      from this screen. Verify with widget tests
      (`test/features/calendar/presentation/calendar_screen_test.dart`
      reworked): tapping a calendar activates it with the active
      indicator following the acknowledged list, the builder opens
      from the create action, the active calendar offers no delete,
      an inactive calendar deletes after confirmation, and the
      window's first load renders without error against an empty
      server
- [ ] 5.3 Build the calendar builder screen (full route, create and
      edit variants): name field, start and end date pickers, and
      the target content as a pool picked from the media library
      with inline upload, reorderable, prefilled from the stored
      calendar in edit mode. Guard the save: an empty name, an
      inverted range, and an empty pool are explained locally
      without a request. Verify with widget tests (a new
      `test/features/calendar/presentation/calendar_builder_screen_test.dart`):
      a composed calendar saves and appears in the list, edit mode
      prefills name, range, and pool, an invalid state is explained
      without a request, and pool picks are uploaded and retained
      through reorder

## 6. Mobile: advent view

- [ ] 6.1 Build the advent view (a pushed route addressed to a
      calendar): the existing day browser, entry editor, and
      assignment ledger moved here with the day/entry/assignment
      calls scoped to the chosen calendar, and every image field
      replaced by a media picker over the library (with upload).
      The seasonal video render section (with its polling
      lifecycle) moves here from the retired media subpage. Verify
      with widget tests (a new
      `test/features/calendar/presentation/advent_view_test.dart`
      reworked from the current screen tests): the day view follows
      the acknowledged day, an entry pins with a picked media item,
      an assignment saves with a picked media item, the render
      status polls and settles as before, and the view is reachable
      only from a calendar tile

## 7. Integration verification

- [ ] 7.1 Run the full suites and smoke builds (`cd server &&
      go test ./... && go vet ./...` and `cd apps/pi_alarm_clock_mobile
      && flutter test && flutter analyze &&
      dart format --output=none --set-exit-if-changed . &&
      flutter build apk --debug`) and confirm green, including the
      reworked calendar window, builder, media library, and advent
      view tests replacing the removed day/entry/assignment and
      media subpage tests
- [ ] 7.2 Manual pass on a device: the calendar window lists
      calendars with the active one identified, a created calendar
      round-trips with its range and pool, media uploaded from the
      device appears in the library and is usable as calendar
      content, deleting a referenced media item is refused with the
      calendar named, the advent view pins entries and assignments
      with picked media and renders the video, and the board's
      calendar panels display the active calendar's content

## Workflow follow-up

- After implementation, review the diff (review-and-commit skill),
  run the spec-review skill on the artifacts, then run the archive
  workflow (`openspec-archive-change`).
