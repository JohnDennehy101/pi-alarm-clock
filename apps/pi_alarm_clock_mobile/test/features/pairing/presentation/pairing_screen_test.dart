import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/app/app.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/application/pairing_controller.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/domain/interfaces/pairing_api.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/pairing_service.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/presentation/pairing_screen.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/presentation/widgets/pin_input.dart';

/// Fake [PairingApi] that answers every pair call with [statusCode].
class _FakePairingApi implements PairingApi {
  int statusCode = 201;

  @override
  Future<int> pair({required String pin, required String deviceName}) =>
      Future.value(statusCode);
}

/// Pumps the pairing screen under the given brightness and returns the
/// controller so tests can drive it.
Future<PairingController> _pumpScreen(
  WidgetTester tester, {
  required Brightness brightness,
  required _FakePairingApi api,
}) async {
  await tester.pumpWidget(
    ChangeNotifierProvider<PairingController>.value(
      value: PairingController(PairingService(api: api)),
      child: MaterialApp(
        theme: ThemeData(
          useMaterial3: true,
          colorScheme: ColorScheme.fromSeed(
            seedColor: appSeedColor,
            brightness: brightness,
          ),
        ),
        home: const PairingScreen(),
      ),
    ),
  );
  await tester.pumpAndSettle();

  final element = tester.element(find.byType(PairingScreen));
  return element.read<PairingController>();
}

/// The device name field is the only [TextField] outside the PIN row.
Finder _deviceNameField() => find.widgetWithText(TextField, 'Device Name');

/// Types the PIN one digit per box, because each box caps at one
/// character.
Future<void> _enterPin(WidgetTester tester, String pin) async {
  for (var i = 0; i < pin.length; i++) {
    await tester.enterText(find.byType(TextField).at(i), pin[i]);
  }
}

void main() {
  for (final brightness in Brightness.values) {
    testWidgets('pairing screen renders under $brightness', (tester) async {
      final controller = await _pumpScreen(
        tester,
        brightness: brightness,
        api: _FakePairingApi(),
      );

      expect(find.text('Pair with Raspberry Pi'), findsOneWidget);
      expect(find.text('Enter Pairing PIN'), findsOneWidget);
      expect(find.byType(PinInput), findsOneWidget);
      expect(find.text('Device Name'), findsOneWidget);

      final theme = Theme.of(tester.element(find.byType(PairingScreen)));

      // The hero icon takes the primary role, not a hardcoded color.
      expect(
        tester.widget<Icon>(find.byIcon(Icons.devices_other)).color,
        theme.colorScheme.primary,
      );

      // Nothing is pairable until a PIN and a device name exist.
      expect(controller.canPair, isFalse);
      final button = tester.widget<ElevatedButton>(
        find.widgetWithText(ElevatedButton, 'Pair Device'),
      );
      expect(button.onPressed, isNull);
    });

    testWidgets(
      'pairing screen shows pairing errors in the error container under '
      '$brightness',
      (tester) async {
        final api = _FakePairingApi()..statusCode = 400;
        final controller = await _pumpScreen(
          tester,
          brightness: brightness,
          api: api,
        );

        await _enterPin(tester, '123456');
        await tester.enterText(_deviceNameField(), 'Test phone');
        await tester.pump();

        expect(controller.canPair, isTrue);

        await tester.tap(find.widgetWithText(ElevatedButton, 'Pair Device'));
        await tester.pumpAndSettle();

        expect(find.text('Invalid pairing PIN.'), findsOneWidget);

        final theme = Theme.of(tester.element(find.byType(PairingScreen)));
        final errorText = tester.widget<Text>(
          find.text('Invalid pairing PIN.'),
        );

        expect(errorText.style?.color, theme.colorScheme.onErrorContainer);
      },
    );
  }
}
