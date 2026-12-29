package bus

import (
	"encoding/binary"
	"io"
	"math"
	"sort"
	"time"
)

// cacheEncodeContext carries the identity parameters the encoder
// writes into the cache header: the GTFS fingerprint and the focus
// stops the cache is built for — the fields readCacheHeader
// validates on decode.
type cacheEncodeContext struct {
	gtfsSum          [32]byte
	focusStopNumbers []StopNumber
}

func (t *Timetable) encode(
	w *writeCounter,
	params cacheEncodeContext,
) error {
	if err := writeCacheHeader(w, params); err != nil {
		return err
	}

	if err := t.encodeStops(w); err != nil {
		return err
	}

	return t.encodeSections(w)
}

// writeCacheHeader writes the cache's identity preamble — the exact
// fields readCacheHeader validates on decode: magic bytes, format
// version, GTFS fingerprint, and focus stop list.
func writeCacheHeader(
	w *writeCounter,
	params cacheEncodeContext,
) error {
	if _, err := w.Write([]byte(cacheMagic)); err != nil {
		return err
	}

	if err := w.uint16(cacheVersion); err != nil {
		return err
	}

	if _, err := w.Write(params.gtfsSum[:]); err != nil {
		return err
	}

	return w.stringSlice(stringsOf(params.focusStopNumbers))
}

// encodeSections writes the timetable sections that follow the
// header, in the order the decoder reads them.
func (t *Timetable) encodeSections(w *writeCounter) error {
	if err := t.encodeTrips(w); err != nil {
		return err
	}

	if err := t.encodeDepartures(w); err != nil {
		return err
	}

	if err := t.encodeCalendars(w); err != nil {
		return err
	}

	return t.encodeFocusTrips(w)
}

// sortedKeys returns a map's keys in sorted order, giving every
// cache section a deterministic encode order.
func sortedKeys[K ~string, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))

	for key := range m {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	return keys
}

