package bus

import (
	"archive/zip"
	"log"
	"sort"
	"strconv"
)

func (t *Timetable) loadFocusTrips(
	reader *zip.Reader,
	stopNumbers []StopNumber,
) error {
	focusStopIDs := t.focusStopIDSet(stopNumbers)
	tripIndexes := t.focusTripIndexes(focusStopIDs)

	// Zero trip indexes means nothing to load: an empty stop list,
	// an empty departures table, unknown stop numbers, or no
	// departures serving the focus stops all resolve to no indexes.
	if len(tripIndexes) == 0 {
		return nil
	}

	stopsByTrip, err := t.loadFocusStopTimes(reader, tripIndexes)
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
func (t *Timetable) focusStopIDSet(stopNumbers []StopNumber) map[StopID]bool {
	focusStopIDs := make(map[StopID]bool, len(stopNumbers))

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
	stopsByTrip map[TripID][]focusTripStop,
	shapes map[string][]shapePoint,
	focusStopIDs map[StopID]bool,
) map[TripID]*focusTrip {
	trips := make(map[TripID]*focusTrip, len(stopsByTrip))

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
	tripID TripID,
	stops []focusTripStop,
	shapes map[string][]shapePoint,
	focusStopIDs map[StopID]bool,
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
func focusStopIndex(stops []focusTripStop, focusStopIDs map[StopID]bool) int {
	for i, stop := range stops {
		if focusStopIDs[stop.StopID] {
			return i
		}
	}

	return -1
}

func (t *Timetable) focusTripIndexes(
	focusStopIDs map[StopID]bool,
) map[TripID]int {
	tripIndexes := make(map[TripID]int)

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
	tripIndexes map[TripID]int,
) (map[TripID][]focusTripStop, error) {
	stopsByTrip := make(map[TripID][]focusTripStop, len(tripIndexes))

	err := t.streamCSV(reader, "stop_times.txt", func(record []string, headers map[string]int) error {
		tripID := TripID(field(record, headers, "trip_id"))
		if _, wanted := tripIndexes[tripID]; !wanted {
			return nil
		}

		stopID := StopID(field(record, headers, "stop_id"))

		timeValue := field(record, headers, "departure_time")
		if timeValue == "" {
			timeValue = field(record, headers, "arrival_time")
		}

		offset, err := parseGTFSTime(timeValue)
		if err != nil {
			// GTFS feeds carry occasional malformed rows; skip the
			// record rather than aborting the whole load.
			log.Printf("bus: skipping stop_times row with unparseable time %q: %v", timeValue, err)

			return nil
		}

		sequence, err := strconv.Atoi(field(record, headers, "stop_sequence"))
		if err != nil {
			log.Printf("bus: skipping stop_times row with unparseable stop_sequence: %v", err)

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
	tripIndexes map[TripID]int,
) (map[string][]shapePoint, error) {
	wanted := t.wantedShapeIDs(tripIndexes)
	if len(wanted) == 0 {
		return map[string][]shapePoint{}, nil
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
func (t *Timetable) wantedShapeIDs(tripIndexes map[TripID]int) map[string]bool {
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
