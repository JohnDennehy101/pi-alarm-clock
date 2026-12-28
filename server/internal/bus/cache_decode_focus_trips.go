package bus

import "time"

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
