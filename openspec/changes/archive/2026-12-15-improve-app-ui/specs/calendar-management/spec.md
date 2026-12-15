# Spec Delta

## MODIFIED Requirements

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
