# Alarm Management Specification (delta)

## ADDED Requirements

### Requirement: Calendar selection in the alarm editor

The alarm editor's Chromecast settings SHALL let the user choose the
calendar the alarm's board cast renders, from the calendars the
server exposes, with a no-calendar option. The selection SHALL be
stored as the alarm's calendar reference, and an unknown calendar
reference SHALL be rejected at save with the offending field named.
The board's calendar panels during the alarm SHALL render the chosen
calendar; with no calendar chosen they SHALL render no calendar
content.

#### Scenario: Choosing a calendar

- **WHEN** the user selects a calendar in the alarm's Chromecast
  settings and saves the alarm
- **THEN** the alarm stores the calendar reference, and saving then
  reloading the alarm shows the same calendar selected

#### Scenario: Choosing no calendar

- **WHEN** the user selects the no-calendar option and saves the
  alarm
- **THEN** the alarm stores no calendar reference, and the board's
  calendar panels render no calendar content during that alarm

#### Scenario: An unknown calendar is rejected

- **WHEN** the alarm is saved with a calendar reference the server
  does not hold
- **THEN** the save is rejected naming the calendar field, and the
  alarm keeps its previously stored settings

#### Scenario: Calendars unavailable at edit time

- **WHEN** the calendar list cannot be loaded while editing an alarm
- **THEN** the editor explains the failure, the previously stored
  calendar is preserved, and saving keeps it unchanged

#### Scenario: The alarm's board renders the chosen calendar

- **WHEN** an alarm with a calendar reference fires and casts its
  board timeline
- **THEN** the board's calendar panels resolve that calendar's
  content for the cast's dates
