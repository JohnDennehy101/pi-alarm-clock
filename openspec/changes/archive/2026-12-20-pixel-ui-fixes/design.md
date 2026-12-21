# Design

## Context

See proposal.md for motivation. Current state, confirmed by reading the code:

- **Kasa labels**: `AlarmStopTarget.label` (`lib/features/home/domain/models/alarm_stop_target.dart`)
  renders Kasa rows as `'Kasa plug $plugId'` — the raw device ID.
  `HomeController._stopTargetsFor` builds these targets from
  `alarm.kasa.plugIds`. The friendly name already exists client-side:
  `KasaPlug.alias` from `GET /api/v1/devices/kasa/plugs`
  (`DevicesApiService.getKasaPlugs`), which is what the alarm form's Kasa
  sheet and the services screen display.
- **Vertical position**: `MainScaffold` is a bare `Scaffold(body:
  navigationShell)` with no AppBar, and `HomeScreen` / `ServicesScreen`
  render `RefreshIndicator` roots with fixed top padding and no `SafeArea`.
  `AlarmsScreen` already wraps its body in `SafeArea`. On edge-to-edge
  Android (enforced from Android 15 / targetSdk 35, which current Flutter
  targets), content draws under the status bar and display cutout — the
  Pixel symptom.
- **App identity**: Android `AndroidManifest.xml` has
  `android:label="pi_alarm_clock_mobile"` and stock Flutter `ic_launcher.png`
  mipmaps; the pre-Android-12 launch background
  (`res/drawable/launch_background.xml`) is plain white. iOS
  `CFBundleDisplayName` is "Pi Alarm Clock Mobile" with stock AppIcon and
  LaunchImage assets. No icon/splash tooling is in `pubspec.yaml`.

## Goals / Non-Goals

**Goals:**
- Stop rows name Kasa plugs by alias, resolved client-side from the existing
  plugs endpoint, with a generic fallback when unresolvable.
- Home and services tab content laid out inside system safe areas, matching
  the pattern `AlarmsScreen` already uses.
- Alarm-clock launcher icon, "Pi Alarm Clock" display name, and branded
  launch screen on both platforms.

**Non-Goals:**
- Server or API changes — the plugs endpoint already returns `alias`.
- Restyling screens beyond inset handling; no layout redesign.
- The server deploy flow (`server/deploy/`) is untouched.

## Decisions

**1. Resolve plug aliases in `HomeController`, not on the server.**
Inject `DevicesApi` into `HomeController`; when an alarm begins firing (or on
`load()`), fetch `getKasaPlugs()` and keep an id→alias map. Extend
`AlarmStopTarget` with an optional display name for Kasa targets; `label`
becomes the alias when present, else a generic `'Kasa plug'` — never the raw
ID. The target `key` stays `kasa:$plugId` so stop-call identity and
per-target state tracking are unchanged. Alternative considered: have the
server join aliases into the alarm response — rejected because it changes
the API contract and the alarm payload for a purely presentational concern,
and the client already fetches the plug list elsewhere.

**2. Per-screen `SafeArea`, following the existing `AlarmsScreen` pattern.**
Wrap `HomeScreen` and `ServicesScreen` roots in `SafeArea` (the same
`Scaffold(body: SafeArea(...))` shape `AlarmsScreen` uses) rather than
wrapping `navigationShell` in `MainScaffold`. Alternative considered: one
`SafeArea` in `MainScaffold` — rejected because detail routes with their own
AppBars live outside the shell, and a shell-level wrap risks double-inset
interactions with screens that already handle insets; per-screen matches the
codebase's established convention and keeps the diff reviewable.

**3. `flutter_launcher_icons` for icons; hand-edited launch screens.**
Add `flutter_launcher_icons` as a dev dependency, generating Android
mipmaps (including adaptive-icon layers) and the iOS AppIcon set from two
prepared 1024×1024 sources in `apps/pi_alarm_clock_mobile/assets/icon/`
(derived from the user-provided `alarm-clock.png`, a red twin-bell alarm
clock):
- `alarm-clock-full.png` — artwork at 78% width on the app seed-color
  (`#456B85`) background, opaque (iOS AppIcon forbids alpha); used as
  `image_path` for iOS and legacy Android, and as the source for the iOS
  LaunchImage.
- `alarm-clock-adaptive-foreground.png` — artwork at 52% width, centered,
  transparent; used as `adaptive_icon_foreground` with
  `adaptive_icon_background: "#456B85"`. Verified by rendering against a
  strict 61%-diameter circle mask (Android's guaranteed safe zone): all
  artwork — handle, bells, feet — survives the most aggressive circular
  mask.
Launch screens are hand-edited rather than adding `flutter_native_splash`:
Android 12+ derives its system splash from the launcher icon automatically;
pre-12 `launch_background.xml` gains a centered icon bitmap item; iOS
LaunchImage PNGs are replaced with the icon on a matching background.
Alternative considered: `flutter_native_splash` for both platforms — rejected
to keep the dependency count at one and because the hand edits are small and
stable. Display names: Android `android:label` → "Pi Alarm Clock"; iOS
`CFBundleDisplayName` → "Pi Alarm Clock".

## Risks / Trade-offs

- [Alias fetch fails or a plug is missing from the list] → rows fall back to
  the generic "Kasa plug" label; stop calls still use the stored plug ID, so
  stopping is unaffected.
- [SafeArea bottom inset double-pads above the NavigationBar] → follow
  `AlarmsScreen`'s exact existing configuration so all three tabs behave
  identically; verify visually on the Pixel.
- [Generated icon assets look wrong at some density] → `flutter_launcher_icons`
  output is deterministic from the source PNG; review generated mipmaps
  before committing, and keep the source PNG in the repo for regeneration.
- [Icon artwork] → provided by the user at
  `apps/pi_alarm_clock_mobile/assets/icon/alarm-clock.png`; the pipeline works
  with any source, so artwork can be swapped without code changes.

## Migration Plan

Not applicable — mobile app changes ship with the next app build; no server
deploy, no data migration. Rollback is reverting the app commit.
