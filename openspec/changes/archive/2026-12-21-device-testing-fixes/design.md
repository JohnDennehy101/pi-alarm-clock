# Design

## Context

See proposal.md for motivation and the spec deltas for the behavior
contract. The constraints that shape the approach:

- The app observes alarm firing through the home controller's polling,
  which already drives the firing-alarm panel; there is no push channel.
- Nested `SafeArea` widgets double-apply the media-query padding, so
  insets must be applied at exactly one level per screen.
- The Hue bridge serializes requests through a client mutex, but the
  mutex does not arbitrate which writer wins — the 2026-12-21 firing
  showed festive lighting's snapshot-restore overwriting the wake-up
  ramp's final brightness with a stale mid-ramp snapshot.
- `server/third_party/` (vendored go-chromecast) is off-limits; any
  receiver-stability fix must live in `internal/app/chromecast.go`.

## Goals / Non-Goals

**Goals:**
- One-level safe-area insets on the Manage shell and settings screen.
- Render controls that stay usable at phone widths.
- Preset usage counts and a preset preview (step-through with timing
  labels plus explicit test cast) replacing tap-to-apply.
- Per-device, per-alarm configurable firing haptics with no server
  schema change.
- A wake-up ramp that always reaches its target, and a board cast that
  holds the receiver for the whole window.

**Non-Goals:**
- Closed-app vibration (foreground service, exact alarms) — a separate
  follow-up change.
- Removing the server's preset-apply endpoint or active-preset tracking.
- Surfacing server-side alarm errors in the app (the Sonos group
  failure is handled by a manual re-select step).
- Changes to the vendored chromecast library.

## Decisions

### Picker sheet presents above the set-entry dialog

`_editEntry` shows the set-entry dialog with `showDialog`, which
defaults to the root navigator; `_pickMedia` called
`showModalBottomSheet` with the screen's context, which resolves to the
nested shell navigator under GoRouter's `StatefulShellRoute` — so the
sheet was pushed below the dialog and the dialog's barrier blocked it.
The fix is `useRootNavigator: true` on the sheet, presenting it above
the dialog on the same navigator. Alternative considered: closing the
dialog before picking and reopening it after — rejected, it loses the
entry's in-progress edits and complicates the flow. This restores the
main spec's existing Advent-assignments requirement; no delta.

### Stop rows mirror the firing alarm's configured targets

`_stopTargetsFor` currently always emits a generic Audio backstop row
plus generic Sonos/Hue/Chromecast rows. It instead emits one row per
configured target, named as the alarm settings name it:

- **Sonos** — the alarm's configured speaker or group, resolved by name
  from the Sonos groups/speakers listing. A group target's row calls
  the group stop endpoint plus the audio backstop (one row, one
  outcome); a speaker target's row calls the audio backstop alone,
  since speakers have no stop endpoint. No separate generic Audio row
  is ever shown — the backstop is folded into the Sonos row's call.
- **Kasa** — one row per configured plug, named via the alias refresh
  the home controller already performs on firing.
- **Chromecast** — the alarm's configured device, resolved by name from
  the Chromecast devices listing; the row calls the board stop with the
  alarm's device ID.
- **Hue** — one row naming the alarm's configured lights, calling the
  existing all-lights-off endpoint. Accepted trade-off (confirmed with
  the user): it turns off every bridge light, not only the alarm's;
  per-light rows would need a new server endpoint and were declined.

Name resolution mirrors the Kasa alias pattern from the pixel-ui-fixes
change: fetch the device listings when the alarm starts firing, fall
back to generic service labels when a listing fails, and keep target
identity on the configured IDs so in-flight and outcome state survive
renames. Services not configured on the alarm emit no row. Stop-all
calls each shown row's call and nothing else.

### Safe-area at the shell level

Wrap `ManageScreen`'s column in a single `SafeArea` so the segmented
control and every sub-view (services, board, calendar) are inset once,
and remove `ServicesScreen`'s own `SafeArea`, which would otherwise
double-pad inside the shell. `SettingsScreen` gets its own `SafeArea`
matching the `AlarmsScreen` pattern. Alternative considered: per-sub-view
`SafeArea` — rejected because the shell's segmented control also needs
the inset and per-view wrapping misses it.

### Responsive render controls via LayoutBuilder

`video_render_section.dart` measures its width with a `LayoutBuilder`:
below a fixed breakpoint the panel/date/render controls stack in a
`Column`, at or above it the existing `Row` is kept. The breakpoint is a
named constant chosen so a Pixel portrait width (~412dp) stacks.
Alternative considered: `Wrap`/`Flow` — rejected because it reflows
unpredictably mid-row instead of giving a deliberate stacked layout.

### Usage counting stays app-local

`_presetUsage` in `board_screen.dart` additionally matches
`alarm.chromecast.boardIntro == preset.name` (exact name match, the same
semantics the intro dropdown uses). Alternative considered: computing
usage server-side — rejected; it would expand the API for a display
concern.

### Preset preview replaces tap-to-apply

