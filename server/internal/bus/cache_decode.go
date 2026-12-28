package bus

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"syscall"
	"time"
	"unsafe"
)

// cacheDecodeContext carries the parameters every cache decode shares:
// the GTFS fingerprint the cache must match, the timezone stop times
// resolve in, and the focus stops the cache was built for.
type cacheDecodeContext struct {
	gtfsSum          [32]byte
	location         *time.Location
	focusStopNumbers []string
}

func loadTimetableCache(
	path string,
	params cacheDecodeContext,
) (*Timetable, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	timetable, err := loadTimetableCacheMmap(file, info.Size(), params)
	if err != nil {
		return nil, err
	}

	if timetable != nil {
		return timetable, nil
	}

	return loadTimetableCacheStream(file, params)
}

// loadTimetableCacheMmap attempts the mmap fast path. It returns a nil
// timetable with a nil error when mapping is unavailable — an empty
// file or a failed mmap — signalling the caller to fall back to the
// streaming decode.
func loadTimetableCacheMmap(
	file *os.File,
	size int64,
	params cacheDecodeContext,
) (*Timetable, error) {
	if size == 0 {
		return nil, nil
	}

	data, err := syscall.Mmap(
		int(file.Fd()),
		0,
		int(size),
		syscall.PROT_READ,
		syscall.MAP_PRIVATE,
	)
	if err != nil {
		return nil, nil
	}

	timetable, decodeErr := decodeCacheBytes(data, params)
	if decodeErr != nil {
		_ = syscall.Munmap(data)

		return nil, decodeErr
	}

	timetable.cacheMmap = data

	return timetable, nil
}

// loadTimetableCacheStream decodes the cache through a buffered reader,
// the fallback when the file cannot be memory-mapped.
func loadTimetableCacheStream(
	file *os.File,
	params cacheDecodeContext,
) (*Timetable, error) {
	counter := &readCounter{r: bufio.NewReaderSize(file, 1<<20)}

	timetable, err := decodeCache(counter, params, func(rows int) ([]stopDeparture, error) {
		entries := make([]stopDeparture, rows)

		if err := binary.Read(counter.r, binary.LittleEndian, &entries); err != nil {
			return nil, err
		}

		counter.n += int64(rows) * 8

		return entries, nil
	})
	if err != nil {
		return nil, err
	}

	if err := counter.ensureDrained(); err != nil {
		return nil, err
	}

	return timetable, nil
}

type cacheCursor interface {
	next(n int) ([]byte, error)
	pos() int64
}

type bytesCursor struct {
	data []byte
	off  int
}

func (c *bytesCursor) next(n int) ([]byte, error) {
	if n < 0 || c.off+n > len(c.data) {
		return nil, ErrCacheInvalid
	}

	b := c.data[c.off : c.off+n]
	c.off += n

	return b, nil
}

func (c *bytesCursor) pos() int64 {
	return int64(c.off)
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

			return unsafe.Slice(
				(*stopDeparture)(unsafe.Pointer(&b[0])),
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

func readStops(cursor cacheCursor, location *time.Location) (*Timetable, error) {
	timetable := &Timetable{
		location:   location,
		stopIDs:    make(map[string]string),
		stopPlaces: make(map[string]stopPosition),
		departures: make(map[string][]stopDeparture),
		calendars:  make(map[string]serviceCalendar),
		exceptions: make(map[string]map[string]int),
		tripIndex:  make(map[string]int),
	}

	count, err := cursorUint32(cursor)
	if err != nil {
		return nil, err
	}

	for i := uint32(0); i < count; i++ {
		stopNumber, err := readString(cursor)
		if err != nil {
			return nil, err
		}

		stopID, err := readString(cursor)
		if err != nil {
			return nil, err
		}

		lat, err := cursorFloat64(cursor)
		if err != nil {
			return nil, err
		}

		lon, err := cursorFloat64(cursor)
		if err != nil {
			return nil, err
		}

		timetable.stopIDs[stopNumber] = stopID
		timetable.stopPlaces[stopID] = stopPosition{Lat: lat, Lon: lon}
	}

	return timetable, nil
}

func readTrips(cursor cacheCursor, timetable *Timetable) error {
	count, err := cursorUint32(cursor)
	if err != nil {
		return err
	}

	timetable.tripInfos = make([]tripInfo, 0, count)

	for i := uint32(0); i < count; i++ {
		info, err := readTripInfo(cursor)
		if err != nil {
			return err
		}

		timetable.tripIndex[info.TripID] = len(timetable.tripInfos)
		timetable.tripInfos = append(timetable.tripInfos, info)
	}

	return nil
}

// readTripInfo decodes one trip's five string fields in encode order:
// trip ID, service ID, route, destination, shape ID.
func readTripInfo(cursor cacheCursor) (tripInfo, error) {
	var info tripInfo

	fields := []*string{
		&info.TripID,
		&info.ServiceID,
		&info.Route,
		&info.Destination,
		&info.ShapeID,
	}

	for _, field := range fields {
		value, err := readString(cursor)
		if err != nil {
			return tripInfo{}, err
		}

		*field = value
	}

	return info, nil
}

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

		timetable.departures[stopID] = rows[start:end]
	}

	return nil
}

