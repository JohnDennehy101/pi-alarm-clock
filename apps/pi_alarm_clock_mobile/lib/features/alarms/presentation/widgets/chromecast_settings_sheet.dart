import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';

import '../../application/alarm_editor_controller.dart';
import '../../application/alarm_save_error.dart';
import '../../application/device_options_controller.dart';

class ChromecastSettingsSheet extends StatelessWidget {
  const ChromecastSettingsSheet({super.key});

  @override
  Widget build(BuildContext context) {
    final editor = context.watch<AlarmEditorController>();
    final controller = context.watch<DeviceOptionsController>();

    return SizedBox(
      height: MediaQuery.of(context).size.height * 0.85,
      child: Column(
        children: [
          const Padding(
            padding: EdgeInsets.fromLTRB(24, 8, 24, 16),
            child: Align(
              alignment: Alignment.centerLeft,
              child: Text(
                'Chromecast settings',
                style: TextStyle(fontSize: 20, fontWeight: FontWeight.w600),
              ),
            ),
          ),
          const Divider(height: 1),
          Expanded(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(24),
              child: _buildOptions(context, editor, controller),
            ),
          ),
          const Divider(height: 1),
          Padding(
            padding: const EdgeInsets.all(16),
            child: SizedBox(
              width: double.infinity,
              child: FilledButton(
                onPressed: () => Navigator.pop(context),
                child: const Text('Done'),
              ),
            ),
          ),
        ],
      ),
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
          Text(
            saveError!.message,
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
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
            const Center(
              child: Padding(
                padding: EdgeInsets.all(16),
                child: CircularProgressIndicator(),
              ),
            )
          else if (controller.chromecastError != null)
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(controller.chromecastError!),
                TextButton(
                  onPressed: () =>
                      controller.loadChromecastDevices(force: true),
                  child: const Text('Retry'),
                ),
              ],
            )
          else if (controller.chromecastDevices.isEmpty)
            const Text('No Chromecast devices found.')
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
