# Spec Delta

## ADDED Requirements

### Requirement: Collapsible service sections

The services screen SHALL present each service's controls in its own
collapsible section, with at most one section expanded at a time. A
section SHALL show the service's status while collapsed, and expanding
or collapsing SHALL NOT lose the section's state.

#### Scenario: Opening a crowded services screen

- **WHEN** the services screen opens
- **THEN** all five service sections are collapsed to their status
  lines, and every status line is visible without scrolling

#### Scenario: Expanding one service

- **WHEN** the user expands a service section while another is expanded
- **THEN** the other section collapses and the expanded one shows its
  controls in their latest acknowledged state
