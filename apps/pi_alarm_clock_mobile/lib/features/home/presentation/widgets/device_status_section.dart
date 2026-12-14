import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/home/domain/models/health_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/hue_status.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/sonos_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/chromecast_status_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/models/kasa_status.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/device_status_tile.dart';

class DeviceStatusSection extends StatelessWidget {
  const DeviceStatusSection({
    super.key,
    required this.isLoading,
    required this.healthStatus,
    required this.sonosResponse,
    required this.hueStatus,
    required this.kasaStatus,
    required this.chromecastResponse,
    required this.healthError,
    required this.sonosError,
    required this.hueError,
    required this.kasaError,
    required this.chromecastError,
  });

  final bool isLoading;

  final HealthStatus? healthStatus;
  final SonosResponse? sonosResponse;
  final HueStatus? hueStatus;
  final KasaStatus? kasaStatus;
  final ChromecastStatusResponse? chromecastResponse;

  final String? healthError;
  final String? sonosError;
  final String? hueError;
  final String? kasaError;
  final String? chromecastError;

  @override
  Widget build(BuildContext context) {
    final piConnected = healthStatus?.status == 'ok';
    final sonosConnected = sonosResponse?.status.available ?? false;
    final hueConnected = hueStatus?.connected ?? false;
    final kasaConnected = kasaStatus?.connected ?? false;
    final chromecastConnected = chromecastResponse?.status.connected ?? false;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Device status',
          style: Theme.of(context).textTheme.titleLarge
              ?.copyWith(fontWeight: FontWeight.w600),
        ),
        const SizedBox(height: 16),
        LayoutBuilder(
          builder: (context, constraints) {
            // Three tiles per row at the section's width, wrapping to
            // a second row for the remaining services.
            final tileWidth = (constraints.maxWidth - 24) / 3;

            Widget tile(
              IconData icon,
              String title, {
              required bool connected,
              required bool hasData,
              required String? error,
              bool? available,
            }) {
              return SizedBox(
                width: tileWidth,
                child: DeviceStatusTile(
                  icon: icon,
                  title: title,
                  status: _getStatusLabel(
                    connected: connected,
                    hasData: hasData,
                    error: error,
                    isLoading: isLoading,
                    available: available,
                  ),
                  connected: connected,
                ),
              );
            }

            return Wrap(
              spacing: 12,
              runSpacing: 12,
              children: [
                tile(
                  Icons.memory,
                  'Raspberry Pi',
                  connected: piConnected,
                  hasData: healthStatus != null,
                  error: healthError,
                ),
                tile(
                  Icons.speaker,
                  'Sonos',
                  connected: sonosConnected,
                  hasData: sonosResponse != null,
                  error: sonosError,
                  available: sonosResponse?.status.available,
                ),
                tile(
                  Icons.lightbulb_outline,
                  'Philips Hue',
                  connected: hueConnected,
                  hasData: hueStatus != null,
                  error: hueError,
                  available: hueStatus?.available,
                ),
                tile(
                  Icons.power,
                  'Kasa',
                  connected: kasaConnected,
                  hasData: kasaStatus != null,
                  error: kasaError,
                  available: kasaStatus?.available,
                ),
                tile(
                  Icons.cast,
                  'Chromecast',
                  connected: chromecastConnected,
                  hasData: chromecastResponse != null,
                  error: chromecastError,
                  available: chromecastResponse?.status.available,
                ),
              ],
            );
          },
        ),
      ],
    );
  }

  String _getStatusLabel({
    required bool connected,
    required bool hasData,
    required String? error,
    required bool isLoading,
    bool? available,
  }) {
    if (connected) return 'Connected';

    if (error != null && !hasData) return 'Unavailable';

    if (isLoading && !hasData) return 'Checking';

    if (!hasData) return 'Unknown';

    if (available == true) return 'Available';

    return 'Not connected';
  }
}
