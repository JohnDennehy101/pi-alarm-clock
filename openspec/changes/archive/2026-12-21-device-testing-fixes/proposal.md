# Proposal

## Why

Manual testing on the Pixel and a live alarm firing on 2026-12-21
surfaced a batch of issues: two screens render under the system cutout,
the video render controls overflow on a narrow screen, the board
window's preset usage label miscounts presets used as alarm intros, the
board window's tap-to-apply and active-preset behavior contradicts the
per-alarm preset model, haptic feedback is not configurable, and the
fired alarm itself misbehaved — the Sonos target no longer resolved, the
Hue wake-up ramp never brightened, and the Chromecast receiver dropped
to its backdrop mid-session.

## What Changes

- **Safe-area layout**: the Manage tab shell (segmented control plus the
  board and calendar sub-views) and the settings screen keep their
  content clear of the status bar and display cutout; the services
  sub-view's existing inset is adjusted so it is not applied twice.
- **Responsive video render controls**: the render section's panel,
  date, and render-button row stacks vertically on narrow screens
  instead of overflowing horizontally.
- **Preset usage label**: the board window's per-preset usage count also
  counts alarms that reference the preset as their board intro, not only
  as their board timeline preset.
- **Preset preview replaces tap-to-apply**: the board window's preset
  list no longer applies a preset to the live board on tap and no
  longer shows an active-preset indicator. Instead, each preset gains a
  preview that steps through its composition on the phone — every step
  shown as its live-rendered view with its duration and refresh labels —
  plus an explicit test action that casts the preset to the Chromecast
  for manual testing between alarms. Presets are applied to real
  displays per alarm through the alarm editor.
- **Configurable haptics**: a device-level haptics setting in the
  settings window that gates all haptic feedback on the device, a
  per-alarm on/off override with a start delay offset in the alarm
  editor, and a haptic when an alarm starts firing (while the app is
  alive). Closed-app vibration is explicitly out of scope and planned
  as a separate change.
- **Stop window shows the alarm's configured targets**: the firing
  alarm panel's expandable stop rows currently show a generic "Audio"
  backstop row alongside a generic "Sonos" row and generic
  "Hue lights"/"Chromecast" labels. The rows instead mirror the firing
  alarm's configuration — the configured Sonos speaker or group by
  name, each configured Kasa plug by name, the configured Chromecast
  device by name, and one Hue row naming the configured lights — and
  services not configured on the alarm get no row. The Hue row calls
  the existing all-lights-off endpoint (accepted trade-off: it turns
  off every bridge light, not only the alarm's).
- **Advent set-entry image picker fix**: in the advent calendar view,
  the set-entry dialog's Pick image action opens the media library
  sheet on the nested shell navigator, so the sheet renders underneath
  the dialog and the dialog's barrier blocks it — picking an image is
  impossible. The sheet is shown on the root navigator so it presents
  above the dialog. This restores the behavior the main
  `calendar-management` spec already requires (bug fix, no delta).
- **Wake-up ramp integrity (server)**: festive ceremony lighting must
  not overwrite the wake-up lighting ramp's final state when both drive
  the same Hue lights during one alarm.
- **Board cast receiver stability (server)**: the Chromecast receiver
  must not drop to its backdrop mid-session during a board display
  window.
- **Manual step (no code)**: re-select the alarm's Sonos target group in
  the alarm editor — the stored group ID no longer exists on the
  network, which is why audio never started on 2026-12-21.

## Capabilities

### New Capabilities

- `alarm-firing`: server-side behavior when an alarm fires — wake-up
  lighting ramp integrity against concurrent festive lighting, board
  cast receiver stability across the display window, and per-service
  failure isolation.

### Modified Capabilities

- `alarm-stop`: the expandable stop rows mirror the firing alarm's
  configured targets by name and omit unconfigured services.
- `app-usability`: new requirement that screen content clears system
  insets; the key-action haptics requirement is modified to be gated by
  the device-level setting, and a new requirement makes firing haptics
  configurable per device and per alarm.
- `board-management`: preset usage visibility counts board intro
  references; the tap-to-activate requirement is removed and replaced by
  a manage-only preset list with a step-through preset preview and an
  explicit test cast.
- `calendar-management`: the video render section's controls remain
  usable on narrow screens by stacking.

## Impact

- **App**: `manage_screen.dart`, `settings_screen.dart`,
  `services_screen.dart` (inset adjustment), `video_render_section.dart`,
  `board_screen.dart` (usage counting, preset list wiring),
  `presets_section.dart`, a new preset preview view, the alarm editor
  (haptics section), the settings screen (haptics section), the home
  controller (firing haptic trigger and stop-target resolution), the
  firing alarm panel and stop-target model, `advent_view_screen.dart`
  (picker navigator fix), and local preference storage for haptics
  config.
- **Server**: `internal/app/hue.go` / `internal/app/hue_festive.go`
  (ramp vs festive restore), `internal/app/chromecast.go` (receiver
  keepalive), plus their tests.
- **No API or schema changes**: haptics configuration is stored
  per-device on the phone, so the server's alarm schema is untouched and
  the app's alarm-settings parity is unaffected.