func readCalendars(cursor cacheCursor, timetable *Timetable) error {
	if err := readServiceCalendars(cursor, timetable); err != nil {
		return err
	}

	return readCalendarExceptions(cursor, timetable)
}

// readServiceCalendars decodes the service calendar table: service
// ID, start and end dates, and the weekday flags.
func readServiceCalendars(cursor cacheCursor, timetable *Timetable) error {
	count, err := cursorUint32(cursor)
	if err != nil {
		return err
	}

	for i := uint32(0); i < count; i++ {
		serviceID, calendar, err := readServiceCalendar(cursor)
		if err != nil {
			return err
		}

		timetable.calendars[serviceID] = calendar
	}

	return nil
}

func readServiceCalendar(cursor cacheCursor) (string, serviceCalendar, error) {
	serviceID, err := readString(cursor)
	if err != nil {
		return "", serviceCalendar{}, err
	}

	startUnix, err := cursorInt64(cursor)
	if err != nil {
		return "", serviceCalendar{}, err
	}

	endUnix, err := cursorInt64(cursor)
	if err != nil {
		return "", serviceCalendar{}, err
	}

	weekdays, err := readWeekdays(cursor)
	if err != nil {
		return "", serviceCalendar{}, err
	}

	return serviceID, serviceCalendar{
		StartDate: time.Unix(startUnix, 0),
		EndDate:   time.Unix(endUnix, 0),
		Weekdays:  weekdays,
	}, nil
}

func readWeekdays(cursor cacheCursor) ([7]bool, error) {
	weekdaysBytes, err := cursor.next(7)
	if err != nil {
		return [7]bool{}, err
	}

	var weekdays [7]bool
	for day, value := range weekdaysBytes {
		weekdays[day] = value == 1
	}

	return weekdays, nil
}

// readCalendarExceptions decodes the per-service exception dates.
func readCalendarExceptions(cursor cacheCursor, timetable *Timetable) error {
	count, err := cursorUint32(cursor)
	if err != nil {
		return err
	}

	for i := uint32(0); i < count; i++ {
		if err := readServiceExceptions(cursor, timetable); err != nil {
			return err
		}
	}

	return nil
}

func readServiceExceptions(cursor cacheCursor, timetable *Timetable) error {
	serviceID, err := readString(cursor)
	if err != nil {
		return err
	}

	entryCount, err := cursorUint32(cursor)
	if err != nil {
		return err
	}

	if timetable.exceptions[serviceID] == nil {
		timetable.exceptions[serviceID] = make(map[string]int)
	}

	for j := uint32(0); j < entryCount; j++ {
		dateKey, err := readString(cursor)
		if err != nil {
			return err
		}

		exceptionType, err := cursorUint8(cursor)
		if err != nil {
			return err
		}

		timetable.exceptions[serviceID][dateKey] = int(exceptionType)
	}

	return nil
}

func readFocusTrips(cursor cacheCursor, timetable *Timetable) error {
	count, err := cursorUint32(cursor)
	if err != nil {
		return err
	}

	timetable.focusTrips = make(map[string]*focusTrip, count)

	for i := uint32(0); i < count; i++ {
		trip, err := readFocusTrip(cursor)
		if err != nil {
			return err
		}

		timetable.focusTrips[trip.TripID] = trip
	}

	return nil
}

// readFocusTrip decodes one focus trip by running each step in encode
// order: identity fields, focus index, stops, shape points, per-stop
// shape distances, then the focus index bounds check.
func readFocusTrip(cursor cacheCursor) (*focusTrip, error) {
	trip := &focusTrip{}

	for _, step := range focusTripSteps {
		if err := step(cursor, trip); err != nil {
			return nil, err
		}
	}

	return trip, nil
}

