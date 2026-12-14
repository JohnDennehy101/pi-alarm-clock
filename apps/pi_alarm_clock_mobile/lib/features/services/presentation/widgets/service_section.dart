import 'package:flutter/material.dart';

/// The card shell shared by every services section: service name,
/// status line, last error, and an optional connect/rediscover
/// action. [child] renders below the header for service content.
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

    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 8, 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(icon, color: statusColor),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        title,
                        style: theme.textTheme.titleMedium?.copyWith(
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      const SizedBox(height: 2),
                      Text(
                        statusLabel,
                        style: theme.textTheme.bodyMedium?.copyWith(
                          color: statusColor,
                        ),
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
                    ],
                  ),
                ),
                if (onConnect != null && connectLabel != null)
                  TextButton(onPressed: onConnect, child: Text(connectLabel!)),
              ],
            ),
            ?child,
          ],
        ),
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
