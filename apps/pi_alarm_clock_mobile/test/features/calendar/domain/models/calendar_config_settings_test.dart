import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/models/calendar_config_settings.dart';

void main() {
  group('CalendarConfigSettings.fromJson', () {
    test('parses a config without an entries list as empty', () {
      final settings = CalendarConfigSettings.fromJson({
        'themes': {
          'Classic': {'name': 'Classic'},
        },
        'grid': 'grid3x4',
        'adventImages': 'advent',
      });

      expect(settings.entries, isEmpty);
      expect(settings.grid, 'grid3x4');
      expect(settings.adventImages, 'advent');
      expect(settings.themes.keys, contains('Classic'));
      expect(settings.adventActive, isNull);
    });

    test('parses the entries list when present', () {
      final settings = CalendarConfigSettings.fromJson({
        'themes': <String, dynamic>{},
        'grid': 'grid4x5',
        'adventImages': 'advent2',
        'entries': [
          {'date': '2025-12-01', 'image': 'day1.png', 'message': 'Hello'},
        ],
        'adventActive': ['day1.png', 'day2.png'],
      });

      expect(settings.entries, hasLength(1));
      expect(settings.entries.single.date, '2025-12-01');
      expect(settings.entries.single.image, 'day1.png');
      expect(settings.entries.single.message, 'Hello');
      expect(settings.adventActive, ['day1.png', 'day2.png']);
    });
  });
}
