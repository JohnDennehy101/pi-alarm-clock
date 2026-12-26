import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

/// Records the haptic feedback the app dispatches on the platform
/// channel during the test, as the feedback types passed to
/// [HapticFeedback], so tests can assert the feedback fires when a
/// key action dispatches.
///
/// [HapticFeedback.selectionClick] and [HapticFeedback.mediumImpact]
/// both arrive as method 'HapticFeedback.vibrate' with the feedback
/// type as the argument.
List<String> recordHapticFeedback(WidgetTester tester) {
  final types = <String>[];

  tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
    SystemChannels.platform,
    (call) async {
      if (call.method == 'HapticFeedback.vibrate') {
        types.add(call.arguments! as String);
      }
      return null;
    },
  );
  addTearDown(() {
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      null,
    );
  });

  return types;
}
