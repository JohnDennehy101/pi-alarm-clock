# Pi Alarm Clock

Raspberry Pi alarm clock: a Go API server (`server/`) and a mobile app
(`apps/pi_alarm_clock_mobile/`). Development happens on macOS; deployment to
the Raspberry Pi happens only when a piece of work is complete.

## Commands

Go build is sandboxed within the pi agent: the sandbox cannot use the
default Go cache, so every `go build`/`go vet` (and other `go` invocations)
run with a separate cache. All Go work happens from `server/`:

```bash
cd server
GOCACHE=/tmp/go-build-cache go build ./...   # must pass before any task is done
GOCACHE=/tmp/go-build-cache go test ./...    # full suite; run the targeted package during work
gofmt -l .            # must print nothing for files you touched
```

Build/vet smoke check:

```bash
cd server && GOCACHE=/tmp/go-build-cache go build ./... && GOCACHE=/tmp/go-build-cache go vet ./... && echo BUILD-VET-OK
```

Flutter work happens from `apps/pi_alarm_clock_mobile/`:

```bash
cd apps/pi_alarm_clock_mobile
flutter pub get      # after changing pubspec dependencies
flutter analyze      # must be clean before any task is done
flutter test         # full suite; one file: flutter test test/<name>_test.dart
dart format --output=none --set-exit-if-changed .   # must exit 0
flutter build apk --debug   # smoke build; the server never depends on the app
```

## Conventions

- Match the style of the package you are editing: table-driven tests, stdlib
  only unless the package already uses a helper, error wrapping with
  `fmt.Errorf("...: %w", err)`.
- Dart is formatted by `dart format`, never hand-wrapped: run it on the
  files you touched before declaring done.
- Comments: doc comments on exported identifiers and comments that explain
  a non-obvious choice (protocol facts, hardware quirks, traps). No
  narration of the obvious, no implementation history — the code is the
  source of truth.
- Assertions must reflect the code's ACTUAL current behavior. If a test or
  task reveals a bug in production code, do not fix it silently: report it
  and stop, unless the task explicitly says to change that code.
- `server/third_party/` is off-limits. It holds a vendored, locally patched
  `go-chromecast`; do not modify or "upgrade" it unless the task names it.
- Verify before declaring done: a task is complete only when its stated
  verification command (or `go build ./... && go test ./...` for general
  work) actually passes. Never claim success you have not run.
- If a verification fails and the fix is outside the task's stated scope,
  stop and report instead of expanding scope.
- Implementation agents do not commit. The orchestrator commits through the
  review-and-commit skill once a task's diff has been reviewed and verified.
- Do not push or open PRs unless explicitly asked.

## OpenSpec workflow

Planned changes live in `openspec/changes/<name>/`: `proposal.md` (why),
`specs/` (behavior contract), `design.md` (how), `tasks.md` (work
breakdown). The main specs in `openspec/specs/` are updated by the
orchestrator at archive time — do not edit them during implementation.

- After `openspec-propose` or `openspec-update-change`, and again before
  archiving, the orchestrator runs the spec-review skill on the change's
  artifacts: requirement quality, delta hygiene against the main specs,
  and two-way task traceability.
- Implement tasks in `tasks.md` order, one group at a time.
- Tick a task's checkbox in `tasks.md` only after its verification passes.
- After each task, the orchestrator runs the review-and-commit skill: diff
  review, comment cleanup, build/vet/test, one commit per task. For a
  task touching concurrency, the acknowledge-settle state model, or the
  server-app API contract, an adversarial-review pass runs before the
  commit step.
- Do not modify `proposal.md`, `design.md`, or `specs/` while implementing.

## Agent split

Mistral Vibe orchestrates: explore, propose, review diffs, run the full test
suite, archive changes. The `pi` agent (local Qwen via oMLX) implements
`tasks.md` groups. Implementation sessions are pointed at a change's
`design.md` and `tasks.md` — everything else is read on demand. When a
task writes or adapts Flutter tests, the implementation session loads
the flutter-test-conventions skill first.

OpenSpec is installed on the machine via `npx @fission-ai/openspec`
(run it as `npx @fission-ai/openspec <command>`; there is no bare
`openspec` binary). Implementation agents work from the change files
directly and tick `tasks.md` checkboxes by editing the file.
