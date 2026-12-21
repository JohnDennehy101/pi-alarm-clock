import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/application/paired_devices_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/interfaces/paired_devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/settings_screen.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/widgets/paired_devices_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:provider/provider.dart';

import '../../../helpers/fake_haptics_preferences_store.dart';

const _phone = PairedDevice(id: 'phone-id', name: 'Pixel phone');
const _tablet = PairedDevice(id: 'tablet-id', name: 'Kitchen tablet');

/// The id the fake reports for the device the app itself runs on.
const _ownDeviceId = 'phone-id';

/// Fake [PairedDevicesApi] with per-call errors and call counters,
/// so the screen tests can assert what each revoke dispatches and
/// how the list refreshes afterwards.
class _FakePairedDevicesApi implements PairedDevicesApi {
  List<PairedDevice> devicesResponse = const [_phone, _tablet];

  /// When set, the list load holds its answer until the
  /// completer completes, so a test can observe the screen's
  /// loading state.
  Completer<void>? hold;

  Object? listError;
  Object? revokeError;

  /// When true, a revoke drops the revoked device from the
  /// acknowledged list, the way the server answers after one.
  bool removeRevokedOnRevoke = false;

  int listDevicesCalls = 0;
  int revokeDeviceCalls = 0;
  String? lastRevokedId;

  @override
  Future<List<PairedDevice>> listDevices() async {
    listDevicesCalls++;
    if (hold != null) await hold!.future;
    if (listError != null) return Future.error(listError!);
    return Future.value(devicesResponse);
  }

  @override
  Future<void> revokeDevice(String id) {
    revokeDeviceCalls++;
    lastRevokedId = id;
    if (revokeError != null) return Future.error(revokeError!);

    if (removeRevokedOnRevoke) {
      devicesResponse = [
        for (final device in devicesResponse)
          if (device.id != id) device,
      ];
    }

    return Future.value();
  }
}

