---
name: adversarial-review
description: Load this skill after your own diff review of a task or change and before committing, to get an independent second opinion. Spawns a fresh child agent whose only job is to prove the implementation wrong. Use for every task touching concurrency, the acknowledge-settle state model, or the Go-server-to-Flutter-app contract, or when the user asks for a red-team or second-pass review.
---

# Adversarial Review

A second, independent review pass on a diff. `review-and-commit` reviews
with the plan in mind; this skill deliberately attacks the implementation
with fresh eyes. Run it after the review-and-commit review pass and
before its commit step, for every task whose failure would be expensive:
concurrency in `server/`, the acknowledge-settle state model, anything
that changes the server API the app consumes.

## 1. Establish the contract

Collect what the implementation promised: the exact task text from
`tasks.md`, the relevant spec deltas, and the diff under review
(`git diff` plus untracked files). The contract is the task text and the
spec — never the implementing agent's summary of its own work.

## 2. Spawn the attacker

Start a child agent (run_typescript `tools.agents`, e.g. an agent named
`redteam`). Its first message carries:

- The task text and the relevant spec scenario(s).
- The diff, or the file list to read with instructions to run
  `git diff` itself.
- The attack checklist below.
- Ground rules: read-only — it reports findings with file:line evidence,
  edits nothing, and "no findings" is an acceptable answer. It does not
  fix, refactor, or propose redesigns; it reports defects.

Do not share your own review conclusions. Independence is the point.
If no child-agent tooling is available in the session, run the checklist
yourself as a hostile second pass, reading only the diff and the spec.

## 3. Attack checklist

Hand the child this list, adapted per stack.

Go (`server/`):

- Mutex held across the wrong span; shared state written without the lock.
- Goroutine or channel leaks; connections, files, tickers never closed —
  especially on error paths.
- Errors swallowed (`_ =`) or wrapped so the caller cannot detect failure.
- Nil-dereference and unchecked type-assertion paths; callers of changed
  functions that were not updated.

Flutter (`apps/pi_alarm_clock_mobile/`):

- Acknowledge-settle violations: UI state changed without the
  acknowledged response, or settle paths that skip the error branch.
- `setState` after dispose; listeners and `StreamSubscription`s not
  cancelled; timers left running.
- Hardcoded colors or strings on surfaces the theme work moved to theme
  roles.
- Tests covering only the happy path; tautological tests that assert what
  the fake was configured to return and nothing about the widget.

Both:

- Anything a spec scenario requires that the diff does not deliver.
- Test assertions weakened, deleted, or skipped to get green.

## 4. Triage

Each finding gets exactly one disposition:

- Real defect: fix it directly if small and unambiguous; report it
  without redesigning if design-level (per AGENTS.md, do not silently
  redesign).
- False positive: dismiss with a one-line reason. The child's report is
  advisory; do not let it argue.

## 5. Verify and report

If any fix landed, re-run the verification commands from
`review-and-commit` before committing. Report: what was attacked, each
finding and its disposition, verification status, and whether the commit
went through. A clean adversarial pass does not replace verification; it
covers your blind spots.
