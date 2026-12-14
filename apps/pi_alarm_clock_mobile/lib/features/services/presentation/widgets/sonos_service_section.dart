import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The Sonos section: service status, last error, and a rediscover
/// action.
class SonosServiceSection extends StatelessWidget {
  const SonosServiceSection({
    super.key,
    required this.sonosStatus,
    required this.error,
    required this.isLoading,
    required this.onRediscover,
  });

  final SonosResponse? sonosStatus;
  final String? error;
  final bool isLoading;
  final VoidCallback onRediscover;

  @override
  Widget build(BuildContext context) {
    final status = sonosStatus?.status;

    return ServiceSection(
      icon: Icons.speaker,
      title: 'Sonos',
      statusLabel: serviceStatusLabel(
        hasStatus: status != null,
        connected: status?.connected,
        available: status?.available,
        error: error ?? status?.error,
        isLoading: isLoading,
      ),
      connected: status?.connected ?? false,
      error: error ?? status?.error,
      connectLabel: 'Rediscover',
      onConnect: onRediscover,
    );
  }
}
