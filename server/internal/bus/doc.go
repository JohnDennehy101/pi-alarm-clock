// Package bus loads GTFS timetables, serves departures and live map
// positions for focus stops, and polls the realtime feed.
//
// On-disk cache of a parsed GTFS dataset. The cache is valid only
// when its header matches the schema version, the sha256 of the GTFS
// zip it was built from, and the focus stop list; any mismatch or
// decode error is a cache miss that falls back to a streaming parse,
// so a corrupt or stale cache can never serve wrong data.
//
// The stop-times section is a page-aligned flat array of
// stopDeparture rows. It is either read into the heap (level 1) or
// mapped directly from the file (level 2), keeping the ~70 MB of rows
// in the kernel page cache instead of the Go heap.
package bus
