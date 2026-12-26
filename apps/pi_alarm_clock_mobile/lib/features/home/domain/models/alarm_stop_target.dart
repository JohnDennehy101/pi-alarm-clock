/// A service of a firing alarm that the stop control can act on.
/// Kasa has one target per plug, because each plug is stopped by its
/// own call.
enum AlarmStopService { audio, sonos, hue, kasa, chromecast }

/// One stoppable target of a firing alarm — one row per configured
/// target, named as the alarm settings name it. [key] identifies the
/// target so the controller can track each one's in-flight and
/// outcome state independently.
class AlarmStopTarget {
  const AlarmStopTarget(this.service, {this.plugId, this.name});

  final AlarmStopService service;

  /// Set only for Kasa targets, which stop per plug.
  final String? plugId;

  /// The target's display name, resolved from the discovered device
  /// listings when the alarm started firing; null leaves the label
  /// generic. Display only — the target's identity stays [key], so a
  /// renamed device keeps its in-flight and outcome state.
  final String? name;

  String get key => plugId == null ? service.name : '${service.name}:$plugId';

  String get label =>
      name ??
      switch (service) {
        AlarmStopService.audio => 'Audio',
        AlarmStopService.sonos => 'Sonos',
        AlarmStopService.hue => 'Hue lights',
        AlarmStopService.kasa => 'Kasa plug',
        AlarmStopService.chromecast => 'Chromecast',
      };
}
