package bus

import (
	"time"
	"unsafe"
)

// cacheDecodeContext carries the parameters every cache decode shares:
// the GTFS fingerprint the cache must match, the timezone stop times
// resolve in, and the focus stops the cache was built for.
type cacheDecodeContext struct {
	gtfsSum          [32]byte
	location         *time.Location
	focusStopNumbers []StopNumber
}

func decodeCacheBytes(
	data []byte,
	params cacheDecodeContext,
) (*Timetable, error) {
	cursor := &bytesCursor{data: data}

	return decodeCache(cursor, params,
		func(rows int) ([]stopDeparture, error) {
			if rows == 0 {
				return nil, nil
			}

			base := cursor.pos()

			b := data[base : base+int64(rows)*8]
			cursor.off += rows * 8

			// #nosec G103 -- deliberate zero-copy view over the
			// checksum-validated cache bytes.
			return unsafe.Slice(
				(*stopDeparture)(unsafe.Pointer(&b[0])), // #nosec G103 -- same zero-copy view.
				rows,
			), nil
		})
}

func decodeCache(
	cursor cacheCursor,
	params cacheDecodeContext,
	loadRows func(rows int) ([]stopDeparture, error),
) (*Timetable, error) {
	if err := readCacheHeader(cursor, params); err != nil {
		return nil, err
	}

	timetable, err := readStops(cursor, params.location)
	if err != nil {
		return nil, err
	}

	if err := readCacheSections(cursor, timetable, loadRows); err != nil {
		return nil, err
	}

	return timetable, nil
}

// readCacheHeader validates the cache's identity preamble: the magic
// bytes, format version, GTFS fingerprint, and focus stop list. Any
// mismatch means the cache was written for different inputs and must
// be rejected. The checks run in encode order because each one
// consumes its bytes from the cursor.
func readCacheHeader(cursor cacheCursor, params cacheDecodeContext) error {
	for _, check := range cacheHeaderChecks {
		if err := check(cursor, params); err != nil {
			return err
		}
	}

	return nil
}

var cacheHeaderChecks = []func(cacheCursor, cacheDecodeContext) error{
	checkCacheMagic,
	checkCacheVersion,
	checkCacheFingerprint,
	checkCacheFocus,
}

func checkCacheMagic(cursor cacheCursor, _ cacheDecodeContext) error {
	magic, err := cursor.next(len(cacheMagic))
	if err != nil || string(magic) != cacheMagic {
		return ErrCacheInvalid
	}

	return nil
}

func checkCacheVersion(cursor cacheCursor, _ cacheDecodeContext) error {
	version, err := cursorUint16(cursor)
	if err != nil || version != cacheVersion {
		return ErrCacheInvalid
	}

	return nil
}

func checkCacheFingerprint(cursor cacheCursor, params cacheDecodeContext) error {
	sum, err := cursor.next(32)
	if err != nil || string(sum) != string(params.gtfsSum[:]) {
		return ErrCacheInvalid
	}

	return nil
}

func checkCacheFocus(cursor cacheCursor, params cacheDecodeContext) error {
	focus, err := readStringSlice(cursor)
	if err != nil {
		return err
	}

	if !stringSlicesEqual(focus, params.focusStopNumbers) {
		return ErrCacheInvalid
	}

	return nil
}

// readCacheSections decodes the timetable sections that follow the
// header, in the order the encoder wrote them.
func readCacheSections(
	cursor cacheCursor,
	timetable *Timetable,
	loadRows func(rows int) ([]stopDeparture, error),
) error {
	if err := readTrips(cursor, timetable); err != nil {
		return err
	}

	if err := readDepartures(cursor, timetable, loadRows); err != nil {
		return err
	}

	if err := readCalendars(cursor, timetable); err != nil {
		return err
	}

	return readFocusTrips(cursor, timetable)
}
