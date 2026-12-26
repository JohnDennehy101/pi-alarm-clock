import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_save_error.dart';

void main() {
  group('mapAlarmSaveError', () {
    test('maps a Kasa validation message to the kasa section', () {
      final mapped = mapAlarmSaveError(
        'HttpException: API request failed (400): '
        '{"error":"at least one Kasa plug is required"}',
      )!;

      expect(mapped.section, AlarmEditorSection.kasa);
      expect(mapped.message, 'at least one Kasa plug is required');
    });

    test('maps a Chromecast validation message to the chromecast section', () {
      final mapped = mapAlarmSaveError(
        'HttpException: API request failed (400): '
        '{"error":"Chromecast device is required"}',
      )!;

      expect(mapped.section, AlarmEditorSection.chromecast);
      expect(mapped.message, 'Chromecast device is required');
    });

    test('an unmapped server message falls back to the form section', () {
      final mapped = mapAlarmSaveError(
        'HttpException: API request failed (400): '
        '{"error":"alarm volume must be between 0 and 100"}',
      )!;

      expect(mapped.section, AlarmEditorSection.form);
      expect(mapped.message, 'alarm volume must be between 0 and 100');
    });

    test('a non-JSON error surfaces its raw text on the form section', () {
      final mapped = mapAlarmSaveError('SocketException: Failed host lookup')!;

      expect(mapped.section, AlarmEditorSection.form);
      expect(mapped.message, 'SocketException: Failed host lookup');
    });

    test('a JSON body without an error field falls back to the raw text', () {
      final mapped = mapAlarmSaveError(
        'HttpException: API request failed (400): {"message":"oops"}',
      )!;

      expect(mapped.section, AlarmEditorSection.form);
      expect(
        mapped.message,
        'HttpException: API request failed (400): {"message":"oops"}',
      );
    });

    test('null and blank errors map to nothing', () {
      expect(mapAlarmSaveError(null), isNull);
      expect(mapAlarmSaveError('   '), isNull);
    });
  });
}
