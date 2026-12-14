import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

/// The settings action in a screen's page header. Settings is not a
/// tab: it is pushed above the shell and pops back to the screen
/// that opened it.
class SettingsAction extends StatelessWidget {
  const SettingsAction({super.key});

  @override
  Widget build(BuildContext context) {
    return IconButton(
      tooltip: 'Settings',
      icon: const Icon(Icons.settings_outlined),
      onPressed: () => context.push('/settings'),
    );
  }
}
