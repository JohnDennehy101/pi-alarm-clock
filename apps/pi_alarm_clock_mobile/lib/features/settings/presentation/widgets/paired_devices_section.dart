import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';

/// The paired devices list with revoke actions. Revoking always
/// goes through a confirmation dialog; revoking the device the app
/// itself is running on shows an explicit warning that the app will
/// be signed out and must pair again.
class PairedDevicesSection extends StatelessWidget {
  const PairedDevicesSection({
    super.key,
    required this.devices,
    required this.onRevoke,
    this.ownDeviceId,
  });

  final List<PairedDevice> devices;

  /// The id of the device the app itself is running on, or null
  /// when it is not known.
  final String? ownDeviceId;

  /// Dispatches the revoke of [id] once the confirmation dialog is
  /// confirmed.
  final ValueChanged<String> onRevoke;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Icon(Icons.devices_outlined),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    'Paired devices',
                    style: theme.textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            if (devices.isEmpty)
              Text(
                'No paired devices.',
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              )
            else
              for (final device in devices)
                PairedDeviceTile(
                  device: device,
                  isOwnDevice: device.id == ownDeviceId,
                  onRevoke: () => _confirmRevoke(context, device),
                ),
          ],
        ),
      ),
    );
  }

  /// Shows the confirmation dialog and dispatches the revoke only
  /// when it is confirmed.
  Future<void> _confirmRevoke(BuildContext context, PairedDevice device) async {
    final isOwnDevice = device.id == ownDeviceId;

    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Revoke ${device.name}?'),
        content: Text(
          isOwnDevice
              ? 'This is the device the app is running on. Revoking it '
                    'signs this app out and it will need to pair again.'
              : 'The device will need to pair again before it can use '
                    'the alarm clock.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialogContext, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialogContext, true),
            child: const Text('Revoke'),
          ),
        ],
      ),
    );

    if (confirmed == true) onRevoke(device.id);
  }
}

/// One paired device's row: its name, a marker when it is the
/// device the app runs on, and its revoke action.
class PairedDeviceTile extends StatelessWidget {
  const PairedDeviceTile({
    super.key,
    required this.device,
    required this.isOwnDevice,
    required this.onRevoke,
  });

  final PairedDevice device;
  final bool isOwnDevice;
  final VoidCallback onRevoke;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(device.name, style: theme.textTheme.bodyLarge),
                if (isOwnDevice)
                  Text(
                    'This device',
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
              ],
            ),
          ),
          TextButton(onPressed: onRevoke, child: const Text('Revoke')),
        ],
      ),
    );
  }
}
