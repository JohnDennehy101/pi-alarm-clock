/// A service of a firing alarm that the stop control can act on.
/// Kasa has one target per plug, because each plug is stopped by its
/// own call.
enum AlarmStopService { audio, sonos, hue, kasa, chromecast }

/// One stoppable service of a firing alarm. [key] identifies the
/// target so the controller can track each one's in-flight and
/// outcome state independently.
class AlarmStopTarget {
  const AlarmStopTarget(this.service, {this.plugId});

  final AlarmStopService service;

  /// Set only for Kasa targets.
  final String? plugId;

  String get key => plugId == null ? service.name : '${service.name}:$plugId';

  String get label => switch (service) {
    AlarmStopService.audio => 'Audio',
    AlarmStopService.sonos => 'Sonos',
    AlarmStopService.hue => 'Hue lights',
    AlarmStopService.kasa => 'Kasa plug $plugId',
    AlarmStopService.chromecast => 'Chromecast',
  };
}