// writeCounted writes a uint32 entry count followed by the map's
// entries in sorted key order, each written by writeOne — the mirror
// of readCounted on the decode side.
func writeCounted[K ~string, V any](w *writeCounter, m map[K]V, writeOne func(*writeCounter, K, V) error) error {
	keys := sortedKeys(m)

	if err := w.uint32(uint32(len(keys))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	for _, key := range keys {
		if err := writeOne(w, key, m[key]); err != nil {
			return err
		}
	}

	return nil
}

func (t *Timetable) encodeStops(w *writeCounter) error {
	return writeCounted(w, t.stopIDs, t.encodeStop)
}

// encodeStop writes one stop: number, ID, and position.
func (t *Timetable) encodeStop(w *writeCounter, stopNumber StopNumber, stopID StopID) error {
	place := t.stopPlaces[stopID]

	if err := w.string(string(stopNumber)); err != nil {
		return err
	}

	if err := w.string(string(stopID)); err != nil {
		return err
	}

	if err := w.float64(place.Lat); err != nil {
		return err
	}

	return w.float64(place.Lon)
}

func (t *Timetable) encodeTrips(w *writeCounter) error {
	if err := w.uint32(uint32(len(t.tripInfos))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	for _, info := range t.tripInfos {
		for _, value := range []string{
			string(info.TripID),
			string(info.ServiceID),
			info.Route,
			info.Destination,
			info.ShapeID,
		} {
			if err := w.string(value); err != nil {
				return err
			}
		}
	}

	return nil
}

func (t *Timetable) encodeDepartures(w *writeCounter) error {
	stopIDs := sortedKeys(t.departures)

	if err := t.encodeDepartureSpanTable(w, stopIDs); err != nil {
		return err
	}

	if err := writeAlignmentPadding(w); err != nil {
		return err
	}

	return t.encodeDepartureRows(w, stopIDs)
}

// encodeDepartureSpanTable writes the span count and, per stop, the
// stop ID, entry count, and byte offset into the rows array.
func (t *Timetable) encodeDepartureSpanTable(w *writeCounter, stopIDs []StopID) error {
	if err := w.uint32(uint32(len(stopIDs))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	offset := 0

	for _, stopID := range stopIDs {
		entries := len(t.departures[stopID])

		if err := w.string(string(stopID)); err != nil {
			return err
		}

		if err := w.uint32(uint32(entries)); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
			return err
		}

		// Byte offset into the rows array, matching the decoder.
		if err := w.uint64(uint64(offset) * 8); err != nil {
			return err
		}

		offset += entries
	}

	return nil
}

// writeAlignmentPadding pads the stream to a cacheAlignment boundary
// so a mapped rows array is naturally aligned on every platform.
func writeAlignmentPadding(w *writeCounter) error {
	pad := (cacheAlignment - int(w.n%cacheAlignment)) % cacheAlignment

	return w.zeros(pad)
}

// encodeDepartureRows writes the total row count followed by the
// shared rows array: every stop's departures in stop ID order.
func (t *Timetable) encodeDepartureRows(w *writeCounter, stopIDs []StopID) error {
	if err := w.uint64(uint64(t.departureRowCount(stopIDs))); err != nil { // #nosec G115 -- row count prefix; bounded by memory, far below the uint64 max
		return err
	}

	for _, stopID := range stopIDs {
		if err := t.encodeStopDepartures(w, stopID); err != nil {
			return err
		}
	}

	return nil
}

// departureRowCount totals the departure rows across the given stops.
func (t *Timetable) departureRowCount(stopIDs []StopID) int {
	total := 0

	for _, stopID := range stopIDs {
		total += len(t.departures[stopID])
	}

	return total
}

func (t *Timetable) encodeStopDepartures(w *writeCounter, stopID StopID) error {
	for _, departure := range t.departures[stopID] {
		if err := w.int32(departure.TripIndex); err != nil {
			return err
		}

		if err := w.int32(departure.Seconds); err != nil {
			return err
		}
	}

	return nil
}

func (t *Timetable) encodeCalendars(w *writeCounter) error {
	if err := t.encodeServiceCalendars(w); err != nil {
		return err
	}

	return t.encodeCalendarExceptions(w)
}

// encodeServiceCalendars writes the service calendar table: count,
// then per service the ID, start and end dates, and weekday flags.
func (t *Timetable) encodeServiceCalendars(w *writeCounter) error {
	return writeCounted(w, t.calendars, encodeServiceCalendar)
}

// encodeServiceCalendar writes one calendar: service ID, start and
// end dates, and the weekday flags.
func encodeServiceCalendar(w *writeCounter, serviceID ServiceID, calendar serviceCalendar) error {
	if err := w.string(string(serviceID)); err != nil {
		return err
	}

	if err := w.int64(calendar.StartDate.Unix()); err != nil {
		return err
	}

	if err := w.int64(calendar.EndDate.Unix()); err != nil {
		return err
	}

	return encodeWeekdays(w, calendar.Weekdays)
}

// encodeWeekdays writes the seven weekday flags as bytes, 1 for a
// service day and 0 otherwise — the mirror of readWeekdays.
func encodeWeekdays(w *writeCounter, weekdays [7]bool) error {
	var encoded [7]byte

	for i, day := range weekdays {
		if day {
			encoded[i] = 1
		}
	}

	_, err := w.Write(encoded[:])

	return err
}

// encodeCalendarExceptions writes the per-service exception dates.
func (t *Timetable) encodeCalendarExceptions(w *writeCounter) error {
	return writeCounted(w, t.exceptions, encodeServiceExceptions)
}

// encodeServiceExceptions writes one service's exceptions: the
// service ID, the date count, and each date key with its type.
func encodeServiceExceptions(w *writeCounter, serviceID ServiceID, exceptions map[string]int) error {
	if err := w.string(string(serviceID)); err != nil {
		return err
	}

	dateKeys := sortedKeys(exceptions)

	if err := w.uint32(uint32(len(dateKeys))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	for _, dateKey := range dateKeys {
		if err := w.string(dateKey); err != nil {
			return err
		}

		if err := w.uint8(byte(exceptions[dateKey])); err != nil { // #nosec G115 -- GTFS exception_type enum values (1 or 2)
			return err
		}
	}

	return nil
}

func (t *Timetable) encodeFocusTrips(w *writeCounter) error {
	return writeCounted(w, t.focusTrips, func(w *writeCounter, _ TripID, trip *focusTrip) error {
		return encodeFocusTrip(w, trip)
	})
}

// encodeFocusTrip writes one focus trip by running each step in the
// order the decoder reads them: identity fields, focus index, stops,
// shape points, per-stop shape distances.
func encodeFocusTrip(w *writeCounter, trip *focusTrip) error {
	for _, step := range focusTripWriteSteps {
		if err := step(w, trip); err != nil {
			return err
		}
	}

	return nil
}

var focusTripWriteSteps = []func(*writeCounter, *focusTrip) error{
	encodeFocusTripFields,
	encodeFocusTripIndex,
	encodeFocusTripStops,
	encodeFocusTripShape,
	encodeFocusTripDistances,
}

// encodeFocusTripFields writes the five identity strings in decode
// order: trip ID, route, destination, service ID, shape ID.
func encodeFocusTripFields(w *writeCounter, trip *focusTrip) error {
	for _, value := range []string{
		string(trip.TripID),
		trip.Route,
		trip.Destination,
		string(trip.ServiceID),
		trip.ShapeID,
	} {
		if err := w.string(value); err != nil {
			return err
		}
	}

	return nil
}

func encodeFocusTripIndex(w *writeCounter, trip *focusTrip) error {
	return w.int32(int32(trip.focusIndex)) // #nosec G115 -- focus index bounded by the trip count
}

func encodeFocusTripStops(w *writeCounter, trip *focusTrip) error {
	if err := w.uint32(uint32(len(trip.Stops))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	for _, stop := range trip.Stops {
		if err := encodeFocusTripStop(w, stop); err != nil {
			return err
		}
	}

	return nil
}

func encodeFocusTripStop(w *writeCounter, stop focusTripStop) error {
	if err := w.string(string(stop.StopID)); err != nil {
		return err
	}

	if err := writeLatLon(w, stop.Lat, stop.Lon); err != nil {
		return err
	}

	if err := w.int32(int32(stop.Sequence)); err != nil { // #nosec G115 -- GTFS stop_sequence, a small positive integer
		return err
	}

	return w.int64(int64(stop.Duration / time.Second))
}

func encodeFocusTripShape(w *writeCounter, trip *focusTrip) error {
	if err := w.uint32(uint32(len(trip.Shape))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	for _, point := range trip.Shape {
		if err := encodeShapePoint(w, point); err != nil {
			return err
		}
	}

	return nil
}

func encodeShapePoint(w *writeCounter, point shapePoint) error {
	if err := writeLatLon(w, point.Lat, point.Lon); err != nil {
		return err
	}

	return w.float64(point.Dist)
}

func encodeFocusTripDistances(w *writeCounter, trip *focusTrip) error {
	if err := w.uint32(uint32(len(trip.shapeAtStop))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	for _, distance := range trip.shapeAtStop {
		if err := w.float64(distance); err != nil {
			return err
		}
	}

	return nil
}

// writeLatLon writes a latitude/longitude pair — the mirror of
// readLatLon.
func writeLatLon(w *writeCounter, lat, lon float64) error {
	if err := w.float64(lat); err != nil {
		return err
	}

	return w.float64(lon)
}

type writeCounter struct {
	w io.Writer
	n int64
}

func (c *writeCounter) Write(p []byte) (int, error) {
	written, err := c.w.Write(p)
	c.n += int64(written)

	return written, err
}

func (c *writeCounter) uint8(value uint8) error {
	_, err := c.Write([]byte{value})

	return err
}

func (c *writeCounter) uint16(value uint16) error {
	var buf [2]byte
	binary.LittleEndian.PutUint16(buf[:], value)

	_, err := c.Write(buf[:])

	return err
}

func (c *writeCounter) uint32(value uint32) error {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], value)

	_, err := c.Write(buf[:])

	return err
}

func (c *writeCounter) uint64(value uint64) error {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], value)

	_, err := c.Write(buf[:])

	return err
}

func (c *writeCounter) int32(value int32) error {
	return c.uint32(uint32(value)) // #nosec G115 -- deliberate bit-pattern reinterpretation in the cache codec
}

func (c *writeCounter) int64(value int64) error {
	return c.uint64(uint64(value)) // #nosec G115 -- deliberate bit-pattern reinterpretation in the cache codec
}

func (c *writeCounter) float64(value float64) error {
	return c.uint64(math.Float64bits(value))
}

func (c *writeCounter) string(value string) error {
	if len(value) > cacheStringMax {
		return ErrCacheInvalid
	}

	if err := c.uint32(uint32(len(value))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	_, err := c.Write([]byte(value))

	return err
}

func (c *writeCounter) stringSlice(values []string) error {
	if err := c.uint32(uint32(len(values))); err != nil { // #nosec G115 -- collection size prefix; sizes are bounded by memory, far below the uint32 max
		return err
	}

	for _, value := range values {
		if err := c.string(value); err != nil {
			return err
		}
	}

	return nil
}

func (c *writeCounter) zeros(n int) error {
	if n <= 0 {
		return nil
	}

	buf := make([]byte, 4096)
	for n > 0 {
		chunk := n
		if chunk > len(buf) {
			chunk = len(buf)
		}

		if _, err := c.Write(buf[:chunk]); err != nil {
			return err
		}

		n -= chunk
	}

	return nil
}
