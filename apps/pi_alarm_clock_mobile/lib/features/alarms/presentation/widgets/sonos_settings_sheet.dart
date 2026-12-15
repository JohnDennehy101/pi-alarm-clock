import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/empty_state.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';

import '../../application/alarm_editor_controller.dart';
import '../../application/device_options_controller.dart';
import 'device_settings_sheet_shell.dart';

class SonosSettingsSheet extends StatelessWidget {
  const SonosSettingsSheet({super.key});

  @override
  Widget build(BuildContext context) {
    final editor = context.watch<AlarmEditorController>();
    final controller = context.watch<DeviceOptionsController>();

    return DeviceSettingsSheetShell(
      title: 'Sonos settings',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Enable Sonos audio'),
            value: editor.sonosEnabled,
            onChanged: editor.setSonosEnabled,
          ),
          if (editor.sonosEnabled) ...[
            const SizedBox(height: 16),
            _buildOptions(context, editor, controller),
          ],
        ],
      ),
    );
  }

  Widget _buildOptions(
    BuildContext context,
    AlarmEditorController editor,
    DeviceOptionsController controller,
  ) {
    if (controller.isLoadingSonosGroups) {
      return const LoadingIndicator();
    }

    if (controller.sonosError != null) {
      return InlineError(
        message: controller.sonosError!,
        onRetry: () => controller.loadSonosGroups(force: true),
      );
    }

    if (controller.sonosGroups.isEmpty) {
      return const EmptyState(message: 'No Sonos groups found.');
    }

    final selectedGroupId = editor.selectedSonosGroupId;

    final selectedGroupExists = controller.sonosGroups.any(
      (group) => group.id == selectedGroupId,
    );

    final radioStations = selectedGroupId == null
        ? []
        : controller.radioStationsForGroup(selectedGroupId);

    final isLoadingStations =
        selectedGroupId != null &&
        controller.isLoadingRadioStations(selectedGroupId);

    final radioError = selectedGroupId == null
        ? null
        : controller.radioStationsError(selectedGroupId);

    final selectedStationExists = radioStations.any(
      (station) => station.uri == editor.selectedRadioUri,
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        // Sonos group
        DropdownButtonFormField<String>(
          initialValue: selectedGroupExists ? selectedGroupId : null,
          decoration: const InputDecoration(
            labelText: 'Sonos speaker group',
            border: OutlineInputBorder(),
          ),
          items: controller.sonosGroups.map((group) {
            return DropdownMenuItem<String>(
              value: group.id,
              child: Text(group.name),
            );
          }).toList(),
          onChanged: (groupId) {
            editor.setSonosGroup(groupId);

            if (groupId != null) {
              controller.loadSonosRadioStations(groupId);
            }
          },
        ),

        const SizedBox(height: 16),

        // Radio station
        if (selectedGroupId == null)
          const Text('Select a Sonos group to load its radio stations.')
        else if (isLoadingStations)
          const LoadingIndicator()
        else if (radioError != null)
          InlineError(
            message: radioError,
            onRetry: () {
              controller.loadSonosRadioStations(selectedGroupId, force: true);
            },
          )
        else if (radioStations.isEmpty)
          const EmptyState(message: 'No playable radio stations found.')
        else
          DropdownButtonFormField<String>(
            initialValue: selectedStationExists
                ? editor.selectedRadioUri
                : null,
            decoration: const InputDecoration(
              labelText: 'Radio station',
              border: OutlineInputBorder(),
            ),
            items: radioStations.map((station) {
              return DropdownMenuItem<String>(
                value: station.uri,
                child: Text(station.title),
              );
            }).toList(),
            onChanged: (uri) {
              if (uri == null) return;

              final station = radioStations.firstWhere(
                (station) => station.uri == uri,
              );

              editor.setRadioStation(station.uri, station.title);
            },
          ),

        const SizedBox(height: 24),

        // Volume
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            const Text(
              'Alarm volume',
              style: TextStyle(fontWeight: FontWeight.w500),
            ),
            Text('${editor.sonosVolume}%'),
          ],
        ),
        Slider(
          value: editor.sonosVolume.toDouble(),
          min: 0,
          max: 100,
          divisions: 100,
          label: '${editor.sonosVolume}%',
          onChanged: (value) => editor.setSonosVolume(value.round()),
        ),

        // Gradual volume
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Gradually increase volume'),
          value: editor.gradualVolume,
          onChanged: editor.setGradualVolume,
        ),

        if (editor.gradualVolume)
          DropdownButtonFormField<int>(
            initialValue: editor.volumeDuration,
            decoration: const InputDecoration(
              labelText: 'Volume increase duration',
              border: OutlineInputBorder(),
            ),
            items: [1, 2, 5, 10, 15, 30].map((duration) {
              return DropdownMenuItem<int>(
                value: duration,
                child: Text('$duration minutes'),
              );
            }).toList(),
            onChanged: (value) {
              if (value != null) {
                editor.setVolumeDuration(value);
              }
            },
          ),
      ],
    );
  }
}
