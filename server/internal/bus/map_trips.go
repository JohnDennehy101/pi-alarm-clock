package bus

import (
	"archive/zip"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"
)

const (
	mapTripWindowMinutes = 25
)

func (t *Timetable) loadFocusTrips(
	reader *zip.Reader,
	stopNumbers []string,
) error {
	focusStopIDs := t.focusStopIDSet(stopNumbers)
	tripIndexes := t.focusTripIndexes(focusStopIDs)

	// Zero trip indexes means nothing to load: an empty stop list,
	// an empty departures table, unknown stop numbers, or no
	// departures serving the focus stops all resolve to no indexes.
	if len(tripIndexes) == 0 {
		return nil
	}

	stopsByTrip, err := t.loadFocusStopTimes(reader, tripIndexes, focusStopIDs)
	if err != nil {
		return err
	}

	shapes, err := t.loadFocusShapes(reader, tripIndexes)
	if err != nil {
		return err
	}

	t.focusTrips = t.assembleFocusTrips(stopsByTrip, shapes, focusStopIDs)

	return nil
}

// focusStopIDSet resolves stop numbers to the stop IDs the timetable
// knows, dropping unknown numbers.
func (t *Timetable) focusStopIDSet(stopNumbers []string) map[string]bool {
	focusStopIDs := make(map[string]bool, len(stopNumbers))

	for _, stopNumber := range stopNumbers {
		if stopID, ok := t.stopIDs[stopNumber]; ok {
			focusStopIDs[stopID] = true
		}
	}

	return focusStopIDs
}

// assembleFocusTrips builds the focus trip for each stop-time entry,
// skipping trips that do not serve a focus stop.
func (t *Timetable) assembleFocusTrips(
	stopsByTrip map[string][]focusTripStop,
	shapes map[string][]shapePoint,
	focusStopIDs map[string]bool,
) map[string]*focusTrip {
	trips := make(map[string]*focusTrip, len(stopsByTrip))

	for tripID, stops := range stopsByTrip {
		if trip := t.buildFocusTrip(tripID, stops, shapes, focusStopIDs); trip != nil {
			trips[tripID] = trip
		}
	}

	return trips
}

// buildFocusTrip constructs one focus trip from its stop times,
// resolving the focus stop index, the shape (falling back to the
// stops themselves when the trip has no shape), and the per-stop
// shape distances. It returns nil when the trip serves no focus stop.
func (t *Timetable) buildFocusTrip(
	tripID string,
	stops []focusTripStop,
	shapes map[string][]shapePoint,
	focusStopIDs map[string]bool,
) *focusTrip {
	info := t.tripInfos[t.tripIndex[tripID]]

	trip := &focusTrip{
		TripID:      tripID,
		Route:       info.Route,
		Destination: info.Destination,
		ServiceID:   info.ServiceID,
		ShapeID:     info.ShapeID,
		Stops:       stops,
		focusIndex:  focusStopIndex(stops, focusStopIDs),
	}

	if trip.focusIndex < 0 {
		return nil
	}

	trip.Shape = shapes[trip.ShapeID]
	if len(trip.Shape) == 0 {
		trip.Shape = shapeFromStops(stops)
	}

	trip.shapeAtStop = projectStopsOnShape(stops, trip.Shape)

	return trip
}

// focusStopIndex returns the index of the trip's first stop serving
// a focus stop, or -1 when it serves none.
func focusStopIndex(stops []focusTripStop, focusStopIDs map[string]bool) int {
	for i, stop := range stops {
		if focusStopIDs[stop.StopID] {
			return i
		}
	}

	return -1
}

func (t *Timetable) focusTripIndexes(
	focusStopIDs map[string]bool,
) map[string]int {
	tripIndexes := make(map[string]int)

	for stopID := range focusStopIDs {
		for _, scheduled := range t.departures[stopID] {
			index := int(scheduled.TripIndex)
			tripIndexes[t.tripInfos[index].TripID] = index
		}
	}

	return tripIndexes
}

