# media-library Specification

## Purpose
The server-managed image library: every image the server holds can be
browsed, images can be uploaded from the user's device, and unused
ones deleted. Media items are referenced by ID by whichever feature
needs them, so an image and a calendar are linked only by explicit
references — a media item can exist without belonging to anything.

## Requirements

### Requirement: Browsing the media library

The mobile app SHALL list every media item the server holds, each
with a preview and enough detail to tell items apart, and SHALL show
an empty state when the server holds none.

#### Scenario: Opening the library

- **WHEN** the user opens the media library from the calendar window
- **THEN** every held media item is listed with its preview

#### Scenario: An empty library

- **WHEN** the user opens the media library and the server holds no
  media
- **THEN** an empty state says so instead of an error

### Requirement: Uploading media from the device

The mobile app SHALL let the user select an image on their device and
upload it to the server's media library. A rejected upload (an
unsupported or invalid file) SHALL be explained to the user, and a
successful upload SHALL leave the new item visible in the library,
available to reference.

#### Scenario: Uploading an image

- **WHEN** the user picks an image on their device and confirms the
  upload
- **THEN** the server stores it and the library lists the new item

#### Scenario: Rejecting an invalid file

- **WHEN** the user picks a file the server refuses to store
- **THEN** the refusal is explained inline and the library is
  unchanged

### Requirement: Deleting media

The mobile app SHALL let the user delete a media item the server
holds. An item referenced by any calendar SHALL NOT be deletable, and
the refusal SHALL name what references it. Deleting an unreferenced
item SHALL remove it from the library without touching any other
item.

#### Scenario: Deleting an unused item

- **WHEN** the user deletes a media item nothing references
- **THEN** it is removed from the library and other items remain

#### Scenario: Refusing to delete a referenced item

- **WHEN** the user deletes a media item a calendar references
- **THEN** the delete is refused, the reference is named, and the
  item remains in the library

### Requirement: Media items are independent of calendars

A media item SHALL exist in the library whether or not any calendar
references it. Calendars and their content SHALL reference media by
its library identity, and deleting a calendar SHALL NOT delete the
media it referenced. The library SHALL make an item's link state
visible: whether it is referenced and by which calendars.

#### Scenario: An image with no calendar

- **WHEN** the user uploads an image and links it to no calendar
- **THEN** it remains listed in the library as unreferenced

#### Scenario: Deleting a calendar keeps its media

- **WHEN** the user deletes a calendar whose entries referenced
  media items
- **THEN** those media items remain in the library, now shown as
  unreferenced

### Requirement: Expanding a preview

The media library SHALL expand a full-size preview of an item's
image when the user taps its thumbnail, dismissable back to the
grid, and the expanded preview SHALL NOT offer or trigger any other
action.

#### Scenario: Expanding a library item

- **WHEN** the user taps an item's thumbnail in the library grid
- **THEN** the image expands to a full-size preview, and dismissing
  it returns to the grid with the item's actions unchanged
