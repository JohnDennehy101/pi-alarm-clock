# Spec Delta

## ADDED Requirements

### Requirement: Render controls remain usable on narrow screens

The video render section's panel choice, date choice, and render
trigger SHALL remain fully visible and tappable on narrow screens: when
the section is too narrow for the controls to sit in one row, they SHALL
stack vertically instead of overflowing or shrinking off-screen.

#### Scenario: Render section on a narrow screen

- **WHEN** the user opens the video render section on a screen too
  narrow for the panel, date, and render controls to fit in one row
- **THEN** the controls stack vertically and each remains fully visible
  and tappable

#### Scenario: Render section on a wide screen

- **WHEN** the section is wide enough for the controls to fit in one row
- **THEN** the controls keep their single-row layout
