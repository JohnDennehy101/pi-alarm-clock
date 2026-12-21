import 'package:flutter/material.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/device_options_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/media_controller.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/application/services_controller.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/application/pairing_controller.dart';
import 'package:provider/provider.dart';
import 'package:pi_alarm_clock_mobile/app/app.dart';
import 'package:pi_alarm_clock_mobile/app/startup/startup_service.dart';
import 'package:pi_alarm_clock_mobile/di.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/pairing_service.dart';
import 'package:pi_alarm_clock_mobile/features/settings/application/paired_devices_controller.dart';

Widget bootstrap({required HapticsController hapticsController}) {
  setupDependencies(hapticsController: hapticsController);

  final startupService = resolve<StartupService>();
  final pairingService = resolve<PairingService>();

  // The initial loads do not start here: the ApiClient has no server
  // base URL until the startup gate runs StartupService.initialise().
  // The gate triggers both loads once initialise() returns the
  // overview destination.
  final homeController = resolve<HomeController>();
  final alarmController = resolve<AlarmController>();

  // The firing tick re-evaluates HomeController's cached alarm list;
  // without this push, alarms saved on the alarms tab would never
  // fire the panel until a pull-to-refresh reloaded the cache.
  alarmController.addListener(
    () => homeController.replaceAlarms(alarmController.alarms),
  );

  return MultiProvider(
    providers: [
      Provider<StartupService>.value(value: startupService),
      Provider<PairingService>.value(value: pairingService),
      ChangeNotifierProvider<PairingController>(
        create: (_) => PairingController(pairingService),
      ),
      ChangeNotifierProvider<HomeController>.value(value: homeController),
      ChangeNotifierProvider<HapticsController>.value(value: hapticsController),
      ChangeNotifierProvider<AlarmController>.value(value: alarmController),
      ChangeNotifierProvider(create: (_) => resolve<DeviceOptionsController>()),
      ChangeNotifierProvider(create: (_) => resolve<BoardController>()),
      // CalendarApi is provided on its own because the advent view
      // route builds an AdventController from it, outside the
      // CalendarController.
      Provider<CalendarApi>(create: (_) => resolve<CalendarApi>()),
      ChangeNotifierProvider(create: (_) => resolve<CalendarController>()),
      ChangeNotifierProvider(create: (_) => resolve<MediaController>()),
      ChangeNotifierProvider(create: (_) => resolve<ServicesController>()),
      ChangeNotifierProvider(create: (_) => resolve<PairedDevicesController>()),
    ],
    child: const PiAlarmClockApp(),
  );
}
