# Spec Delta

## ADDED Requirements

### Requirement: First load succeeds

The calendar screen SHALL load its data on first entry without an
error state, including against a freshly started server whose calendar
cache is cold. The server's calendar configuration response SHALL NOT
report a missing entry list, and the app SHALL treat a missing entry
list as empty.

#### Scenario: Entering the calendar screen first

- **WHEN** the user opens the calendar screen against a server that was
  just started
- **THEN** the day's data renders on the first load with no error
  shown

#### Scenario: Configuration without entries

- **WHEN** the calendar configuration carries no entries
- **THEN** the app shows the entry list as empty instead of failing
