# Design

All thirteen defects were root-caused against the real code before this
change was written; the fixes below name the side of each boundary they
belong to. App paths are relative to
`apps/pi_alarm_clock_mobile/lib`, server paths to `server/`.

## Server-side fixes

### Chromecast device resolution (stop-all 400, display-board failure)

One root cause for both: the app legitimately sends an empty `deviceId`
(services_controller resolves only from `status.selectedDeviceId`) and
the server's fallback (`SelectedDevice()`) is empty until a
server-side Connect or Restore runs. Fix on the server, in one place:
`internal/api/chromecast.go`'s `chromecastDeviceID` falls back to the
first entry of `a.services.Chromecast.Devices()` before rejecting.
This covers stop, board display, and any future caller; the alarm stop
path (which always names its configured device) is unaffected. Reject
with the existing message only when zero devices are discovered.

### Kasa plug state after a switch

`internal/app/kasa.go`'s `switchPlug` calls `SetRelayState` but never
writes the new `On` back into the plug cache, so the app's
acknowledge-settle refetch (`_loadKasaPlugs`) re-reads the pre-switch
value and the toggle snaps back. Fix server-side: after a successful
switch, update the cached plug's `On` under the lock. No API shape
change — `GET /api/v1/devices/kasa/plugs` just starts telling the
truth. Extend `TestKasaServiceSwitchKnownPlugDispatches` to assert the
cache's `On` changed.

### Calendar config on a cold cache

`ConfigSettings()` (`internal/app/calendar_api.go`) reads the cached
config without resolving it; on a cold cache it returns
`entries: null` (and the default `adventImages` rather than the
configured one), and the app's concurrent first load (`Future.wait` of
config/day/advent) races the day call that warms the cache. Fix:
`ConfigSettings()` resolves the config the way `DayStatus` does, and
always projects a non-nil `Entries` slice. The app additionally
tolerates a missing list when parsing (`calendar_config_settings.dart`
treats null as empty) so an older server cannot break the screen.

### Audio volume read

There is no endpoint to read the current volume; the app's volume
slider therefore had nothing to seed from and defaulted to 100. Add
`GET /api/v1/audio/volume` returning the current Sonos volume (503
with the existing "no Sonos speaker connected" error when unavailable),
mirroring the shape of the volume PUT's acknowledgment. The app seeds
its slider from this on load.

### Optional Sonos on alarms (schema change)

Sonos is the only alarm settings group without an enabled flag, and it
is enforced as mandatory in the app form, the server validation
(unconditional `validateSonos`), and the fire path (the scheduler runs
the audio block unconditionally and `StartAudio` would fail on an
empty target).

- Schema: migration adds `sonos_enabled INTEGER NOT NULL DEFAULT 1` to
  the alarms table; existing alarms keep working. The existing
  `target_*`/`source_*` columns stay `NOT NULL` — a disabled Sonos
  stores empty strings, which is fine because validation is skipped.
- `internal/alarm/sonos.go`: `SonosSettings` gains
  `Enabled bool \`json:"enabled"\`` (absent means enabled, matching the
  migration default and keeping old clients working).
- `internal/app/alarm.go`: skip `validateSonos` when disabled, exactly
  like `validateHue`/`validateKasa`/`validateChromecast`.
- `internal/scheduler/scheduler.go` + `alarm_executor.go`: gate the
  audio leg on `a.Sonos.Enabled`; `StartAudio` no-ops when disabled,
  mirroring `StartLighting`.
- App: `Alarm.sonos` settings carry `enabled`; the editor's Sonos
  section becomes an enable/disable sheet like the other three devices
  (summary shows "Disabled"); validation no longer requires a group or
  station when disabled.

### Out of scope, deliberately

The `/api/v1/audio/*` endpoints play through the Sonos speaker — there
is no Pi-local playback engine, and this change does not add one. The
audio section's "does nothing" symptom is fixed by surfacing the
server's real error ("no Sonos speaker connected") and adding visible
success feedback, not by re-architecting audio.

## App-side fixes

### Server error text through to the user

`HttpException` today discards the server's response body, and
`widgets/shared/user_message.dart` collapses every HTTP failure into
"The alarm clock server returned an error." — hiding useful messages
like "deviceId is required". Carry the server's `error` field on the
exception when the API client throws it, and have `userMessage` prefer
it over the generic sentence. Raw exception text and stack details stay
excluded; only the server's own message is shown.

### Services screen state truth

