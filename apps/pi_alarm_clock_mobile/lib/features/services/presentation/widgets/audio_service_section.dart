import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/devices/domain/models/radio_stations_response.dart';
import 'package:pi_alarm_clock_mobile/features/services/presentation/widgets/service_section.dart';

/// The audio section: the server audio service's availability from
/// its radio-station endpoint. Audio runs on the Pi itself, so it
/// has no connect action.
class AudioServiceSection extends StatelessWidget {
  const AudioServiceSection({
    super.key,
    required this.stations,
    required this.error,
    required this.isLoading,
  });

  final RadioStationsResponse? stations;
  final String? error;
  final bool isLoading;

  @override
  Widget build(BuildContext context) {
    final stationCount = stations?.stations.length;

    return ServiceSection(
      icon: Icons.music_note,
      title: 'Audio',
      statusLabel: error != null
          ? 'Unavailable'
          : stationCount == null
          ? (isLoading ? 'Checking' : 'Unknown')
          : '$stationCount radio stations',
      connected: error == null && stationCount != null,
      error: error,
    );
  }
}
