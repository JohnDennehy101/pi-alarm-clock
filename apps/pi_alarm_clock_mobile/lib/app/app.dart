import 'package:dynamic_color/dynamic_color.dart';
import 'package:flutter/material.dart';
import 'package:pi_alarm_clock_mobile/app/navigation/app_router.dart';

/// Seed for the fallback color schemes, used when the platform does
/// not provide dynamic color (pre-Android 12 or no wallpaper palette).
const Color appSeedColor = Color(0xFF456B85);

class PiAlarmClockApp extends StatelessWidget {
  const PiAlarmClockApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: 'Pi Alarm Clock',
      routerConfig: appRouter,
      theme: _themeFrom(ColorScheme.fromSeed(seedColor: appSeedColor)),
      darkTheme: _themeFrom(
        ColorScheme.fromSeed(
          seedColor: appSeedColor,
          brightness: Brightness.dark,
        ),
      ),
      builder: (context, child) => DynamicColorBuilder(
        builder: (lightDynamic, darkDynamic) {
          // DynamicColorBuilder reports null when the platform has no
          // dynamic color; both modes then fall back to the seed scheme.
          final isDark = Theme.of(context).brightness == Brightness.dark;
          final dynamicScheme = isDark ? darkDynamic : lightDynamic;
          final scheme =
              dynamicScheme ??
              ColorScheme.fromSeed(
                seedColor: appSeedColor,
                brightness: isDark ? Brightness.dark : Brightness.light,
              );

          return Theme(data: _themeFrom(scheme), child: child!);
        },
      ),
      debugShowCheckedModeBanner: false,
    );
  }
}

ThemeData _themeFrom(ColorScheme scheme) =>
    ThemeData(useMaterial3: true, colorScheme: scheme);
