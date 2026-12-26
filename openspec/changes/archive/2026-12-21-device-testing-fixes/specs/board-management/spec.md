# Spec Delta

## MODIFIED Requirements

### Requirement: Preset usage is visible

The board screen's preset list SHALL show, for each preset, which
alarms reference it through their Chromecast board timeline preset or
their Chromecast board intro.

#### Scenario: An alarm uses a preset

- **WHEN** a preset is referenced by one or more alarms' Chromecast
  settings, as their board timeline preset or as their board intro
- **THEN** the preset's entry names those alarms

#### Scenario: An alarm uses a preset only as its intro

- **WHEN** a preset is referenced by an alarm's board intro and by no
  alarm's board timeline preset
- **THEN** the preset's entry names that alarm rather than indicating
  the preset is unused

#### Scenario: No alarm uses a preset

- **WHEN** no alarm references a preset through either Chromecast
  reference
- **THEN** the preset's entry indicates it is not in use by any alarm

## REMOVED Requirements

### Requirement: Tapping a preset activates it

**Reason**: Presets are applied per alarm through the alarm editor; the
board window's tap-to-apply and active-preset indicator contradicted
that model. Manual testing between alarms moves to an explicit preset
preview with a deliberate test cast instead of an implicit row tap.
**Migration**: Preview and test presets from the board window's preset
preview (step-through on the phone plus an explicit test cast to the
Chromecast). Apply presets to real displays per alarm in the alarm
editor's Chromecast settings.

## ADDED Requirements

### Requirement: Preset list is manage-only

The board window's preset list SHALL offer viewing, editing, deleting,
and previewing presets, and SHALL NOT apply a preset to the live board
when a preset row is tapped or identify an active preset. Presets SHALL
be applied to a real display only through an alarm's Chromecast
settings in the alarm editor or through the preview's explicit test
cast.

#### Scenario: Tapping a preset row in the board window

- **WHEN** the user taps a preset row in the board window's preset list
- **THEN** the live board is unchanged and no preset is identified as
  active

#### Scenario: Applying a preset to an alarm

- **WHEN** the user picks a preset in an alarm editor's Chromecast
  settings and saves
- **THEN** that alarm's board cast uses the preset's composition

### Requirement: Preset preview steps through the composition

The board window SHALL offer a preview for each preset that steps
through the composition on the phone: every step shows its view's
live-rendered preview with its duration and refresh labels, and the
user can move between steps.

#### Scenario: Stepping through a preset's steps

- **WHEN** the user opens a preset's preview and moves to the next step
- **THEN** the preview shows that step's view render with its duration
  and refresh labels, and the step position within the composition

#### Scenario: A step with default timing

- **WHEN** a step carries no duration or refresh override
- **THEN** the preview labels it with the view's default timing from the
  catalog

### Requirement: Preset preview offers an explicit test cast

The preset preview SHALL offer an explicit test action that casts the
preset to the paired Chromecast so the user can watch it cycle on the
device between alarms.

#### Scenario: Testing a preset on the Chromecast

- **WHEN** the user triggers the preview's test cast
- **THEN** the paired Chromecast shows the preset cycling, as an
  explicit user action rather than a side effect of browsing the list
