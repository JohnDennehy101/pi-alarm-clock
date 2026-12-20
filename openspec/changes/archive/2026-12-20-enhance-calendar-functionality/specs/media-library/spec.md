# Media Library Specification (delta)

## ADDED Requirements

### Requirement: Expanding a preview

The media library SHALL expand a full-size preview of an item's
image when the user taps its thumbnail, dismissable back to the
grid, and the expanded preview SHALL NOT offer or trigger any other
action.

#### Scenario: Expanding a library item

- **WHEN** the user taps an item's thumbnail in the library grid
- **THEN** the image expands to a full-size preview, and dismissing
  it returns to the grid with the item's actions unchanged