func (t *Timetable) loadFocusStopTimes(
	reader *zip.Reader,
	tripIndexes map[string]int,
	focusStopIDs map[string]bool,
) (map[string][]focusTripStop, error) {
	stopsByTrip := make(map[string][]focusTripStop, len(tripIndexes))

	err := t.streamCSV(reader, "stop_times.txt", func(record []string, headers map[string]int) error {
		tripID := field(record, headers, "trip_id")
		if _, wanted := tripIndexes[tripID]; !wanted {
			return nil
		}

		stopID := field(record, headers, "stop_id")

		timeValue := field(record, headers, "departure_time")
		if timeValue == "" {
			timeValue = field(record, headers, "arrival_time")
		}

		offset, err := parseGTFSTime(timeValue)
		if err != nil {
			return nil
		}

		sequence, err := strconv.Atoi(field(record, headers, "stop_sequence"))
		if err != nil {
			return nil
		}

		place, ok := t.stopPlaces[stopID]
		if !ok {
			return nil
		}

		stopsByTrip[tripID] = append(stopsByTrip[tripID], focusTripStop{
			StopID:   stopID,
			Lat:      place.Lat,
			Lon:      place.Lon,
			Sequence: sequence,
			Duration: offset,
		})

		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, stops := range stopsByTrip {
		sort.SliceStable(stops, func(i, j int) bool {
			return stops[i].Sequence < stops[j].Sequence
		})
	}

	return stopsByTrip, nil
}

func (t *Timetable) loadFocusShapes(
	reader *zip.Reader,
	tripIndexes map[string]int,
) (map[string][]shapePoint, error) {
	wanted := t.wantedShapeIDs(tripIndexes)
	if len(wanted) == 0 {
		return nil, nil
	}

	rawByShape, err := t.loadRawShapes(reader, wanted)
	if err != nil {
		return nil, err
	}

	shapes := make(map[string][]shapePoint, len(rawByShape))
	for shapeID, points := range rawByShape {
		cumulateDistances(points)
		shapes[shapeID] = points
	}

	return shapes, nil
}

// wantedShapeIDs collects the non-empty shape IDs of the given trips.
func (t *Timetable) wantedShapeIDs(tripIndexes map[string]int) map[string]bool {
	wanted := make(map[string]bool)

	for _, index := range tripIndexes {
		if shapeID := t.tripInfos[index].ShapeID; shapeID != "" {
			wanted[shapeID] = true
		}
	}

	return wanted
}

// loadRawShapes streams shapes.txt, keeping the points of the wanted
// shapes with their sequence number in Dist.
func (t *Timetable) loadRawShapes(
	reader *zip.Reader,
	wanted map[string]bool,
) (map[string][]shapePoint, error) {
	rawByShape := make(map[string][]shapePoint, len(wanted))

	err := t.streamCSV(reader, "shapes.txt", func(record []string, headers map[string]int) error {
		shapeID := field(record, headers, "shape_id")
		if !wanted[shapeID] {
			return nil
		}

		point, ok := parseShapePoint(record, headers)
		if !ok {
			return nil
		}

		rawByShape[shapeID] = append(rawByShape[shapeID], point)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return rawByShape, nil
}

// parseShapePoint parses one shapes.txt record, reporting false when
// any field is malformed.
func parseShapePoint(record []string, headers map[string]int) (shapePoint, bool) {
	lat, latErr := strconv.ParseFloat(field(record, headers, "shape_pt_lat"), 64)
	lon, lonErr := strconv.ParseFloat(field(record, headers, "shape_pt_lon"), 64)
	if latErr != nil || lonErr != nil {
		return shapePoint{}, false
	}

	sequence, err := strconv.Atoi(field(record, headers, "shape_pt_sequence"))
	if err != nil {
		return shapePoint{}, false
	}

	return shapePoint{
		Lat:  lat,
		Lon:  lon,
		Dist: float64(sequence),
	}, true
}

// cumulateDistances sorts a shape's points by sequence and rewrites
// each point's Dist as the running haversine distance along the
// shape, in place.
func cumulateDistances(points []shapePoint) {
	sort.Slice(points, func(i, j int) bool {
		return points[i].Dist < points[j].Dist
	})

	for i := range points {
		points[i].Dist = 0
		if i > 0 {
			points[i].Dist =
				points[i-1].Dist + haversineMeters(
					points[i-1].Lat,
					points[i-1].Lon,
					points[i].Lat,
					points[i].Lon,
				)
		}
	}
}

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180

	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	return 6371000 * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func shapeFromStops(stops []focusTripStop) []shapePoint {
	shape := make([]shapePoint, len(stops))

	for i, stop := range stops {
		point := shapePoint{Lat: stop.Lat, Lon: stop.Lon}
		if i > 0 {
			point.Dist =
				shape[i-1].Dist + haversineMeters(
					shape[i-1].Lat,
					shape[i-1].Lon,
					point.Lat,
					point.Lon,
				)
		}

		shape[i] = point
	}

	return shape
}

func projectStopsOnShape(
	stops []focusTripStop,
	shape []shapePoint,
) []float64 {
	distances := make([]float64, len(stops))

	for i, stop := range stops {
		bestIndex := 0
		bestDist := math.MaxFloat64

		for j, point := range shape {
			d := (point.Lat-stop.Lat)*(point.Lat-stop.Lat) +
				(point.Lon-stop.Lon)*(point.Lon-stop.Lon)

			if d < bestDist {
				bestDist = d
				bestIndex = j
			}
		}

		distances[i] = shape[bestIndex].Dist
	}

	return distances
}

func shapePointAtDist(
	shape []shapePoint,
	dist float64,
) (float64, float64) {
	if len(shape) == 0 {
		return 0, 0
	}

	if dist <= shape[0].Dist {
		return shape[0].Lat, shape[0].Lon
	}

	last := shape[len(shape)-1]
	if dist >= last.Dist {
		return last.Lat, last.Lon
	}

	for i := 1; i < len(shape); i++ {
		if shape[i].Dist >= dist {
			prev := shape[i-1]
			next := shape[i]

			span := next.Dist - prev.Dist
			if span <= 0 {
				return next.Lat, next.Lon
			}

			f := (dist - prev.Dist) / span

			return prev.Lat + (next.Lat-prev.Lat)*f,
				prev.Lon + (next.Lon-prev.Lon)*f
		}
	}

	return last.Lat, last.Lon
}

func positionOnShapeAt(
	trip *focusTrip,
	offset time.Duration,
) (float64, float64) {
	dist, _ := distanceOnShapeAt(trip, offset)

	return shapePointAtDist(trip.Shape, dist)
}

func distanceOnShapeAt(
	trip *focusTrip,
	offset time.Duration,
) (float64, int) {
	stops := trip.Stops

	if offset <= stops[0].Duration {
		return trip.shapeAtStop[0], 0
	}

	for i := 1; i < len(stops); i++ {
		if offset < stops[i].Duration {
			span := stops[i].Duration - stops[i-1].Duration
			if span <= 0 {
				return trip.shapeAtStop[i], i - 1
			}

			f := float64(offset-stops[i-1].Duration) / float64(span)

			front := trip.shapeAtStop[i-1]
			back := trip.shapeAtStop[i]

			return front + (back-front)*f, i - 1
		}
	}

	return trip.shapeAtStop[len(stops)-1], len(stops) - 1
}

func (t *Timetable) MapTrips(
	stopNumber string,
	now time.Time,
	windowMinutes int,
	updates map[string]map[string]time.Time,
) ([]MapTrip, error) {
	query, err := t.newMapTripQuery(stopNumber, now, windowMinutes, updates)
	if err != nil {
		return nil, err
	}

	var trips []MapTrip

	for offset := -1; offset <= 1; offset++ {
		serviceDate := query.today.AddDate(0, 0, offset)

		for _, trip := range t.focusTrips {
			if mapped, ok := t.mapTripAt(trip, serviceDate, query); ok {
				trips = append(trips, mapped)
			}
		}
	}

	sort.Slice(trips, func(i, j int) bool {
		return trips[i].Arrival.Before(trips[j].Arrival)
	})

	return trips, nil
}

// mapTripQuery is the resolved input for one MapTrips call: the focus
// stop, the current time in the timetable's location, the day to
// anchor the service-date scan on, the lookahead window, and the
// realtime updates.
type mapTripQuery struct {
	stopID  string
	now     time.Time
	today   time.Time
	window  time.Duration
	updates map[string]map[string]time.Time
}

// newMapTripQuery resolves and validates the MapTrips inputs.
func (t *Timetable) newMapTripQuery(
	stopNumber string,
	now time.Time,
	windowMinutes int,
	updates map[string]map[string]time.Time,
) (mapTripQuery, error) {
	stopID, err := t.stopID(stopNumber)
	if err != nil {
		return mapTripQuery{}, err
	}

	if t.focusTrips == nil {
		return mapTripQuery{}, fmt.Errorf(
			"map trips unavailable for stop %q",
			stopNumber,
		)
	}

	if windowMinutes <= 0 {
		windowMinutes = mapTripWindowMinutes
	}

	now = now.In(t.location)

	return mapTripQuery{
		stopID: stopID,
		now:    now,
		today: time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			0, 0, 0, 0,
			t.location,
		),
		window:  time.Duration(windowMinutes) * time.Minute,
		updates: updates,
	}, nil
}

// mapTripAt evaluates one focus trip against one service date,
// returning the mapped trip and whether it serves the focus stop
// inside the query window.
func (t *Timetable) mapTripAt(
	trip *focusTrip,
	serviceDate time.Time,
	query mapTripQuery,
) (MapTrip, bool) {
	focusStop := trip.Stops[trip.focusIndex]

	if focusStop.StopID != query.stopID {
		return MapTrip{}, false
	}

	if !t.isServiceActive(trip.ServiceID, serviceDate) {
		return MapTrip{}, false
	}

	arrival := serviceDate.Add(focusStop.Duration)

	delay, isRealtime := tripDelay(trip, serviceDate, query.updates)
	expected := arrival.Add(delay)

	if expected.Before(query.now) ||
		expected.After(query.now.Add(query.window)) {
		return MapTrip{}, false
	}

	snapshot := snapshotTripAt(trip, query.now.Sub(serviceDate)-delay)

	return MapTrip{
		TripID:      trip.TripID,
		Route:       trip.Route,
		Destination: trip.Destination,
		ShapeID:     trip.ShapeID,

		Lat:     snapshot.lat,
		Lon:     snapshot.lon,
		PrevLat: snapshot.prevLat,
		PrevLon: snapshot.prevLon,

		Arrival: expected,
		MinutesToStop: int(math.Ceil(
			expected.Sub(query.now).Minutes(),
		)),
		IsRealtime: isRealtime,

		ProgressFraction: snapshot.progress,
		PreviousFraction: snapshot.previous,
		StopFractions:    snapshot.stopFractions,
		StopsRemaining:   snapshot.stopsRemaining,
		ScheduledArrival: arrival,

		Polyline: shapeCoordinates(trip.Shape),
		Stops:    stopCoordinates(trip.Stops),
	}, true
}

// tripSnapshot captures a trip's position and progress at one moment.
type tripSnapshot struct {
	lat            float64
	lon            float64
	prevLat        float64
	prevLon        float64
	progress       float64
	previous       float64
	stopFractions  []float64
	stopsRemaining int
}

// snapshotTripAt computes the trip's position and progress at the
// given offset from the service date.
func snapshotTripAt(trip *focusTrip, offset time.Duration) tripSnapshot {
	lat, lon := positionOnShapeAt(trip, offset)
	prevLat, prevLon := positionOnShapeAt(trip, offset-time.Minute)

	distNow, segmentIndex := distanceOnShapeAt(trip, offset)
	distPrev, _ := distanceOnShapeAt(trip, offset-time.Minute)

	focusDist := trip.shapeAtStop[trip.focusIndex]
	if focusDist <= 0 {
		focusDist = 1
	}

	stopFractions := make([]float64, 0, trip.focusIndex+1)
	for i := 0; i <= trip.focusIndex; i++ {
		stopFractions = append(
			stopFractions,
			trip.shapeAtStop[i]/focusDist,
		)
	}

	stopsRemaining := trip.focusIndex - segmentIndex
	if stopsRemaining < 0 {
		stopsRemaining = 0
	}

	return tripSnapshot{
		lat:            lat,
		lon:            lon,
		prevLat:        prevLat,
		prevLon:        prevLon,
		progress:       distNow / focusDist,
		previous:       distPrev / focusDist,
		stopFractions:  stopFractions,
		stopsRemaining: stopsRemaining,
	}
}

func (t *Timetable) StopPosition(stopNumber string) (MapCoordinate, error) {
	stopID, err := t.stopID(stopNumber)
	if err != nil {
		return MapCoordinate{}, err
	}

	place, ok := t.stopPlaces[stopID]
	if !ok {
		return MapCoordinate{}, fmt.Errorf(
			"no coordinates for bus stop number %q",
			stopNumber,
		)
	}

	return MapCoordinate{Lat: place.Lat, Lon: place.Lon}, nil
}

func tripDelay(
	trip *focusTrip,
	serviceDate time.Time,
	updates map[string]map[string]time.Time,
) (time.Duration, bool) {
	if len(updates) == 0 {
		return 0, false
	}

	if delay, ok := focusStopDelay(trip, serviceDate, updates); ok {
		return delay, true
	}

	return anyStopDelay(trip, serviceDate, updates)
}

// focusStopDelay checks the realtime update for the trip's focus
// stop specifically, reporting false when that stop has no update
// for the trip.
func focusStopDelay(
	trip *focusTrip,
	serviceDate time.Time,
	updates map[string]map[string]time.Time,
) (time.Duration, bool) {
	focusStop := trip.Stops[trip.focusIndex]

	expected, ok := updates[focusStop.StopID][trip.TripID]
	if !ok {
		return 0, false
	}

	return realtimeDelay(expected, serviceDate.Add(focusStop.Duration)), true
}

// anyStopDelay checks the realtime updates for the trip at any of
// its stops, the fallback when the focus stop has no update.
func anyStopDelay(
	trip *focusTrip,
	serviceDate time.Time,
	updates map[string]map[string]time.Time,
) (time.Duration, bool) {
	stopDurations := make(map[string]time.Duration, len(trip.Stops))
	for _, stop := range trip.Stops {
		stopDurations[stop.StopID] = stop.Duration
	}

	for stopID, byTrip := range updates {
		expected, ok := byTrip[trip.TripID]
		if !ok {
			continue
		}

		duration, ok := stopDurations[stopID]
		if !ok {
			continue
		}

		return realtimeDelay(expected, serviceDate.Add(duration)), true
	}

	return 0, false
}

// realtimeDelay reports the delay of an expected time against its
// scheduled time: the delay when expected is later but less than two
// hours late, and zero when it is earlier or implausibly late.
func realtimeDelay(expected, scheduled time.Time) time.Duration {
	if expected.After(scheduled) &&
		expected.Sub(scheduled) < 2*time.Hour {
		return expected.Sub(scheduled)
	}

	return 0
}

func shapeCoordinates(shape []shapePoint) []MapCoordinate {
	coords := make([]MapCoordinate, len(shape))
	for i, point := range shape {
		coords[i] = MapCoordinate{Lat: point.Lat, Lon: point.Lon}
	}

	return coords
}

func stopCoordinates(stops []focusTripStop) []MapCoordinate {
	coords := make([]MapCoordinate, len(stops))
	for i, stop := range stops {
		coords[i] = MapCoordinate{Lat: stop.Lat, Lon: stop.Lon}
	}

	return coords
}
