import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';

import '../../application/alarm_editor_controller.dart';
import '../../application/alarm_save_error.dart';
import '../../application/device_options_controller.dart';
import 'device_settings_sheet_shell.dart';

class ChromecastSettingsSheet extends StatelessWidget {
  const ChromecastSettingsSheet({super.key});

  @override
  Widget build(BuildContext context) {
    final editor = context.watch<AlarmEditorController>();
    final controller = context.watch<DeviceOptionsController>();

    return DeviceSettingsSheetShell(
      title: 'Chromecast settings',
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
        if (saveError?.section == AlarmEditorSection.chromecast) ...[
          InlineError(message: saveError!.message),
          const SizedBox(height: 16),
        ],

        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Enable Chromecast display'),
          value: editor.chromecastEnabled,
          onChanged: (value) async {
            editor.setChromecastEnabled(value);

            if (value) {
              await controller.loadChromecastDevices();
            }
          },
        ),

        if (editor.chromecastEnabled) ...[
          const SizedBox(height: 16),

          if (controller.isLoadingChromecastDevices)
            const LoadingIndicator()
          else if (controller.chromecastError != null)
            InlineError(
              message: controller.chromecastError!,
              onRetry: () => controller.loadChromecastDevices(force: true),
            )
          else if (controller.chromecastDevices.isEmpty)
            const EmptyState(message: 'No Chromecast devices found.')
          else ...[
            DropdownButtonFormField<String>(
              initialValue:
                  controller.chromecastDevices.any(
                    (device) => device.id == editor.selectedChromecastDeviceId,
                  )
                  ? editor.selectedChromecastDeviceId
                  : null,
              decoration: const InputDecoration(
                labelText: 'Chromecast device',
                border: OutlineInputBorder(),
              ),
              items: controller.chromecastDevices.map((device) {
                return DropdownMenuItem<String>(
                  value: device.id,
                  child: Text(device.name),
                );
              }).toList(),
              onChanged: (deviceId) {
                if (deviceId != null) {
                  editor.setChromecastDevice(deviceId);
                }
              },
            ),

            const SizedBox(height: 16),

            _minutesField(
              label: 'Display offset (minutes)',
              value: editor.chromecastDisplayOffsetMinutes,
              onChanged: editor.setChromecastDisplayOffsetMinutes,
            ),

            const SizedBox(height: 16),

            _minutesField(
              label: 'Display duration (minutes)',
              value: editor.chromecastDisplayDurationMinutes,
              onChanged: editor.setChromecastDisplayDurationMinutes,
            ),

            const SizedBox(height: 16),

            TextFormField(
              initialValue: editor.chromecastBoardTimeline,
              decoration: const InputDecoration(
                labelText: 'Board timeline',
                border: OutlineInputBorder(),
              ),
              onChanged: editor.setChromecastBoardTimeline,
            ),

            const SizedBox(height: 16),

            TextFormField(
              initialValue: editor.chromecastBoardIntro,
              decoration: const InputDecoration(
                labelText: 'Board intro',
                border: OutlineInputBorder(),
              ),
              onChanged: editor.setChromecastBoardIntro,
            ),
          ],
        ],
      ],
    );
  }

  Widget _minutesField({
    required String label,
    required int value,
    required ValueChanged<int> onChanged,
  }) {
    return TextFormField(
      initialValue: value == 0 ? '' : '$value',
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
      decoration: InputDecoration(
        labelText: label,
        border: const OutlineInputBorder(),
      ),
      onChanged: (text) => onChanged(int.tryParse(text) ?? 0),
    );
  }
}
