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
    this.isExpanded = true,
    this.onHeaderTap,
  });

  final KasaStatus? kasaStatus;
  final String? error;
  final bool isLoading;
  final VoidCallback onConnect;

  final List<KasaPlug> plugs;

  /// The last error from a Kasa control action, shown inline.
  final String? controlError;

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
        error: error ?? kasaStatus?.error,
        isLoading: isLoading,
      ),
      connected: kasaStatus?.connected ?? false,
      // A control failure is the freshest information, so it
      // outranks a stale status error.
      error: controlError ?? error ?? kasaStatus?.error,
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