- Volume: `_loadAudioStations`-equivalent load also fetches the new
  volume read and seeds the acknowledged value; the slider's
  while-unknown fallback changes from 100 to 0.
- Hue: `_loadHue` also calls the existing `getHueLights()`; the
  section shows the loaded on/off state (the On/Off controls reflect
  it) and seeds brightness from the lights, with the while-unknown
  fallback at 1.
- Audio feedback: on a successful station play the section shows a
  now-playing line; a successful stop clears it. The section's doc
  comments stop claiming Pi-local playback.
- Kasa needs no app change beyond the server fix; the existing
  acknowledge-settle refetch then settles correctly.

### Alarm deletion

The whole pipeline already exists (`AlarmController.delete`,
`DELETE /api/v1/alarms/{id}`); only the UI lacks the affordance. Add a
delete action to the alarm list item wired through the shared
`confirmDestructive` helper, dispatching `controller.delete` on
confirm. No server work.

### One-off alarm dates

The app sends `date` as `YYYY-MM-DD`; the server's `Alarm.Date` is a
`*time.Time`, which JSON-decodes only as RFC3339. Fix app-side in
`alarm.dart`'s `toJson`: emit `<date>T00:00:00Z` built from the date
components (a bare `toIso8601String()` would produce an offset-less
local string Go also rejects). The read path already tolerates the
server's format.

### Firing alarm: appears by itself, and stops blocking

Two defects, both in the home feature:

- Automatic appearance: firing state is computed only inside
  `HomeController.load()` (bootstrap, pull-to-refresh, retry).
  Give the controller a periodic tick (`Timer.periodic`, 15 seconds,
  matching the server scheduler's own interval) that re-runs
  `_updateFiringAlarm` against the cached alarm list using the
  already-injected `Clock` — no network traffic per tick. The timer
  starts with the controller and is cancelled on dispose. Pull-to-
  refresh keeps refreshing the list; the tick only re-evaluates the
  window. The cache has one freshness gap: `HomeController` holds its
  own copy of the alarm list and `AlarmController` — a separate
  provider — never refreshes it, so a tick alone would re-evaluate
  the startup-time list forever and an alarm saved in the app would
  never fire its panel until a manual refresh (found in manual
  testing). So `HomeController` gains `replaceAlarms`, and the
  bootstrap wires `AlarmController`'s listener to it: every load,
  save, and delete on the alarms tab refreshes the home cache at
  once. The panel then appears for app-created alarms without a
  reload, and a delete clears a firing presentation. Limitation
  accepted: alarms created from another client appear only after the
  next refresh — an authoritative server-side firing endpoint is a
  larger contract change and stays out of scope.
- Panel, not takeover: `FiringAlarmTakeover` becomes a panel that
  renders above the dashboard instead of replacing it
  (`home_screen.dart` no longer early-returns; the dashboard stays
  visible and all tabs stay usable). Restyle from
  `errorContainer`/`onErrorContainer` to
  `primaryContainer`/`onPrimaryContainer` — error colors return to
  their proper job of marking per-service failures. The stop control
  stays dominant (full-width, large touch target) and the expandable
  per-service rows keep their behavior. The controller's visibility
  logic (`isAlarmFiring`, dismiss-when-fully-stopped,
  stays-while-partial) is unchanged.

### Revoke feedback

`PairedDevicesController.revoke` returns `Future<bool>` (true when the
server acknowledged), mirroring the other acknowledged mutations. The
section awaits it and shows the shared success snackbar on success and
keeps the inline error on failure. For the device in use, the revoke
confirmation already warns of the consequence; after confirmation the
app shows the sign-out explanation as it routes to pairing (the
unauthorized handler's routing is unchanged).

## Testing

Server: table-driven tests per fix — the Kasa cache assertion, a
chromecast handler test for the fallback (and the no-devices 400), a
fresh-service calendar config test asserting non-nil entries, an audio
volume handler test, and sonos-disabled coverage through validation,
the executor, and a repository round-trip of `sonos_enabled`.

App: follow the flutter-test-conventions skill — fakes with
per-endpoint errors, counters, and last-args capture; every error
state gets a failing-fake test. New coverage: sliders seeded from
loaded state (and minimum while unknown), Hue on/off reflecting loaded
state, delete confirmation both ways, Sonos-less alarm save and fire,
one-off date round-trip, the tick making the panel appear without a
load, the panel rendering above the dashboard, revoke success/failure
feedback, and a null-entries config parse. `home_screen_test.dart`'s
takeover assertions change shape with the panel redesign (the
dashboard is now visible during firing, not replaced).