The board window stops wiring preset row taps to the apply call and
stops rendering the active-preset indicator. Manual testing between
alarms moves into a per-preset preview: a step-through view that shows
each segment's live-rendered view — reusing the preview URLs the
timeline response already carries, the same ones the preset builder
uses — with the segment's timing label (`BoardPresetSegment.timingLabel`,
falling back to the view's default timing from the catalog when the
segment has no override), navigable previous/next with a step position
indicator. The preview carries an explicit "test on Chromecast" action
that reuses the existing order endpoint (`setTimelinePresetOrder`) so
the idle board casts the preset — a deliberate button, not a row-tap
side effect. No new server endpoint is needed for any of this.
Alternative considered: keeping tap-to-apply — rejected by the user as
confusing; an idle-board selector — rejected in favour of the preview.

### Haptics config is device-local

Device-level master switch and per-alarm override + start delay are
stored in local preferences (per-alarm entries keyed by alarm ID), not
in the server's alarm schema. Rationale: the request is explicitly
per-device configuration; server fields would sync across devices and
require schema + parity work. Alarm-settings parity is unaffected
because the server schema is unchanged. Alternative considered: server
alarm fields — rejected for the per-device intent.

The master switch gates **all** haptics on the device, including the
existing key-action haptics (stop tap, toggles, saves) — resolved with
the user. The firing haptic dispatches from the home controller's
existing firing transition observation, gated by the master and the
alarm's override, delayed by the alarm's offset via a timer.
Limitation: while the app is backgrounded and suspended, the haptic
fires late (on resume); the spec records app-alive-only behavior.

### Festive lighting excludes the firing alarm's lights

The wake-up ramp owns the lights it drives during a firing: festive
ceremony lighting excludes the firing alarm's Hue light IDs (passed
through from the executor into the board cast's festive start), so its
snapshot-restore can never overwrite the ramp's final state.
Alternatives considered: compare-and-restore (festive restores only
lights it still owns) — rejected, still races any other writer;
sequencing festive after the ramp — rejected, changes the ceremony's
timing contract.

### Receiver stability: diagnosis (2026-12-21 logs), then fix in app/chromecast.go

**Diagnosis — the premise is not supported by the logs.** The task
assumed the receiver app exits before the ~9-minute preventive restart
("already on backdrop at each restart"). The 2026-12-21 firing logs
(board session 07:01, 75-minute window) show otherwise:

- Every frame load in the window was acknowledged. `loadAndWait`
  (10s timeout) validates each load, so an app that had exited would
  fail the next load within one refresh cycle with a logged
  `refreshing board failed` plus a mid-period reconnect/relaunch.
  None appear in 75 minutes.
- At the first three restarts (07:12:25, 07:21:25, 07:31:25) the
  newly-connected client's connect-time status — fetched by
  `Application.Start` → `Update` and relayed to the event watcher —
  still showed the Default Media Receiver running, 11m12s, 8m40s and
  9m39s after its launch. The `backdrop`/`closed` lines at those
  timestamps are the restart's own `Stop()` taking effect, not
  evidence of a prior exit.
- At the later restarts those lines are absent, which fits a
  sub-second race between the `Stop()` taking effect and the new
  connection's status fetch. A fixed idle-timeout model requiring
  prior death contradicts the first three restarts (an app alive at
  9m39s post-launch cannot be followed by one dead at 9m40s under a
  fixed timeout), so prior death is not the parsimonious reading.

**What the logs do show:** every preventive restart blanks the board
to backdrop for the relaunch duration — 20-21s at the first three
restarts, 4-6s at the later ones (~80s across the window) — because
`Stop()` kills a healthy app and the render + LAUNCH round-trip runs
before the next frame displays. The restart timer also decouples from
the actual app launch: the 07:03:00 video load reset `lastLaunched`,
so the first restart came 11m12s after launch.

**Implication for the fix:** keep the media session actively playing
so the device's backdrop timer never arms (the vendored `QueueLoadURL`
slideshow-queue load, added in 32e5b19 but never wired into
`Client.LoadImage`, reports PLAYING), drop the blind fixed-interval
kill, and resume within a bounded time if the app does exit. Residual
ambiguity — brief deaths inside the blind window before the later
restarts cannot be excluded from logs alone — is settled by on-device
observation in the verification task; the fix direction is the same
under either reading. The vendored library is not modified.

## Risks / Trade-offs

- [Firing haptic can fire late when the app is backgrounded] → recorded
  in the spec; closed-app support is the follow-up change.
- [Festive glow no longer shows on the alarm's own Hue lights during an
  alarm intro] → accepted trade-off to protect the ramp; the festive
  lights that are not alarm-driven still glow.
- [Receiver-stability fix may need on-device iteration] → diagnosis
  task precedes the fix; verification on the Pixel and TV is a task
  gate.
- [Orphaned per-alarm haptic prefs when an alarm is deleted and
  recreated under a new ID] → entries are keyed by alarm ID and ignored
  when no alarm matches; cleanup is optional.
- [Preview images are live renders, so a step's preview reflects now,
  not the alarm-time content] → acceptable for a testing tool; the
  labels carry the timing contract.

## Migration Plan

- App changes ship with the next debug/release APK build; no data
  migration (haptics prefs are new local keys).
- Server changes deploy via `server/deploy/deploy.sh`, which builds from
  the working tree; no cert or data rotation is involved.
- Manual step for the user: re-select the alarm's Sonos target group in
  the alarm editor (the stored group ID no longer exists on the
  network).
- Rollback: revert the change's commits and redeploy the previous
  server image; the app keeps working against the old server because no
  API changes are introduced.

## Open Questions

None — the haptics master scope (gates all haptics) and the idle-board
testing story (preset preview plus explicit test cast) were resolved
with the user during planning.
