import 'package:flutter/material.dart';

/// The one card shell used by every section in the app: icon, title,
/// an optional trailing action, and the section content below.
class SectionCard extends StatelessWidget {
  const SectionCard({
    super.key,
    required this.icon,
    required this.title,
    required this.child,
    this.trailing,
    this.iconColor,
    this.onHeaderTap,
    this.isExpanded = true,
  });

  final IconData icon;
  final String title;
  final Widget? trailing;
  final Widget child;

  /// Tints the icon (e.g. to reflect a service's connection state);
  /// null keeps the theme's default icon color.
  final Color? iconColor;

  /// When non-null, the header becomes tappable and shows a chevron
  /// reflecting [isExpanded]. What stays visible while collapsed is
  /// the caller's [child]'s own business.
  final VoidCallback? onHeaderTap;

  /// Whether the section is expanded; only meaningful with
  /// [onHeaderTap], where it picks the chevron.
  final bool isExpanded;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    final header = Row(
      children: [
        Icon(icon, color: iconColor),
        const SizedBox(width: 12),
        Expanded(
          child: Text(
            title,
            style: theme.textTheme.titleMedium?.copyWith(
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
        ?trailing,
        if (onHeaderTap != null)
          Icon(isExpanded ? Icons.expand_more : Icons.chevron_right),
      ],
    );

    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (onHeaderTap == null)
              header
            else
              InkWell(onTap: onHeaderTap, child: header),
            const SizedBox(height: 8),
            child,
          ],
        ),
      ),
    );
  }
}
