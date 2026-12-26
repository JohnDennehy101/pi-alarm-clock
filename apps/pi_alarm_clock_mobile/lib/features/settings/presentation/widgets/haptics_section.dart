import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/section_card.dart';

/// The haptics section: the device-level master switch that gates
/// every haptic on the device — key actions and firing alarms. The
/// switch renders the controller's acknowledged value and persists
/// each change through it.
class HapticsSection extends StatelessWidget {
  const HapticsSection({super.key});

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<HapticsController>();

    return SectionCard(
      icon: Icons.vibration,
      title: 'Haptics',
      child: SwitchListTile(
        contentPadding: EdgeInsets.zero,
        title: const Text('Haptic feedback'),
        subtitle: const Text('Vibrate on key actions and when an alarm fires'),
        value: controller.masterEnabled,
        onChanged: controller.setMasterEnabled,
      ),
    );
  }
}
