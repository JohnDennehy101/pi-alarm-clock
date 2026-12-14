import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The Hue section: bridge status, last error, and a connect action
/// that runs the bridge's pairing handshake.
class HueServiceSection extends StatelessWidget {
  const HueServiceSection({
    super.key,
    required this.hueStatus,
    required this.error,
    required this.isLoading,
    required this.onConnect,
  });

  final HueStatus? hueStatus;
  final String? error;
  final bool isLoading;
  final VoidCallback onConnect;

  @override
  Widget build(BuildContext context) {
    return ServiceSection(
      icon: Icons.lightbulb_outline,
      title: 'Philips Hue',
      statusLabel: serviceStatusLabel(
        hasStatus: hueStatus != null,
        connected: hueStatus?.connected,
        available: hueStatus?.available,
        error: error ?? hueStatus?.error,
        isLoading: isLoading,
      ),
      connected: hueStatus?.connected ?? false,
      error: error ?? hueStatus?.error,
      connectLabel: 'Connect',
      onConnect: onConnect,
    );
  }
}
