import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The Kasa section: service status, last error, and a connect
/// action that rediscovers the plugs.
class KasaServiceSection extends StatelessWidget {
  const KasaServiceSection({
    super.key,
    required this.kasaStatus,
    required this.error,
    required this.isLoading,
    required this.onConnect,
  });

  final KasaStatus? kasaStatus;
  final String? error;
  final bool isLoading;
  final VoidCallback onConnect;

  @override
  Widget build(BuildContext context) {
    return ServiceSection(
      icon: Icons.power,
      title: 'Kasa',
      statusLabel: serviceStatusLabel(
        hasStatus: kasaStatus != null,
        connected: kasaStatus?.connected,
        available: kasaStatus?.available,
        error: error ?? kasaStatus?.error,
        isLoading: isLoading,
      ),
      connected: kasaStatus?.connected ?? false,
      error: error ?? kasaStatus?.error,
      connectLabel: 'Connect',
      onConnect: onConnect,
    );
  }
}
