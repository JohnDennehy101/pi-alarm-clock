# Spec Delta

## ADDED Requirements

### Requirement: View timing is chosen, not typed

The board view's duration and refresh SHALL be chosen from a picker of
common values with a custom option, instead of typed as free text. An
invalid custom value SHALL be explained and rejected at the field.

#### Scenario: Changing a view's duration

- **WHEN** the user edits a view's timing
- **THEN** they pick the duration and refresh from common values (for
  example 30 seconds, 1, 2, and 5 minutes) or enter a custom one, and
  an invalid custom value shows a validation message without a request
  being sent
