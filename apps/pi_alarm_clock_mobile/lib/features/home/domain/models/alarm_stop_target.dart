/// A service of a firing alarm that the stop control can act on.
/// Kasa has one target per plug, because each plug is stopped by its
/// own call.
enum AlarmStopService { audio, sonos, hue, kasa, chromecast }

/// One stoppable service of a firing alarm. [key] identifies the
/// target so the controller can track each one's in-flight and
/// outcome state independently.
class AlarmStopTarget {
  const AlarmStopTarget(this.service, {this.plugId, this.plugAlias});

  final AlarmStopService service;

  /// Set only for Kasa targets.
  final String? plugId;

  /// The plug's display name, set only for Kasa targets when it was
  /// resolved from the discovered plug list; null leaves the label
  /// generic. Display only — the target's identity stays [plugId], so
  /// a renamed plug keeps its in-flight and outcome state.
  final String? plugAlias;

  String get key => plugId == null ? service.name : '${service.name}:$plugId';

  String get label => switch (service) {
    AlarmStopService.audio => 'Audio',
    AlarmStopService.sonos => 'Sonos',
    AlarmStopService.hue => 'Hue lights',
    AlarmStopService.kasa => plugAlias ?? 'Kasa plug',
    AlarmStopService.chromecast => 'Chromecast',
  };
}
