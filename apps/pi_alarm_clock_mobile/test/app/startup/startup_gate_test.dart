import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/app/app.dart';
import 'package:pi_alarm_clock_mobile/app/startup/exceptions/startup_exceptions.dart';
import 'package:pi_alarm_clock_mobile/app/startup/interfaces/startup_api.dart';
import 'package:pi_alarm_clock_mobile/app/startup/interfaces/startup_device_discovery.dart';
import 'package:pi_alarm_clock_mobile/app/startup/startup_gate.dart';
import 'package:pi_alarm_clock_mobile/app/startup/startup_service.dart';
import 'package:pi_alarm_clock_mobile/services/device_discovery/discovered_device.dart';

/// Fake [StartupDeviceDiscovery] that throws [error] when set,
/// otherwise returns [devices]. Leaving both unset keeps [discover]
/// pending forever, holding the gate in its loading state.
class _FakeDiscovery implements StartupDeviceDiscovery {
  List<DiscoveredDevice> devices = const [];
  Object? error;
  Completer<List<DiscoveredDevice>>? completer;

  @override
  Future<List<DiscoveredDevice>> discover() async {
    if (completer != null) return completer!.future;
    if (error != null) throw error!;
    return devices;
  }
}

class _FakeStartupApi implements StartupApi {
  @override
  void configureServer(DiscoveredDevice device) {}

  @override
  Future<String?> readAuthToken() => Future.value(null);

  @override
  Future<int> checkHealth() => Future.value(200);

  @override
  Future<void> deleteAuthToken() => Future.value();

  @override
  Future<void> logout() => Future.value();
}

Future<void> _pumpGate(
  WidgetTester tester, {
  required Brightness brightness,
  required _FakeDiscovery discovery,
}) async {
  await tester.pumpWidget(
    Provider<StartupService>.value(
      value: StartupService(discovery: discovery, api: _FakeStartupApi()),
      child: MaterialApp(
        theme: ThemeData(
          useMaterial3: true,
          colorScheme: ColorScheme.fromSeed(
            seedColor: appSeedColor,
            brightness: brightness,
          ),
        ),
        home: const StartupGate(),
      ),
    ),
  );
}

void main() {
  for (final brightness in Brightness.values) {
    testWidgets('startup gate renders its loading state under $brightness', (
      tester,
    ) async {
      await _pumpGate(
        tester,
        brightness: brightness,
        discovery: _FakeDiscovery()..completer = Completer(),
      );
      await tester.pump();

      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      expect(find.text('Connecting to Raspberry Pi...'), findsOneWidget);
    });

    testWidgets('startup gate renders its error state under $brightness', (
      tester,
    ) async {
      await _pumpGate(
        tester,
        brightness: brightness,
        discovery: _FakeDiscovery()..error = PiNotFoundException(),
      );
      await tester.pumpAndSettle();

      expect(
        find.textContaining('Could not find your Raspberry Pi'),
        findsOneWidget,
      );
      expect(find.text('Retry Connection'), findsOneWidget);
      expect(find.text('Enter Pairing Mode Manually'), findsOneWidget);
    });

    testWidgets(
      'startup gate colors its error icon from the theme, not a literal',
      (tester) async {
        await _pumpGate(
          tester,
          brightness: brightness,
          discovery: _FakeDiscovery()..error = PiNotFoundException(),
        );
        await tester.pumpAndSettle();

        final theme = tester
            .widget<MaterialApp>(find.byType(MaterialApp))
            .theme!;
        final icon = tester.widget<Icon>(find.byIcon(Icons.wifi_off));

        expect(icon.color, theme.colorScheme.error);
      },
    );
  }
}
