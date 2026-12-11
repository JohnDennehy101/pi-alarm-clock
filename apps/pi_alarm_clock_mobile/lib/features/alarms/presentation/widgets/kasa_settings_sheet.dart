import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../application/alarm_editor_controller.dart';
import '../../application/alarm_save_error.dart';
import '../../application/device_options_controller.dart';

class KasaSettingsSheet extends StatelessWidget {
  const KasaSettingsSheet({super.key});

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
                'Kasa plug settings',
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
        if (saveError?.section == AlarmEditorSection.kasa) ...[
          Text(
            saveError!.message,
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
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
            const Center(
              child: Padding(
                padding: EdgeInsets.all(16),
                child: CircularProgressIndicator(),
              ),
            )
          else if (controller.kasaError != null)
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(controller.kasaError!),
                TextButton(
                  onPressed: () => controller.loadKasaPlugs(force: true),
                  child: const Text('Retry'),
                ),
              ],
            )
          else if (controller.kasaPlugs.isEmpty)
            const Text('No Kasa plugs found.')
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
