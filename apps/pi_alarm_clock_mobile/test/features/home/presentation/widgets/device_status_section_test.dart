import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/widgets/device_status_section.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';

void main() {
  Widget wrap(Widget child) {
    return MaterialApp(home: Scaffold(body: child));
  }

  testWidgets('shows a tile for every service', (tester) async {
    await tester.pumpWidget(
      wrap(
        DeviceStatusSection(
          isLoading: false,
          healthStatus: const HealthStatus(status: 'ok'),
          sonosResponse: const SonosResponse(
            status: SonosStatus(available: true, connected: true),
            speakers: [],
          ),
          hueStatus: const HueStatus(available: true, connected: true),
          kasaStatus: const KasaStatus(available: true, connected: true),
          chromecastResponse: const ChromecastStatusResponse(
            status: ChromecastStatus(available: true, connected: true),
            devices: [],
          ),
          healthError: null,
          sonosError: null,
          hueError: null,
          kasaError: null,
          chromecastError: null,
          onTileTap: (_) {},
        ),
      ),
    );

    expect(find.text('Raspberry Pi'), findsOneWidget);
    expect(find.text('Sonos'), findsOneWidget);
    expect(find.text('Philips Hue'), findsOneWidget);
    expect(find.text('Kasa'), findsOneWidget);
    expect(find.text('Chromecast'), findsOneWidget);

    for (final title in [
      'Raspberry Pi',
      'Sonos',
      'Philips Hue',
      'Kasa',
      'Chromecast',
    ]) {
      final tile = find.ancestor(
        of: find.text(title),
        matching: find.byType(Card),
      );
      expect(tile, findsOneWidget, reason: '$title renders in a tile');
    }
  });

  testWidgets('a disconnected and an unavailable service show their state', (
    tester,
  ) async {
    await tester.pumpWidget(
      wrap(
        DeviceStatusSection(
          isLoading: false,
          healthStatus: const HealthStatus(status: 'ok'),
          sonosResponse: const SonosResponse(
            status: SonosStatus(available: true, connected: false),
            speakers: [],
          ),
          hueStatus: const HueStatus(available: true, connected: true),
          kasaStatus: null,
          chromecastResponse: const ChromecastStatusResponse(
            status: ChromecastStatus(available: false, connected: false),
            devices: [],
          ),
          healthError: null,
          sonosError: null,
          hueError: null,
          kasaError: 'boom',
          chromecastError: null,
          onTileTap: (_) {},
        ),
      ),
    );

    expect(find.text('Connected'), findsNWidgets(3));
    expect(find.text('Unavailable'), findsOneWidget);
    expect(find.text('Not connected'), findsOneWidget);
  });

  testWidgets('each tile states its status in text, not color alone', (
    tester,
  ) async {
    // The tile's merged semantics node names the device and its
    // status as one sentence, so a screen reader never depends on
    // the icon's color to tell the states apart.
    final semantics = tester.ensureSemantics();
    await tester.pumpWidget(
      wrap(
        DeviceStatusSection(
          isLoading: false,
          healthStatus: const HealthStatus(status: 'ok'),
          sonosResponse: const SonosResponse(
            status: SonosStatus(available: false, connected: false),
            speakers: [],
          ),
          hueStatus: const HueStatus(available: true, connected: true),
          kasaStatus: const KasaStatus(available: true, connected: true),
          chromecastResponse: const ChromecastStatusResponse(
            status: ChromecastStatus(available: false, connected: false),
            devices: [],
          ),
          healthError: null,
          sonosError: null,
          hueError: null,
          kasaError: null,
          chromecastError: null,
          onTileTap: (_) {},
        ),
      ),
    );

    expect(
      find.bySemanticsLabel(RegExp(r'^Raspberry Pi\nConnected$')),
      findsOneWidget,
    );
    expect(
      find.bySemanticsLabel(RegExp(r'^Sonos\nNot connected$')),
      findsOneWidget,
    );
    expect(
      find.bySemanticsLabel(RegExp(r'^Philips Hue\nConnected$')),
      findsOneWidget,
    );
    expect(find.bySemanticsLabel(RegExp(r'^Kasa\nConnected$')), findsOneWidget);
    expect(
      find.bySemanticsLabel(RegExp(r'^Chromecast\nNot connected$')),
      findsOneWidget,
    );
    semantics.dispose();
  });

  testWidgets(
    'a failed status load shows a friendly line with Retry and dismiss',
    (tester) async {
      final retried = <String>[];
      final dismissed = <HomeDeviceStatus>[];

      await tester.pumpWidget(
        wrap(
          DeviceStatusSection(
            isLoading: false,
            healthStatus: const HealthStatus(status: 'ok'),
            sonosResponse: null,
            hueStatus: const HueStatus(available: true, connected: true),
            kasaStatus: const KasaStatus(available: true, connected: true),
            chromecastResponse: const ChromecastStatusResponse(
              status: ChromecastStatus(available: true, connected: true),
              devices: [],
            ),
            healthError: null,
            sonosError: const HttpException('API request failed (503)'),
            hueError: null,
            kasaError: null,
            chromecastError: null,
            onTileTap: (_) {},
            onRetryError: () => retried.add('sonos'),
            onDismissError: dismissed.add,
          ),
        ),
      );

      // The tile states the failure in text, and the line names the
      // device with the mapped sentence — not the exception text.
      expect(find.text('Sonos'), findsOneWidget);
      expect(find.text('Unavailable'), findsOneWidget);
      expect(
        find.text('Sonos: The alarm clock server returned an error.'),
        findsOneWidget,
      );

      await tester.tap(find.text('Retry'));
      await tester.pump();
      expect(retried, ['sonos']);

      await tester.tap(find.byTooltip('Dismiss'));
      await tester.pump();
      expect(dismissed, [HomeDeviceStatus.sonos]);
    },
  );
}
