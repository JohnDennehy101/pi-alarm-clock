import 'dart:convert';

/// The editor area a failed save's server error belongs to.
enum AlarmEditorSection { kasa, chromecast, form }

/// A failed save's error mapped to the editor section that should
/// display it.
class AlarmSaveError {
  const AlarmSaveError({required this.section, required this.message});

  final AlarmEditorSection section;
  final String message;
}

/// Maps the error a failed alarm save produced to the editor section
/// that should display it.
///
/// The API services surface non-2xx responses as an HttpException whose
/// message embeds the server's JSON error body
/// (`API request failed (400): {"error": "..."}`). The server's
/// validation messages name their settings group ("at least one Kasa
/// plug is required", "Chromecast device is required"), so the message
/// text selects the section; anything else falls back to the form-level
/// banner. The raw error string is used when no server message can be
/// extracted, so network failures still surface their text.
AlarmSaveError? mapAlarmSaveError(String? error) {
  if (error == null || error.trim().isEmpty) return null;

  final message = _serverMessage(error);
  final lowered = message.toLowerCase();

  if (lowered.contains('kasa')) {
    return AlarmSaveError(section: AlarmEditorSection.kasa, message: message);
  }

  if (lowered.contains('chromecast')) {
    return AlarmSaveError(
      section: AlarmEditorSection.chromecast,
      message: message,
    );
  }

  return AlarmSaveError(section: AlarmEditorSection.form, message: message);
}

String _serverMessage(String raw) {
  final start = raw.indexOf('{');

  if (start >= 0) {
    try {
      final decoded = jsonDecode(raw.substring(start));

      if (decoded is Map<String, dynamic> && decoded['error'] is String) {
        return decoded['error'] as String;
      }
    } on FormatException {
      // Not a JSON body after all; fall through to the raw text.
    }
  }

  return raw;
}
