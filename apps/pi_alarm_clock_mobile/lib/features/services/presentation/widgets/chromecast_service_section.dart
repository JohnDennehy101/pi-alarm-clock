import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The Chromecast section: service status, last error, and a
/// rediscover action.
class ChromecastServiceSection extends StatelessWidget {
  const ChromecastServiceSection({
    super.key,
    required this.chromecastStatus,
    required this.error,
    required this.isLoading,
    required this.onRediscover,
  });

  final ChromecastStatusResponse? chromecastStatus;
  final String? error;
  final bool isLoading;
  final VoidCallback onRediscover;

  @override
  Widget build(BuildContext context) {
    final status = chromecastStatus?.status;

    return ServiceSection(
      icon: Icons.cast,
      title: 'Chromecast',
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