var focusTripSteps = []func(cacheCursor, *focusTrip) error{
	readFocusTripFields,
	readFocusTripIndex,
	readFocusTripStops,
	readFocusTripShape,
	readFocusTripDistances,
	validateFocusTripIndex,
}

// readFocusTripFields decodes the five identity strings in encode
// order: trip ID, route, destination, service ID, shape ID.
func readFocusTripFields(cursor cacheCursor, trip *focusTrip) error {
	fields := []*string{
		&trip.TripID,
		&trip.Route,
		&trip.Destination,
		&trip.ServiceID,
		&trip.ShapeID,
	}

	for _, field := range fields {
		value, err := readString(cursor)
		if err != nil {
			return err
		}

		*field = value
	}

	return nil
}

func readFocusTripIndex(cursor cacheCursor, trip *focusTrip) error {
	focusIndex, err := cursorInt32(cursor)
	if err != nil {
		return err
	}

	trip.focusIndex = int(focusIndex)

	return nil
}

func readFocusTripStops(cursor cacheCursor, trip *focusTrip) error {
	count, err := cursorUint32(cursor)
	if err != nil {
		return err
	}

	trip.Stops = make([]focusTripStop, 0, count)

	for i := uint32(0); i < count; i++ {
		stop, err := readFocusTripStop(cursor)
		if err != nil {
			return err
		}

		trip.Stops = append(trip.Stops, stop)
	}

	return nil
}

func readFocusTripStop(cursor cacheCursor) (focusTripStop, error) {
	stopID, err := readString(cursor)
	if err != nil {
		return focusTripStop{}, err
	}

	lat, lon, err := readLatLon(cursor)
	if err != nil {
		return focusTripStop{}, err
	}

	sequence, err := cursorInt32(cursor)
	if err != nil {
		return focusTripStop{}, err
	}

	seconds, err := cursorInt64(cursor)
	if err != nil {
		return focusTripStop{}, err
	}

	return focusTripStop{
		StopID:   stopID,
		Lat:      lat,
		Lon:      lon,
		Sequence: int(sequence),
		Duration: time.Duration(seconds) * time.Second,
	}, nil
}

func readFocusTripShape(cursor cacheCursor, trip *focusTrip) error {
	count, err := cursorUint32(cursor)
	if err != nil {
		return err
	}

	trip.Shape = make([]shapePoint, 0, count)

	for i := uint32(0); i < count; i++ {
		point, err := readShapePoint(cursor)
		if err != nil {
			return err
		}

		trip.Shape = append(trip.Shape, point)
	}

	return nil
}

func readShapePoint(cursor cacheCursor) (shapePoint, error) {
	lat, lon, err := readLatLon(cursor)
	if err != nil {
		return shapePoint{}, err
	}

	dist, err := cursorFloat64(cursor)
	if err != nil {
		return shapePoint{}, err
	}

	return shapePoint{Lat: lat, Lon: lon, Dist: dist}, nil
}

func readFocusTripDistances(cursor cacheCursor, trip *focusTrip) error {
	count, err := cursorUint32(cursor)
	if err != nil {
		return err
	}

	trip.shapeAtStop = make([]float64, 0, count)

	for i := uint32(0); i < count; i++ {
		distance, err := cursorFloat64(cursor)
		if err != nil {
			return err
		}

		trip.shapeAtStop = append(trip.shapeAtStop, distance)
	}

	return nil
}

func validateFocusTripIndex(_ cacheCursor, trip *focusTrip) error {
	if trip.focusIndex < 0 || trip.focusIndex >= len(trip.Stops) {
		return ErrCacheInvalid
	}

	return nil
}

// readLatLon decodes a latitude/longitude pair.
func readLatLon(cursor cacheCursor) (float64, float64, error) {
	lat, err := cursorFloat64(cursor)
	if err != nil {
		return 0, 0, err
	}

	lon, err := cursorFloat64(cursor)
	if err != nil {
		return 0, 0, err
	}

	return lat, lon, nil
}

type readCounter struct {
	r *bufio.Reader
	n int64
}

func (c *readCounter) next(n int) ([]byte, error) {
	b := make([]byte, n)

	if _, err := io.ReadFull(c.r, b); err != nil {
		return nil, ErrCacheInvalid
	}

	c.n += int64(n)

	return b, nil
}

func (c *readCounter) pos() int64 {
	return c.n
}

func (c *readCounter) ensureDrained() error {
	if _, err := c.r.ReadByte(); err == nil {
		return ErrCacheInvalid
	}

	return nil
}
