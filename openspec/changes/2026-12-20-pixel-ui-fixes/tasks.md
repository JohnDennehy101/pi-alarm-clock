# Tasks

## 1. Kasa plug display names on the stop-alarm view

- [x] 1.1 Extend `AlarmStopTarget` with an optional Kasa display name so `label` renders the alias when present and a generic "Kasa plug" label otherwise (never the raw device ID); verify with `flutter test test/` covering the label cases
- [x] 1.2 Inject `DevicesApi` into `HomeController`, fetch `getKasaPlugs()` when an alarm starts firing, and pass resolved aliases into the Kasa stop targets in `_stopTargetsFor`; verify with `flutter test test/` covering alias resolution and the unresolvable-plug fallback, and that stop calls still use the plug ID
- [x] 1.3 Run `flutter analyze`, `flutter test`, and `dart format --output=none --set-exit-if-changed .` from `apps/pi_alarm_clock_mobile/`; all must pass

## 2. Safe-area layout on the home and services tabs

- [ ] 2.1 Wrap `HomeScreen`'s content in `SafeArea`, matching the `AlarmsScreen` pattern, so the clock dashboard and firing-alarm panel sit below the status bar and cutout; verify with `flutter test test/` (widget test asserting the SafeArea wraps the content) and `flutter analyze`
- [ ] 2.2 Wrap `ServicesScreen`'s content in `SafeArea` the same way; verify with `flutter test test/` and `flutter analyze`
- [ ] 2.3 Run the full suite — `flutter test`, `flutter analyze`, `dart format --output=none --set-exit-if-changed .` — and `flutter build apk --debug` as a smoke build; all must pass

## 3. App identity: icon, display name, launch screen

- [ ] 3.1 Add `flutter_launcher_icons` as a dev dependency with config for Android and iOS pointing at the prepared sources — `image_path: assets/icon/alarm-clock-full.png`, `adaptive_icon_foreground: assets/icon/alarm-clock-adaptive-foreground.png`, `adaptive_icon_background: "#456B85"`; verify `flutter pub get` succeeds
- [ ] 3.2 Run the icon generation and review the generated Android mipmaps and iOS AppIcon set; verify the generation command exits 0 and the stock Flutter icon files are replaced
- [ ] 3.3 Set the display name to "Pi Alarm Clock": Android `android:label` in `AndroidManifest.xml` and iOS `CFBundleDisplayName` in `Info.plist`; verify by reading both files back
- [ ] 3.4 Brand the launch screens: add a centered icon item to Android `res/drawable/launch_background.xml` (and `drawable-v21`) and replace the iOS LaunchImage PNGs with versions derived from `assets/icon/alarm-clock-full.png` on a matching background; verify the XML parses and the PNGs are valid images
- [ ] 3.5 Run `flutter analyze`, `flutter test`, `dart format --output=none --set-exit-if-changed .`, and `flutter build apk --debug`; all must pass, and install the debug APK on the Pixel to confirm the icon, label, launch screen, and safe-area layout

## Workflow follow-up

- Run the spec-review skill on this change's artifacts before implementation, per AGENTS.md.
- Archive the change after implementation is reviewed and committed, per AGENTS.md.
