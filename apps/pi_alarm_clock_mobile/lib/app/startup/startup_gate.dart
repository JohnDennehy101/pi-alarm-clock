import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:go_router/go_router.dart';

import 'package:pi_alarm_clock_mobile/app/startup/startup_destination.dart';
import 'package:pi_alarm_clock_mobile/app/startup/startup_service.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_not_verified_exception.dart';

class StartupGate extends StatefulWidget {
  const StartupGate({super.key});

  @override
  State<StartupGate> createState() => _StartupGateState();
}

class _StartupGateState extends State<StartupGate> {
  late final StartupService _startupService;

  bool _isLoading = true;
  String? _errorMessage;

  @override
  void initState() {
    super.initState();
    _startupService = context.read<StartupService>();
    _start();
  }

  Future<void> _start() async {
    try {
      final destination = await _startupService.initialise();

      if (!mounted) return;

      _navigateTo(destination);
    } on ServerNotVerifiedException catch (e) {
      _showError(
        '${e.message}\n\n'
        'Check your Raspberry Pi connection and verify its certificate fingerprint.',
      );
    } catch (e) {
      _showError(e.toString());
    }
  }

  void _navigateTo(StartupDestination destination) {
    if (destination == StartupDestination.overview) {
      // configureServer runs inside initialise(), so by the time the
      // overview destination arrives the ApiClient has a server.
      // Kick the dashboard loads here so no request can fire against
      // an unconfigured client.
      context.read<HomeController>().load();
      context.read<AlarmController>().load();
    }

    context.go(switch (destination) {
      StartupDestination.pairing => '/pairing',
      StartupDestination.overview => '/',
    });
  }

  void _showError(String message) {
    if (!mounted) return;

    setState(() {
      _isLoading = false;
      _errorMessage = message;
    });
  }

  void _retry() {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });

    _start();
  }

  void _enterPairingMode() {
    context.go('/pairing');
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Scaffold(
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: _isLoading
              ? const Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    CircularProgressIndicator(),
                    SizedBox(height: 16),
                    Text('Connecting to Raspberry Pi...'),
                  ],
                )
              : Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Icon(
                      Icons.wifi_off,
                      size: 64,
                      color: theme.colorScheme.error,
                    ),
                    const SizedBox(height: 16),
                    Text(
                      _errorMessage ?? 'Connection error',
                      textAlign: TextAlign.center,
                      style: theme.textTheme.bodyLarge,
                    ),
                    const SizedBox(height: 24),
                    ElevatedButton(
                      onPressed: _retry,
                      child: const Text('Retry Connection'),
                    ),
                    TextButton(
                      onPressed: _enterPairingMode,
                      child: const Text('Enter Pairing Mode Manually'),
                    ),
                  ],
                ),
        ),
      ),
    );
  }
}