/// Pumps the settings screen on a tall viewport so the section is
/// visible without scrolling.
Future<void> _pumpScreen(WidgetTester tester, PairedDevicesApi api) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    ChangeNotifierProvider<PairedDevicesController>.value(
      value: PairedDevicesController(api, () async => _ownDeviceId),
      child: ChangeNotifierProvider<HapticsController>(
        create: (_) => HapticsController(FakeHapticsPreferencesStore()),
        child: const MaterialApp(home: SettingsScreen()),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Finder _deviceTile(String name) => find.widgetWithText(PairedDeviceTile, name);

/// Taps a device tile's revoke button, scoping to that tile so the
/// shared label stays unambiguous.
Future<void> _tapRevoke(WidgetTester tester, String deviceName) async {
  await tester.tap(
    find.descendant(of: _deviceTile(deviceName), matching: find.text('Revoke')),
  );
  await tester.pumpAndSettle();
}

/// Confirms the open revoke dialog by tapping its own Revoke
/// button, scoped to the dialog.
Future<void> _confirmRevoke(WidgetTester tester) async {
  await tester.tap(
    find.descendant(
      of: find.byType(AlertDialog),
      matching: find.text('Revoke'),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('the haptics section shows the master switch', (tester) async {
    await _pumpScreen(tester, _FakePairedDevicesApi());

    expect(find.text('Haptics'), findsOneWidget);
    expect(find.text('Haptic feedback'), findsOneWidget);

    // The master switch defaults to on.
    final toggle = tester.widget<SwitchListTile>(find.byType(SwitchListTile));
    expect(toggle.value, isTrue);
  });

  testWidgets('content sits inside a SafeArea below the system bars', (
    tester,
  ) async {
    await _pumpScreen(tester, _FakePairedDevicesApi());

    // Same wrap as the alarms tab: a status bar or display cutout
    // pushes the content down instead of overlapping it. Scoped to
    // the header's ancestor: the haptics section's SwitchListTile
    // carries the framework ListTile's own horizontal-only SafeArea,
    // which is not the screen's content inset.
    final safeArea = find.ancestor(
      of: find.text('Settings'),
      matching: find.byType(SafeArea),
    );
    expect(safeArea, findsOneWidget);
    expect(
      find.descendant(of: safeArea, matching: find.text('Settings')),
      findsOneWidget,
    );

    final headerY = tester.getTopLeft(find.text('Settings')).dy;

    tester.view.padding = FakeViewPadding(top: 24);
    await tester.pump();

    expect(tester.getTopLeft(find.text('Settings')).dy, headerY + 24);
  });

  testWidgets('a pending load shows the shared loading indicator', (
    tester,
  ) async {
    final api = _FakePairedDevicesApi()..hold = Completer<void>();
    tester.view.physicalSize = const Size(1000, 2400);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      ChangeNotifierProvider<PairedDevicesController>.value(
        value: PairedDevicesController(api, () async => _ownDeviceId),
        child: ChangeNotifierProvider<HapticsController>(
          create: (_) => HapticsController(FakeHapticsPreferencesStore()),
          child: const MaterialApp(home: SettingsScreen()),
        ),
      ),
    );
    await tester.pump();

    // The spinner animates forever, so the test advances with a
    // plain pump while the screen waits on the load.
    expect(find.byType(LoadingIndicator), findsOneWidget);
    expect(find.text('Loading paired devices'), findsOneWidget);

    api.hold!.complete();
    await tester.pumpAndSettle();

    expect(find.byType(LoadingIndicator), findsNothing);
    expect(find.text('Pixel phone'), findsOneWidget);
  });

  testWidgets('a device list with nothing in it shows the empty state', (
    tester,
  ) async {
    final api = _FakePairedDevicesApi()..devicesResponse = [];
    await _pumpScreen(tester, api);

    expect(find.text('No paired devices'), findsOneWidget);
    expect(find.byType(PairedDeviceTile), findsNothing);
  });

  testWidgets('the screen renders the paired devices', (tester) async {
    await _pumpScreen(tester, _FakePairedDevicesApi());

    expect(find.text('Pixel phone'), findsOneWidget);
    expect(find.text('Kitchen tablet'), findsOneWidget);

    // Only the app's own device carries the marker.
    expect(find.text('This device'), findsOneWidget);
  });

  testWidgets('revoking another device confirms then dispatches its id', (
    tester,
  ) async {
    final api = _FakePairedDevicesApi();
    await _pumpScreen(tester, api);

    await _tapRevoke(tester, 'Kitchen tablet');

    final dialog = find.byType(AlertDialog);
    expect(dialog, findsOneWidget);
    expect(find.text('Revoke Kitchen tablet?'), findsOneWidget);

    // Another device's confirmation carries no own-device warning.
    expect(find.textContaining('the app is running on'), findsNothing);

    await _confirmRevoke(tester);

    expect(api.revokeDeviceCalls, 1);
    expect(api.lastRevokedId, 'tablet-id');
  });

  testWidgets('cancelling the confirmation dispatches nothing', (tester) async {
    final api = _FakePairedDevicesApi();
    await _pumpScreen(tester, api);

    await _tapRevoke(tester, 'Kitchen tablet');
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(api.revokeDeviceCalls, 0);
    expect(find.text('Pixel phone'), findsOneWidget);
  });

  testWidgets(
    'revoking the device the app runs on warns explicitly, then dispatches',
    (tester) async {
      final api = _FakePairedDevicesApi();
      await _pumpScreen(tester, api);

      await _tapRevoke(tester, 'Pixel phone');

      final dialog = find.byType(AlertDialog);
      expect(dialog, findsOneWidget);
      expect(find.textContaining('the app is running on'), findsOneWidget);

      await _confirmRevoke(tester);

      expect(api.revokeDeviceCalls, 1);
      expect(api.lastRevokedId, 'phone-id');
    },
  );

  testWidgets('the list refreshes from the server after a revoke', (
    tester,
  ) async {
    final api = _FakePairedDevicesApi()..removeRevokedOnRevoke = true;
    await _pumpScreen(tester, api);
    expect(api.listDevicesCalls, 1);

    await _tapRevoke(tester, 'Kitchen tablet');
    await _confirmRevoke(tester);

    expect(api.revokeDeviceCalls, 1);

    // The revoke settles by re-reading the list, so the screen
    // shows the server's refreshed state.
    expect(api.listDevicesCalls, 2);
    expect(find.text('Kitchen tablet'), findsNothing);
    expect(find.text('Pixel phone'), findsOneWidget);

    // The acknowledged revoke is confirmed by a transient message.
    expect(find.text('Device revoked'), findsOneWidget);
  });

  testWidgets(
    'a failing revoke shows an inline error without breaking the screen',
    (tester) async {
      final api = _FakePairedDevicesApi()
        ..revokeError = const HttpException(
          'API request failed (404): unknown device',
        );
      await _pumpScreen(tester, api);

      await _tapRevoke(tester, 'Kitchen tablet');
      await _confirmRevoke(tester);

      expect(api.revokeDeviceCalls, 1);
      expect(
        find.text('The alarm clock server returned an error.'),
        findsOneWidget,
      );

      // The failure is not confirmed as a success.
      expect(find.text('Device revoked'), findsNothing);

      // The screen still renders the last acknowledged list.
      expect(find.text('Pixel phone'), findsOneWidget);
      expect(find.text('Kitchen tablet'), findsOneWidget);
    },
  );
}
