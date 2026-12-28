package bus

// stopSpan locates one stop's departures inside the shared rows
// array: entries count and byte offset.
type stopSpan struct {
	entries uint32
	offset  uint64
}

func readDepartures(
	cursor cacheCursor,
	timetable *Timetable,
	loadRows func(rows int) ([]stopDeparture, error),
) error {
	spans, err := readDepartureSpans(cursor)
	if err != nil {
		return err
	}

	if err := alignCursor(cursor); err != nil {
		return err
	}

	rows, err := loadDepartureRows(cursor, loadRows)
	if err != nil {
		return err
	}

	return assignDepartureSpans(timetable, spans, rows)
}

// readDepartureSpans decodes the per-stop span table: stop ID, entry
// count, and row offset for each stop with departures.
func readDepartureSpans(cursor cacheCursor) (map[string]stopSpan, error) {
	count, err := cursorUint32(cursor)
	if err != nil {
		return nil, err
	}

	spans := make(map[string]stopSpan, count)

	for i := uint32(0); i < count; i++ {
		stopID, err := readString(cursor)
		if err != nil {
			return nil, err
		}

		entries, err := cursorUint32(cursor)
		if err != nil {
			return nil, err
		}

		offset, err := cursorUint64(cursor)
		if err != nil {
			return nil, err
		}

		spans[stopID] = stopSpan{entries: entries, offset: offset}
	}

	return spans, nil
}

// alignCursor skips the padding bytes that align the rows array to
// cacheAlignment.
func alignCursor(cursor cacheCursor) error {
	remainder := cursor.pos() % int64(cacheAlignment)
	if remainder == 0 {
		return nil
	}

	_, err := cursor.next(int(int64(cacheAlignment) - remainder))

	return err
}

// loadDepartureRows reads the shared rows array through loadRows,
// rejecting counts too large to address.
func loadDepartureRows(
	cursor cacheCursor,
	loadRows func(rows int) ([]stopDeparture, error),
) ([]stopDeparture, error) {
	rowsCount, err := cursorUint64(cursor)
	if err != nil {
		return nil, err
	}

	if rowsCount > 1<<32 {
		return nil, ErrCacheInvalid
	}

	return loadRows(int(rowsCount))
}

// assignDepartureSpans slices each stop's departures out of the
// shared rows array, validating every span against the array bounds.
func assignDepartureSpans(
	timetable *Timetable,
	spans map[string]stopSpan,
	rows []stopDeparture,
) error {
	for stopID, span := range spans {
		if span.offset%8 != 0 {
			return ErrCacheInvalid
		}

		start := span.offset / 8
		end := start + uint64(span.entries)

		if end > uint64(len(rows)) {
			return ErrCacheInvalid
		}

		timetable.departures[StopID(stopID)] = rows[start:end]
	}

	return nil
}
