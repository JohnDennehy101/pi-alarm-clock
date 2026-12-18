class Alarm {
  const Alarm({
    required this.id,
    required this.name,
    required this.time,
    required this.enabled,
    required this.days,
    this.date,
    required this.sonos,
    required this.hue,
    required this.kasa,
    required this.chromecast,
    this.createdAt,
    this.updatedAt,
  });

  final String id;
  final String name;
  final String time;
  final bool enabled;

  final List<String> days;

  final DateTime? date;

  final SonosSettings sonos;
  final HueSettings hue;
  final KasaSettings kasa;
  final ChromecastSettings chromecast;

  final DateTime? createdAt;
  final DateTime? updatedAt;

  Alarm copyWith({
    String? name,
    String? time,
    bool? enabled,
    List<String>? days,
    DateTime? date,
    SonosSettings? sonos,
    HueSettings? hue,
    KasaSettings? kasa,
    ChromecastSettings? chromecast,
  }) {
    return Alarm(
      id: id,
      name: name ?? this.name,
      time: time ?? this.time,
      enabled: enabled ?? this.enabled,
      days: days ?? this.days,
      date: date ?? this.date,
      sonos: sonos ?? this.sonos,
      hue: hue ?? this.hue,
      kasa: kasa ?? this.kasa,
      chromecast: chromecast ?? this.chromecast,
      createdAt: createdAt,
      updatedAt: updatedAt,
    );
  }

  factory Alarm.fromJson(Map<String, dynamic> json) {
    return Alarm(
      id: json['id'] as String,
      name: json['name'] as String,
      time: json['time'] as String,
      enabled: json['enabled'] as bool,
      days: (json['days'] as List<dynamic>?)?.cast<String>() ?? [],
      date: json['date'] != null
          ? DateTime.parse(json['date'] as String)
          : null,
      sonos: SonosSettings.fromJson(json['sonos'] as Map<String, dynamic>),
      hue: HueSettings.fromJson(json['hue'] as Map<String, dynamic>),
      kasa: KasaSettings.fromJson(json['kasa'] as Map<String, dynamic>),
      chromecast: ChromecastSettings.fromJson(
        json['chromecast'] as Map<String, dynamic>,
      ),
      createdAt: json['createdAt'] != null
          ? DateTime.parse(json['createdAt'] as String)
          : null,
      updatedAt: json['updatedAt'] != null
          ? DateTime.parse(json['updatedAt'] as String)
          : null,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'name': name,
      'time': time,
      'enabled': enabled,
      'days': days,
      // The server's date is a time.Time, which decodes only from
      // RFC3339; a bare YYYY-MM-DD date fails to parse.
      'date': date == null
          ? null
          : '${date!.year.toString().padLeft(4, '0')}-'
                '${date!.month.toString().padLeft(2, '0')}-'
                '${date!.day.toString().padLeft(2, '0')}T00:00:00Z',
      'sonos': sonos.toJson(),
      'hue': hue.toJson(),
      'kasa': kasa.toJson(),
      'chromecast': chromecast.toJson(),
      if (createdAt != null) 'createdAt': createdAt!.toIso8601String(),
      if (updatedAt != null) 'updatedAt': updatedAt!.toIso8601String(),
    };
  }
}

/// Mirrors the server's `alarm.SonosSettings`: an absent `enabled`
/// flag decodes as enabled, so alarms saved by clients that predate
/// the flag keep their audio.
class SonosSettings {
  const SonosSettings({
    required this.enabled,
    required this.target,
    required this.source,
    required this.volume,
    required this.gradualVolume,
    required this.volumeDuration,
  });

  final bool enabled;
  final SonosTarget target;
  final AudioSource source;
  final int volume;
  final bool gradualVolume;
  final int volumeDuration;

  factory SonosSettings.fromJson(Map<String, dynamic> json) {
    return SonosSettings(
      enabled: json['enabled'] as bool? ?? true,
      target: SonosTarget.fromJson(json['target'] as Map<String, dynamic>),
      source: AudioSource.fromJson(json['source'] as Map<String, dynamic>),
      volume: json['volume'] as int,
      gradualVolume: json['gradualVolume'] as bool,
      volumeDuration: json['volumeDuration'] as int,
    );
  }

  Map<String, dynamic> toJson() => {
    'enabled': enabled,
    'target': target.toJson(),
    'source': source.toJson(),
    'volume': volume,
    'gradualVolume': gradualVolume,
    'volumeDuration': volumeDuration,
  };
}

class SonosTarget {
  const SonosTarget({required this.type, required this.id});

  final String type;
  final String id;

  factory SonosTarget.fromJson(Map<String, dynamic> json) {
    return SonosTarget(type: json['type'] as String, id: json['id'] as String);
  }

  Map<String, dynamic> toJson() => {'type': type, 'id': id};
}

class AudioSource {
  const AudioSource({required this.type, this.uri, this.name});

  final String type;
  final String? uri;
  final String? name;

  factory AudioSource.fromJson(Map<String, dynamic> json) {
    return AudioSource(
      type: json['type'] as String,
      uri: json['uri'] as String?,
      name: json['name'] as String?,
    );
  }

