import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';

/// The services feature's card shell over the shared [SectionCard]:
/// service name, status line, last error, and an optional
/// connect/rediscover action. [child] renders below the header for
/// service content.
class ServiceSection extends StatelessWidget {
  const ServiceSection({
    super.key,
    required this.icon,
    required this.title,
    required this.statusLabel,
    required this.connected,
    this.error,
    this.connectLabel,
    this.onConnect,
    this.child,
  });

  final IconData icon;
  final String title;
  final String statusLabel;
  final bool connected;

  /// The last error to show against the service, if any.
  final String? error;

  final String? connectLabel;
  final VoidCallback? onConnect;

  final Widget? child;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final statusColor = connected
        ? theme.colorScheme.primary
        : theme.colorScheme.onSurfaceVariant;

    return SectionCard(
      icon: icon,
      iconColor: statusColor,
      title: title,
      trailing: onConnect != null && connectLabel != null
          ? TextButton(onPressed: onConnect, child: Text(connectLabel!))
          : null,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            statusLabel,
            style: theme.textTheme.bodyMedium?.copyWith(color: statusColor),
          ),
          if (error != null) ...[
            const SizedBox(height: 4),
            Text(
              error!,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.error,
              ),
            ),
          ],
          ?child,
        ],
      ),
    );
  }
}

/// Maps a service's availability to the label shown under its name.
/// A failed request or the service's own error outranks a stale or
/// missing status.
String serviceStatusLabel({
  required bool hasStatus,
  bool? connected,
  bool? available,
  required String? error,
  required bool isLoading,
}) {
  if (connected == true) return 'Connected';
  if (error != null) return 'Unavailable';
  if (!hasStatus) return isLoading ? 'Checking' : 'Unknown';
  if (available == true) return 'Available';
  return 'Not connected';
}
