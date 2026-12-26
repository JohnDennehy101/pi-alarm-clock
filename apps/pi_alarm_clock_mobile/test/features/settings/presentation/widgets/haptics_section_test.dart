import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/widgets/haptics_section.dart';
import 'package:provider/provider.dart';

import '../../../../helpers/fake_haptics_preferences_store.dart';

Future<void> _pumpSection(
  WidgetTester tester,
  HapticsController controller,
) async {
  await tester.pumpWidget(
    ChangeNotifierProvider<HapticsController>.value(
      value: controller,
      child: const MaterialApp(home: Scaffold(body: HapticsSection())),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('the switch renders the master switch on', (tester) async {
    final store = FakeHapticsPreferencesStore()..masterEnabled = true;
    await _pumpSection(tester, await loadedHapticsController(store));

    expect(find.text('Haptic feedback'), findsOneWidget);
    final toggle = tester.widget<SwitchListTile>(find.byType(SwitchListTile));
    expect(toggle.value, isTrue);
  });

  testWidgets('the switch renders the master switch off', (tester) async {
    final store = FakeHapticsPreferencesStore()..masterEnabled = false;
    await _pumpSection(tester, await loadedHapticsController(store));

    final toggle = tester.widget<SwitchListTile>(find.byType(SwitchListTile));
    expect(toggle.value, isFalse);
  });

  testWidgets('turning the switch off persists through the controller', (
    tester,
  ) async {
    final store = FakeHapticsPreferencesStore();
    final controller = await loadedHapticsController(store);
    await _pumpSection(tester, controller);

    await tester.tap(find.byType(Switch));
    await tester.pumpAndSettle();

    expect(store.masterEnabled, isFalse);
    expect(controller.masterEnabled, isFalse);
    final toggle = tester.widget<SwitchListTile>(find.byType(SwitchListTile));
    expect(toggle.value, isFalse);
  });
}
