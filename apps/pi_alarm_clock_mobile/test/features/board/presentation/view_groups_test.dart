import 'package:flutter_test/flutter_test.dart';
import 'package:pi_alarm_clock_mobile/features/board/presentation/view_groups.dart';

void main() {
  group('canonicalViewName', () {
    test('resolves every bus alias to the canonical schedule name', () {
      for (final alias in [
        'bus',
        'buses',
        'schedule',
        'timetable',
        'bus.schedule',
        'bus.timetable',
      ]) {
        expect(canonicalViewName(alias), 'bus.schedule');
      }
    });

    test('resolves the other panels’ aliases', () {
      expect(canonicalViewName('map'), 'bus.map');
      expect(canonicalViewName('bus.map'), 'bus.map');
      expect(canonicalViewName('track'), 'bus.progress');
      expect(canonicalViewName('bus.progress'), 'bus.progress');
      expect(canonicalViewName('grid'), 'calendar.grid');
      expect(canonicalViewName('countdown'), 'calendar.countdown');
      expect(canonicalViewName('reveal'), 'calendar.reveal');
      expect(canonicalViewName('content'), 'calendar.content');
      expect(canonicalViewName('weather'), 'weather');
    });

    test('matches case-insensitively and trims whitespace', () {
      expect(canonicalViewName(' BUS '), 'bus.schedule');
    });

    test('unknown names keep themselves', () {
      expect(canonicalViewName('unknown.view'), 'unknown.view');
    });
  });

  group('viewNameCandidates', () {
    test('tries the stored name, then canonical, then the aliases', () {
      expect(viewNameCandidates('bus'), [
        'bus',
        'bus.schedule',
        'buses',
        'schedule',
        'timetable',
        'bus.timetable',
      ]);
    });

    test('a canonical stored name leads its own candidates', () {
      final candidates = viewNameCandidates('bus.schedule');

      expect(candidates.first, 'bus.schedule');
      expect(candidates, containsAll(['bus', 'schedule']));
      expect(candidates.toSet().length, candidates.length);
    });

    test('a name with no aliases is its own only candidate', () {
      expect(viewNameCandidates('weather'), ['weather']);
      expect(viewNameCandidates('unknown.view'), ['unknown.view']);
    });
  });
}
