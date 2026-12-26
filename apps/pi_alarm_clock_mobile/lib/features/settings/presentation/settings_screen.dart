import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import 'package:pi_alarm_clock_mobile/features/settings/application/paired_devices_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/widgets/haptics_section.dart';
import 'package:pi_alarm_clock_mobile/features/settings/presentation/widgets/paired_devices_section.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/inline_error.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/loading_indicator.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/page_header.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The settings screen: the device-level haptics master switch and
/// the paired devices list with revoke. Revokes are acknowledge-based
/// — the screen renders whatever the server acknowledged, and a
/// failed revoke shows inline without breaking the screen.
class SettingsScreen extends StatefulWidget {
  const SettingsScreen({super.key});

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  @override
  void initState() {
    super.initState();

    // Loading notifies listeners, which is unsafe during the first
    // build; defer it to the first frame.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<PairedDevicesController>().load();
    });
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<PairedDevicesController>();

    return Scaffold(
      body: SafeArea(
        child: RefreshIndicator(
          onRefresh: controller.load,
          child: SingleChildScrollView(
            physics: const AlwaysScrollableScrollPhysics(),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                // Settings is a pushed page, so it carries the way
                // back rather than relying on a tab or system back.
                PageHeader(
                  title: 'Settings',
                  subtitle: 'Manage the app and its paired devices',
                  leading: IconButton(
                    tooltip: 'Back',
                    icon: const Icon(Icons.arrow_back),
                    onPressed: () => context.pop(),
                  ),
                ),
                if (controller.error != null)
                  Padding(
                    padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                    child: InlineError(
                      message: userMessage(controller.error!),
                      onRetry: controller.load,
                      onDismiss: controller.dismissError,
                    ),
                  ),
                if (controller.actionError != null)
                  Padding(
                    padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                    child: InlineError(
                      message: userMessage(controller.actionError!),
                      onDismiss: controller.dismissActionError,
                    ),
                  ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
                  child: const HapticsSection(),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
                  child: controller.isLoading && controller.devices.isEmpty
                      ? const LoadingIndicator(
                          message: 'Loading paired devices',
                        )
                      : PairedDevicesSection(
                          devices: controller.devices,
                          ownDeviceId: controller.ownDeviceId,
                          onRevoke: controller.revoke,
                        ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
