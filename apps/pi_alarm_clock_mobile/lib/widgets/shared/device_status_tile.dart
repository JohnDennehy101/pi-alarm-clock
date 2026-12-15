import 'package:flutter/material.dart';

class DeviceStatusTile extends StatelessWidget {
  const DeviceStatusTile({
    super.key,
    required this.icon,
    required this.title,
    required this.status,
    required this.connected,
    this.onTap,
  });

  final IconData icon;
  final String title;
  final String status;
  final bool connected;

  /// Tap action; a tile with a matching service section navigates
  /// to it. Null leaves the tile inert.
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;

    final statusColor = connected ? colors.primary : colors.onSurfaceVariant;

    final content = Column(
      children: [
        Icon(icon, size: 28, color: statusColor),
        const SizedBox(height: 12),
        Text(
          title,
          textAlign: TextAlign.center,
          style: theme.textTheme.bodyMedium?.copyWith(
            fontWeight: FontWeight.w600,
          ),
        ),
        const SizedBox(height: 4),
        Text(
          status,
          textAlign: TextAlign.center,
          style: theme.textTheme.bodySmall?.copyWith(color: statusColor),
        ),
      ],
    );

    return Card(
      // The tile states its status in text as well as color, and the
      // merged semantics node presents one sentence — "Sonos,
      // Connected" — to a screen reader instead of fragments.
      child: MergeSemantics(
        child: Semantics(
          button: onTap != null,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 16),
            child: onTap == null
                ? content
                : InkWell(onTap: onTap, child: content),
          ),
        ),
      ),
    );
  }
}
