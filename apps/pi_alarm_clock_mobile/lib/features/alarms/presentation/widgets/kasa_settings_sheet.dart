import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';

import '../../application/alarm_editor_controller.dart';
import '../../application/alarm_save_error.dart';
import '../../application/device_options_controller.dart';
import 'device_settings_sheet_shell.dart';

class KasaSettingsSheet extends StatelessWidget {
  const KasaSettingsSheet({super.key});

  @override
  Widget build(BuildContext context) {
    final editor = context.watch<AlarmEditorController>();
    final controller = context.watch<DeviceOptionsController>();

    return DeviceSettingsSheetShell(
      title: 'Kasa plug settings',
      child: _buildOptions(context, editor, controller),
    );
  }

  Widget _buildOptions(
    BuildContext context,
    AlarmEditorController editor,
    DeviceOptionsController controller,
  ) {
    final saveError = editor.saveError;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (saveError?.section == AlarmEditorSection.kasa) ...[
          InlineError(message: saveError!.message),
          const SizedBox(height: 16),
        ],

        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Enable Kasa plugs'),
          value: editor.kasaEnabled,
          onChanged: (value) async {
            editor.setKasaEnabled(value);

            if (value) {
              await controller.loadKasaPlugs();
            }
          },
        ),

        if (editor.kasaEnabled) ...[
          const SizedBox(height: 16),

          if (controller.isLoadingKasaPlugs)
            const LoadingIndicator()
          else if (controller.kasaError != null)
            InlineError(
              message: controller.kasaError!,
              onRetry: () => controller.loadKasaPlugs(force: true),
            )
          else if (controller.kasaPlugs.isEmpty)
            const EmptyState(message: 'No Kasa plugs found.')
          else ...[
            const Text(
              'Select plugs',
              style: TextStyle(fontWeight: FontWeight.w500),
            ),
            const SizedBox(height: 8),

            ...controller.kasaPlugs.map((plug) {
              final selected = editor.selectedKasaPlugIds.contains(plug.id);

              return CheckboxListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(plug.alias),
                value: selected,
                onChanged: (value) {
                  editor.toggleKasaPlug(plug.id, value ?? false);
                },
              );
            }),
          ],
        ],
      ],
    );
  }
}