  Map<String, dynamic> toJson() => {
    'type': type,
    if (uri != null) 'uri': uri,
    if (name != null) 'name': name,
  };
}

/// Mirrors the server's `alarm.KasaSettings`: `plugIds` are the stable
/// deviceIds of discovered plugs switched on when the alarm fires.
class KasaSettings {
  const KasaSettings({required this.enabled, required this.plugIds});

  final bool enabled;
  final List<String> plugIds;

  factory KasaSettings.fromJson(Map<String, dynamic> json) {
    return KasaSettings(
      enabled: json['enabled'] as bool,
      plugIds: (json['plugIds'] as List<dynamic>?)?.cast<String>() ?? [],
    );
  }

  Map<String, dynamic> toJson() => {'enabled': enabled, 'plugIds': plugIds};
}

/// Mirrors the server's `alarm.ChromecastSettings`. `boardTimeline` and
/// `boardIntro` are the board display texts the server carries verbatim;
/// the app stores them unchanged. `boardTimelinePreset` is the alarm's
/// reference to a stored board preset; the server rejects an alarm with
/// both it and `boardTimeline` set. `calendarId` is the alarm's
/// reference to the calendar its board cast renders, null meaning no
/// calendar and no-content panels. `boardIntroDuration` overrides how
/// long the board intro plays, in whole seconds.
class ChromecastSettings {
  const ChromecastSettings({
    required this.enabled,
    required this.deviceId,
    required this.displayOffsetMinutes,
    required this.displayDurationMinutes,
    required this.boardTimeline,
    required this.boardIntro,
    this.boardTimelinePreset,
    this.calendarId,
    this.boardIntroDuration,
  });

  final bool enabled;
  final String deviceId;
  final int displayOffsetMinutes;
  final int displayDurationMinutes;
  final String boardTimeline;
  final String boardIntro;

  /// The stored preset the board timeline references, or null when the
  /// alarm carries a custom order or no board timeline.
  final String? boardTimelinePreset;

  /// The calendar the alarm's board cast renders, or null when the
  /// alarm references no calendar.
  final String? calendarId;

  /// The intro duration override in whole seconds, or null when the
  /// resolved intro views' default durations apply.
  final int? boardIntroDuration;

  factory ChromecastSettings.fromJson(Map<String, dynamic> json) {
    return ChromecastSettings(
      enabled: json['enabled'] as bool,
      deviceId: json['deviceId'] as String? ?? '',
      displayOffsetMinutes: json['displayOffsetMinutes'] as int,
      displayDurationMinutes: json['displayDurationMinutes'] as int,
      boardTimeline: json['boardTimeline'] as String? ?? '',
      boardIntro: json['boardIntro'] as String? ?? '',
      boardTimelinePreset: json['boardTimelinePreset'] as String?,
      calendarId: json['calendarId'] as String?,
      boardIntroDuration: json['boardIntroDuration'] as int?,
    );
  }

  Map<String, dynamic> toJson() => {
    'enabled': enabled,
    'deviceId': deviceId,
    'displayOffsetMinutes': displayOffsetMinutes,
    'displayDurationMinutes': displayDurationMinutes,
    'boardTimeline': boardTimeline,
    // The server omits the empty reference, so an unset preset is
    // left out of the save instead of sent as null.
    'boardTimelinePreset': ?boardTimelinePreset,
    'boardIntro': boardIntro,
    // The server omits an unset reference (omitempty), so a save
    // without a calendar leaves the key out instead of sending null.
    'calendarId': ?calendarId,
    // The server omits an unset override (omitempty), so the save
    // leaves it out instead of sending null.
    'boardIntroDuration': ?boardIntroDuration,
  };
}

class HueSettings {
  const HueSettings({
    required this.enabled,
    required this.lightIds,
    required this.startBrightness,
    required this.brightness,
    required this.gradualBrightness,
    required this.brightnessDuration,
    this.colourTemperature,
  });

  final bool enabled;
  final List<String> lightIds;
  final int startBrightness;
  final int brightness;
  final bool gradualBrightness;
  final int brightnessDuration;
  final int? colourTemperature;

  factory HueSettings.fromJson(Map<String, dynamic> json) {
    return HueSettings(
      enabled: json['enabled'] as bool,
      lightIds: (json['lightIds'] as List<dynamic>?)?.cast<String>() ?? [],
      startBrightness: json['startBrightness'] as int,
      brightness: json['brightness'] as int,
      gradualBrightness: json['gradualBrightness'] as bool,
      brightnessDuration: json['brightnessDuration'] as int,
      colourTemperature: json['colourTemperature'] as int?,
    );
  }

  Map<String, dynamic> toJson() => {
    'enabled': enabled,
    'lightIds': lightIds,
    'startBrightness': startBrightness,
    'brightness': brightness,
    'gradualBrightness': gradualBrightness,
    'brightnessDuration': brightnessDuration,
    if (colourTemperature != null) 'colourTemperature': colourTemperature,
  };
}
