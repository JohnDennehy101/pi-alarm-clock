package bus

import (
	"archive/zip"
	"sort"
	"strconv"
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
