import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/devices/domain/models/kasa_plug.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The Kasa section: service status, last error, and a connect
/// action that rediscovers the plugs, plus an on/off switch for
/// each discovered plug.
class KasaServiceSection extends StatelessWidget {
  const KasaServiceSection({
    super.key,
    required this.kasaStatus,
    required this.error,
    required this.isLoading,
    required this.onConnect,
    required this.plugs,
    required this.controlError,
    required this.onPlugOn,
    required this.onPlugOff,
    this.statusError,
    this.onRetryError,
    this.onDismissError,
    this.isExpanded = true,
    this.onHeaderTap,
  });

  final KasaStatus? kasaStatus;

  /// The last error from the Kasa status load, shown inline.
  final Object? error;
  final bool isLoading;
  final VoidCallback onConnect;

  final List<KasaPlug> plugs;

  /// The last error from a Kasa control action, shown inline.
  final Object? controlError;

  /// Server-reported status error text, shown when there is no
  /// caught error.
  final String? statusError;

  /// Retry for the failed status load; null hides the Retry action.
  final VoidCallback? onRetryError;

  /// Clears the shown caught error; null hides the dismiss
  /// affordance.
  final VoidCallback? onDismissError;

  final ValueChanged<String> onPlugOn;
  final ValueChanged<String> onPlugOff;

  final bool isExpanded;
  final VoidCallback? onHeaderTap;

  @override
  Widget build(BuildContext context) {
    return ServiceSection(
      icon: Icons.power,
      title: 'Kasa',
      statusLabel: serviceStatusLabel(
        hasStatus: kasaStatus != null,
        connected: kasaStatus?.connected,
        available: kasaStatus?.available,
        hasError: error != null || statusError != null,
        isLoading: isLoading,
      ),
      connected: kasaStatus?.connected ?? false,
      // A control failure is the freshest information, so it
      // outranks a stale status error.
      error: controlError ?? error,
      statusError: statusError,
      onRetryError: onRetryError,
      onDismissError: onDismissError,
      connectLabel: 'Connect',
      onConnect: onConnect,
      isExpanded: isExpanded,
      onHeaderTap: onHeaderTap,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const SizedBox(height: 8),
          if (plugs.isEmpty)
            const Padding(
              padding: EdgeInsets.fromLTRB(0, 0, 0, 4),
              child: Text('No plugs found.'),
            )
          else
            for (final plug in plugs)
              SwitchListTile(
                dense: true,
                contentPadding: EdgeInsets.zero,
                title: Text(plug.alias),
                subtitle: Text(plug.model),
                value: plug.isOn,
                onChanged: (isOn) {
                  if (isOn) {
                    onPlugOn(plug.id);
                  } else {
                    onPlugOff(plug.id);
                  }
                },
              ),
        ],
      ),
    );
  }
}
