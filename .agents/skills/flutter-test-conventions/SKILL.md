---
name: flutter-test-conventions
description: Load this skill before writing or adapting tests in apps/pi_alarm_clock_mobile — widget tests, controller tests, or fakes. Encodes this repo's conventions: hand-written fakes, acknowledge-settle assertions, failure-path coverage, and the honesty rules from AGENTS.md.
---

# Flutter Test Conventions

How tests are written in `apps/pi_alarm_clock_mobile/`. Follow these for
every new or adapted test. When a task says "verify with widget tests",
this is what that means.

## Layout

- `test/` mirrors `lib/`:
  `test/features/<feature>/{application,domain,presentation,infra}/...`,
  `test/widgets/shared/...`, `test/app/...`. One test file per lib file,
  same basename plus `_test.dart`.
- Run one file from `apps/pi_alarm_clock_mobile/`:
  `flutter test test/<path>_test.dart`. Before declaring done:
  `flutter analyze` clean and `dart format` applied to the files touched.

## Fakes, not mocks

No mocking libraries — none are in pubspec. Write a private fake
implementing the domain interface:

```dart
/// Fake [BoardApi] with per-endpoint errors, call counters, and the
/// last dispatched arguments, so screen tests can assert what each
/// edit dispatches and how the screen settles on the acknowledged
/// response.
class _FakeBoardApi implements BoardApi {
  BoardTimelineResponse timelineResponse = _timeline();

  Object? updateViewError;
  int updateViewCalls = 0;
  String? lastUpdatedView;

  @override
  Future<BoardTimelineResponse> updateTimelineView(
    String view, {
    int? durationSeconds,
    int? refreshSeconds,
  }) async {
    updateViewCalls++;
    if (updateViewError != null) throw updateViewError!;
    return timelineResponse;
  }

  // Endpoints a test does not exercise throw UnimplementedError().
}
```

- Per-endpoint error slots, call counters, and last-arguments capture:
  the tests assert both what an edit dispatches and how the UI settles.
- Unused endpoints throw `UnimplementedError()` so unintended calls fail
  loudly.
- Model fixtures are `const` instances, plus a small builder helper for
  responses with overridable parts.
- Keep the doc comment on the fake: it states what the fake lets tests
  assert.

## Widget tests

- Pump the smallest tree that renders the subject:
  `MaterialApp(home: Scaffold(body: <subject>))` for components; screens
  are pumped with the same `provider` wiring the app uses (see `di.dart`
  and the existing screen tests).
- Find by visible text first; semantics labels where a task adds them.
  Finding by constructor type is acceptable for shared components
  (existing tests use both), but each constructor find is a coupling the
  next refactor has to adapt.
- Settle before asserting: `await tester.pumpAndSettle()` after
  dispatching, so assertions see the settled state, never mid-animation.
  For infinite animations, advance with fixed-duration `pump()` calls
  instead.
- Timers and polling (video render polling): use `fake_async` and make
  every started timer complete or be cancelled — a pending timer fails
  the test. Never depend on real wall-clock time.

## Acknowledge-settle assertions

The app's state model: an edit dispatches, and the UI shows the
acknowledged server response once it returns. A behavior test asserts
both sides:

1. The dispatch: the fake's counters and captured arguments show the
   right call was made — and that a cancel or invalid input made no
   call at all.
2. The settle: the rendered UI reflects the acknowledged response,
   including the error branch when the fake was set to fail.

Happy-path-only tests are the most common review rejection: every
user-visible error state a task names needs a test with the failing
fake.

## Honesty

- Assertions reflect the code's ACTUAL behavior (AGENTS.md). If a test
  reveals a production bug, do not fix the code silently and do not bend
  the assertion: report it and stop.
- Never weaken, delete, or `skip` an assertion to get a suite green.
- A test declared done must have actually run; when reporting a red
  suite, paste the failure output, never a summary verdict.
