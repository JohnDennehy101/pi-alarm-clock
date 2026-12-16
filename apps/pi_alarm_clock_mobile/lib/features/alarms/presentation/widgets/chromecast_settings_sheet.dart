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

  /// Dropdown entry standing for a view order typed by hand rather
  /// than picked from a preset. Not a valid preset name, so a stored
  /// value can never resolve to it by accident.
  static const customTimelineValue = '__custom__';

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
              await Future.wait([
                controller.loadChromecastDevices(),
                controller.loadBoardPresets(),
                controller.loadBoardViews(),
              ]);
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

            _boardTimelineOptions(editor, controller),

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

  /// The preset picker plus the free-text field it reveals. A stored
  /// order matching a preset name exactly selects that preset; anything
  /// else is a custom order shown as "Custom…" with its raw value.
  Widget _boardTimelineOptions(
    AlarmEditorController editor,
    DeviceOptionsController controller,
  ) {
    if (controller.isLoadingBoardPresets) {
      return const LoadingIndicator();
    }

    // Without presets there is nothing to choose, but a custom order is
    // still enterable.
    if (controller.boardPresetsError != null) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          InlineError(
            message: controller.boardPresetsError!,
            onRetry: () => controller.loadBoardPresets(force: true),
          ),
          const SizedBox(height: 16),
          _boardTimelineField(editor),
        ],
      );
    }

    final isCustom = !controller.boardPresets.any(
      (preset) => preset.name == editor.chromecastBoardTimeline,
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        DropdownButtonFormField<String>(
          initialValue: isCustom
              ? customTimelineValue
              : editor.chromecastBoardTimeline,
          decoration: const InputDecoration(
            labelText: 'Board timeline preset',
            border: OutlineInputBorder(),
          ),
          items: [
            for (final preset in controller.boardPresets)
              DropdownMenuItem<String>(
                value: preset.name,
                child: Text(preset.name),
              ),
            const DropdownMenuItem<String>(
              value: customTimelineValue,
              child: Text('Custom…'),
            ),
          ],
          onChanged: (value) {
            if (value == null) return;
            // Moving to "Custom…" clears the stored order so the stored
            // value keeps agreeing with the selection it implies.
            editor.setChromecastBoardTimeline(
              value == customTimelineValue ? '' : value,
            );
          },
        ),
        if (isCustom) ...[
          const SizedBox(height: 16),
          _boardTimelineField(editor),
        ],
      ],
    );
  }

  Widget _boardTimelineField(AlarmEditorController editor) {
    return TextFormField(
      initialValue: editor.chromecastBoardTimeline,
      decoration: const InputDecoration(
        labelText: 'Board timeline',
        border: OutlineInputBorder(),
      ),
      onChanged: editor.setChromecastBoardTimeline,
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
