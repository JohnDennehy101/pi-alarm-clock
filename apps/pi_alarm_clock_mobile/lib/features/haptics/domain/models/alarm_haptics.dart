/// One alarm's device-local haptics configuration: whether the firing
/// haptic is enabled for this alarm, and how many minutes after the
/// alarm starts it fires. Stored per device, keyed by alarm ID — not
/// in the server's alarm schema, so it never syncs across devices.
class AlarmHaptics {
  const AlarmHaptics({required this.enabled, required this.startDelayMinutes});

  /// The defaults for an alarm with no stored entry: the firing
  /// haptic is opt-in per alarm, with no start delay.
  static const defaults = AlarmHaptics(enabled: false, startDelayMinutes: 0);

  /// Whether the firing haptic is enabled for this alarm.
  final bool enabled;

  /// Minutes after the alarm starts before the haptic fires.
  final int startDelayMinutes;

  @override
  bool operator ==(Object other) =>
      other is AlarmHaptics &&
      other.enabled == enabled &&
      other.startDelayMinutes == startDelayMinutes;

  @override
  int get hashCode => Object.hash(enabled, startDelayMinutes);

  @override
  String toString() =>
      'AlarmHaptics(enabled: $enabled, startDelayMinutes: $startDelayMinutes)';
}
