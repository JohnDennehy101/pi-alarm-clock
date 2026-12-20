import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/alarm_stop_target.dart';

void main() {
  group('AlarmStopTarget.label', () {
    test('a Kasa target renders its resolved display name', () {
      const target = AlarmStopTarget(
        AlarmStopService.kasa,
        plugId: 'plug-1',
        plugAlias: 'Christmas lights',
      );

      expect(target.label, 'Christmas lights');
    });

    test('a Kasa target without a resolved name shows a generic label, '
        'never the raw device id', () {
      const target = AlarmStopTarget(AlarmStopService.kasa, plugId: 'plug-1');

      expect(target.label, 'Kasa plug');
      expect(target.label, isNot(contains('plug-1')));
    });

    test('other services keep their labels', () {
      expect(const AlarmStopTarget(AlarmStopService.audio).label, 'Audio');
      expect(const AlarmStopTarget(AlarmStopService.sonos).label, 'Sonos');
      expect(const AlarmStopTarget(AlarmStopService.hue).label, 'Hue lights');
      expect(
        const AlarmStopTarget(AlarmStopService.chromecast).label,
        'Chromecast',
      );
    });
  });

  group('AlarmStopTarget.key', () {
    test('identity stays the plug id, not the display name', () {
      const target = AlarmStopTarget(
        AlarmStopService.kasa,
        plugId: 'plug-1',
        plugAlias: 'Christmas lights',
      );

      expect(target.key, 'kasa:plug-1');
    });

    test('a target without a plug id keys by service name', () {
      expect(const AlarmStopTarget(AlarmStopService.audio).key, 'audio');
    });
  });
}
