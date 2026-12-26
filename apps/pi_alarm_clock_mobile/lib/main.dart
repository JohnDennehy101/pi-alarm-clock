import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:pi_alarm_clock_mobile/bootstrap.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/infra/shared_preferences_haptics_store.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  // The master haptics switch reads before the first frame, so no
  // haptic fires against the unset default.
  final hapticsController = HapticsController(
    SharedPreferencesHapticsStore(await SharedPreferences.getInstance()),
  );
  await hapticsController.load();

  runApp(bootstrap(hapticsController: hapticsController));
}
