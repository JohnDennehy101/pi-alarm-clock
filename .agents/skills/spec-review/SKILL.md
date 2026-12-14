---
name: spec-review
description: Load this skill to semantically review an OpenSpec change's planning artifacts (proposal, spec deltas, design, tasks) before implementation starts, or to re-check them before archiving. Use after openspec-propose or openspec-update-change, or when the user asks for a spec review.
---

# Spec Review

`openspec validate` checks schema. This skill checks meaning: whether the
change's artifacts describe the right system, consistently, in a form that
implementation and tests can actually verify.

## When to run

- After `openspec-propose` or `openspec-update-change` produces or revises
  a change's artifacts, before any implementation starts.
- Before `openspec-archive-change`, on the final state of the artifacts.
- During implementation, artifacts other than `tasks.md` checkboxes are
  frozen (see AGENTS.md): report drift instead of editing.

## 1. Read everything

Read the change's `proposal.md`, every file under `specs/`, `design.md`,
and `tasks.md`, plus the main spec in `openspec/specs/` for each capability
the deltas touch. Deltas must apply cleanly against the real main specs,
not against an imagined version of them.

## 2. Requirement quality

For every requirement and scenario in the deltas:

- Testable: each scenario states an observable behavior with a trigger and
  an outcome someone can assert. "The screen feels calm" is not; "the
  clock renders as the largest text element on the home screen" is.
- Atomic: one behavior per scenario. Split scenarios that AND several
  unrelated outcomes.
- Declarative: WHEN/THEN describing the system, not the code. Widget,
  class, and package names belong in `design.md`, not in specs — unless
  the name is itself the contract (an API route, a config field).
- No duplication: two requirements must not cover the same behavior.
  Overlaps get satisfied twice or the tests drift apart.

## 3. Delta hygiene

- `ADDED` requirements must not restate what a main spec already requires.
- `MODIFIED` requirements must name requirements that actually exist in
  the main spec, and their scenarios are complete replacements, not
  prose diffs of the old text.
- `REMOVED` requirements must name existing requirements, and the
  proposal must justify each removal.
- Scenario headers within a requirement must stay distinct.

## 4. Task traceability

Cross-check `tasks.md` against the deltas in both directions:

- Every task traces to a requirement or scenario it implements. An orphan
  task means either missing spec coverage or scope creep.
- Every scenario has at least one task that implements and verifies it.
  Uncovered scenarios surface mid-implementation as surprises.
- Every task's verification criterion names a concrete, runnable gate
  ("widget tests: X does Y", `flutter test`, `go test ./...`) — not
  "works" or "looks right". A criterion that cannot fail is not a
  criterion.

## 5. Cross-artifact consistency

- The proposal's What Changes list matches the deltas: nothing claimed
  but unspecced, nothing specced but unclaimed.
- `design.md` decisions contradict no scenario; any design detail that
  changes observable behavior must appear in the specs too.
- The proposal's Impact section matches what the tasks actually touch.

## 6. Validate

Run `openspec validate` against the change (orchestrator-only; the CLI is
not available to implementation agents). Schema failures found here are
fixed before the review is done.

## 7. Report and fix

At planning time, fix the artifacts directly and list every edit. When a
finding is a genuine open decision (two valid designs, a missing product
choice), stop and ask the user rather than picking silently. Report:
findings, what was edited, what remains open.
