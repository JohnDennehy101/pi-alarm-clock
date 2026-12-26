import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:pi_alarm_clock_mobile/app/startup/startup_gate.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_editor_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/presentation/alarms_form_screen.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/alarms/presentation/alarms_screen.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/board_screen.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/preset_builder_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/advent_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/advent_view_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_builder_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/calendar_screen.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/presentation/media_library_screen.dart';
import 'package:pi_alarm_clock_mobile/features/home/presentation/home_screen.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/services_screen.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/settings_screen.dart';

import '../../features/pairing/application/pairing_controller.dart';
import '../../features/pairing/pairing_service.dart';
import '../../features/pairing/presentation/pairing_screen.dart';

import 'app_navigator.dart';
import 'main_scaffold.dart';
import 'manage_screen.dart';

/// The app's route table, shared by the production router and the
/// navigation tests: three bottom tabs, with the services, board,
/// and calendar screens as stateful sub-views of the Manage tab, and
/// settings as a pushed page above the shell rather than a tab.
List<RouteBase> appRoutes() => [
  GoRoute(path: '/startup', builder: (context, state) => const StartupGate()),
  GoRoute(
    path: '/pairing',
    builder: (context, state) {
      return ChangeNotifierProvider(
        create: (context) => PairingController(context.read<PairingService>()),
        child: const PairingScreen(),
      );
    },
  ),

  StatefulShellRoute.indexedStack(
    builder: (context, state, navigationShell) {
      return MainScaffold(navigationShell: navigationShell);
    },
    branches: [
      StatefulShellBranch(
        routes: [
          GoRoute(path: '/', builder: (context, state) => const HomeScreen()),
        ],
      ),
      StatefulShellBranch(
        routes: [
          GoRoute(
            path: '/alarms',
            builder: (context, state) => const AlarmsScreen(),
            routes: [
              GoRoute(
                path: 'new',
                builder: (context, state) => _buildAlarmForm(context),
              ),
              GoRoute(
                path: ':id/edit',
                builder: (context, state) => _buildAlarmForm(
                  context,
                  alarmId: state.pathParameters['id']!,
                ),
              ),
            ],
          ),
        ],
      ),

      // The Manage tab hosts the services, board, and calendar
      // screens as sub-views of a nested stateful shell, so each
      // keeps its state while the user switches between them.
      StatefulShellBranch(
        initialLocation: '/manage/services',
        routes: [
          StatefulShellRoute.indexedStack(
            builder: (context, state, nestedShell) =>
                ManageScreen(nestedShell: nestedShell),
            branches: [
              StatefulShellBranch(
                routes: [
                  GoRoute(
                    path: '/manage/services',
                    builder: (context, state) => ServicesScreen(
                      // A home status tile jumps here with the
                      // `expand` query parameter naming the section
                      // to open.
                      initiallyExpandedId: state.uri.queryParameters['expand'],
                    ),
                  ),
                ],
              ),
              StatefulShellBranch(
                routes: [
                  GoRoute(
                    path: '/manage/board',
                    builder: (context, state) => const BoardScreen(),
                    routes: [
                      // The preset builder is pushed above the shell,
                      // the same pattern as the alarm form and the
                      // media library; the `preset` query
                      // parameter switches it to the edit variant.
                      GoRoute(
                        path: 'builder',
                        builder: (context, state) => PresetBuilderScreen(
                          presetName: state.uri.queryParameters['preset'],
                        ),
                      ),
                    ],
                  ),
                ],
              ),
              StatefulShellBranch(
                routes: [
                  GoRoute(
                    path: '/manage/calendar',
                    builder: (context, state) => const CalendarScreen(),
                    routes: [
                      // The media library is pushed above the
                      // shell, the same pattern as the alarm form.
                      GoRoute(
                        path: 'media',
                        builder: (context, state) => const MediaLibraryScreen(),
                      ),
                      // The builder is pushed above the shell, the
                      // same pattern as the preset builder; the
                      // `calendar` query parameter switches it to the
                      // edit variant.
                      GoRoute(
                        path: 'builder',
                        builder: (context, state) => CalendarBuilderScreen(
                          calendarId: state.uri.queryParameters['calendar'],
                        ),
                      ),
                      // The per-date view is pushed above the shell
                      // for a chosen calendar; the `calendar` query
                      // parameter addresses it and the `type` query
                      // parameter carries the listing's acknowledged
                      // type, which gates the advent ceremony.
                      GoRoute(
                        path: 'advent',
                        builder: (context, state) => ChangeNotifierProvider(
                          create: (context) => AdventController(
                            context.read<CalendarApi>(),
                            calendarId: state.uri.queryParameters['calendar'],
                          ),
                          child: AdventViewScreen(
                            calendarType: state.uri.queryParameters['type'],
                          ),
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ],
          ),
        ],
      ),
    ],
  ),

  // Settings leaves the tab bar: a plain route pushed above the
  // shell, the same pattern as the alarm form.
  GoRoute(
    path: '/settings',
    builder: (context, state) => const SettingsScreen(),
  ),
];

final GoRouter appRouter = GoRouter(
  navigatorKey: AppNavigator.key,
  initialLocation: '/startup',
  routes: appRoutes(),
);

Widget _buildAlarmForm(BuildContext context, {String? alarmId}) {
  return ChangeNotifierProvider(
    create: (context) =>
        AlarmEditorController(context.read<AlarmController>())..load(alarmId),
    child: AlarmFormScreen(alarmId: alarmId),
  );
}
