import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The Chromecast section: service status, last error, and a
/// rediscover action, plus manual controls for the board — display
/// and stop.
class ChromecastServiceSection extends StatelessWidget {
  const ChromecastServiceSection({
    super.key,
    required this.chromecastStatus,
    required this.error,
    required this.isLoading,
    required this.onRediscover,
    required this.controlError,
    required this.onDisplayBoard,
    required this.onStopBoard,
    this.isExpanded = true,
    this.onHeaderTap,
  });

  final ChromecastStatusResponse? chromecastStatus;
  final String? error;
  final bool isLoading;
  final VoidCallback onRediscover;

  /// The last error from a Chromecast control action, shown inline.
  final String? controlError;

  final VoidCallback onDisplayBoard;
  final VoidCallback onStopBoard;

  final bool isExpanded;
  final VoidCallback? onHeaderTap;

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
      // A control failure is the freshest information, so it
      // outranks a stale status error.
      error: controlError ?? error ?? status?.error,
      connectLabel: 'Rediscover',
      onConnect: onRediscover,
      isExpanded: isExpanded,
      onHeaderTap: onHeaderTap,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(0, 8, 0, 4),
        child: Row(
          children: [
            TextButton.icon(
              onPressed: onDisplayBoard,
              icon: const Icon(Icons.cast_connected),
              label: const Text('Display board'),
            ),
            const SizedBox(width: 8),
            TextButton.icon(
              onPressed: onStopBoard,
              icon: const Icon(Icons.stop),
              label: const Text('Stop'),
            ),
          ],
        ),
      ),
    );
  }
}
