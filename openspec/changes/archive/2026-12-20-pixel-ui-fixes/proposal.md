# Proposal

## Why

Testing on a real Android Google Pixel device surfaced three remaining UI
defects: the stop-alarm view labels Kasa plugs with their long raw device IDs
instead of the friendly names shown everywhere else, screen content sits too
high vertically (drawn under the status bar / display cutout), and the app
still ships the default Flutter icon and a package-name display label. These
are the last polish items before the app feels finished on a real phone.

## What Changes

- **Kasa plug names on the stop-alarm view**: the firing-alarm panel's
  per-service stop rows identify each Kasa plug by its display name (alias,
  for example "Christmas lights") — the same name the add-alarm view and
  services screen show — instead of the raw device ID. When a plug's name
  cannot be resolved, the row falls back to a generic label rather than
  exposing the raw ID.
- **Content respects system insets**: screen content — starting with the home
  screen and its firing-alarm panel, which currently has no safe-area
  handling at all — is laid out below the status bar and display cutout and
  above the system navigation area, so nothing renders under the notch or
  system bars on edge-to-edge Android devices.
- **App identity**: the app presents an alarm-clock launcher icon and the
  display name "Pi Alarm Clock" on both Android and iOS, and the platform
  launch/splash screen shows that icon instead of the default Flutter
  branding.

## Capabilities

### New Capabilities

- `app-identity`: the app's launcher icon, display name, and platform launch
  screen — the identity the user sees on the home screen, in the app switcher,
  and while the app starts.

### Modified Capabilities

- `alarm-stop`: the per-service stop rows of the firing-alarm panel identify
  each Kasa plug by its display name, not its raw device ID.
- `home-overview`: home screen content (including the firing-alarm panel) is
  laid out within the system's safe areas, clear of the status bar, display
  cutout, and navigation bar.

## Impact

- Mobile app only (`apps/pi_alarm_clock_mobile/`): `AlarmStopTarget` labeling
  and `HomeController` stop-target construction, `HomeScreen` / `MainScaffold`
  layout, Android manifest label and launcher/splash resources, iOS
  `Info.plist` display name and app icon / launch image assets.
- May add a dev dependency for launcher-icon generation
  (for example `flutter_launcher_icons`); no server or API changes.
- No breaking changes.
