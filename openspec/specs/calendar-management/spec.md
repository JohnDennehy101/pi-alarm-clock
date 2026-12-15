# Calendar Management Specification

## Purpose

The mobile app manages calendar day entries, advent assignments, the
image configuration, and the seasonal video render through the calendar
endpoints.

## Requirements

### Requirement: Calendar day management

The mobile app SHALL show a day's calendar and SHALL create and delete
entries for a date through the calendar entry endpoints.

#### Scenario: Adding an entry

- **WHEN** the user adds an entry for a date
- **THEN** it is saved through the entry endpoint and appears in that
  day's view

#### Scenario: Deleting an entry

- **WHEN** the user deletes a date's entry
- **THEN** it is removed and the day view updates

### Requirement: Advent assignments

The mobile app SHALL list the advent assignments and SHALL set the
assignment for a date.

#### Scenario: Assigning an advent entry

- **WHEN** the user sets a date's advent assignment
- **THEN** the assignment is saved and the list reflects it

### Requirement: Calendar images and video

The mobile app SHALL edit the calendar image configuration and SHALL
trigger the calendar video render and show its progress from the status
endpoint. The image configuration and video render SHALL be reached
from a subpage of the calendar screen, keeping the main calendar screen
to day browsing, entries, and advent assignments.

#### Scenario: Rendering the video

- **WHEN** the user triggers the render
- **THEN** the render starts and its status is shown until it completes
  or fails

#### Scenario: Reaching the media tools

- **WHEN** the user opens the image configuration or the video render
  from the calendar screen
- **THEN** they reach them on a subpage of the calendar screen, and the
  main calendar screen shows only day browsing, entries, and advent
  assignments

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
