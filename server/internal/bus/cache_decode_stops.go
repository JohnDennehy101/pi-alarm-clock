package bus

import "time"

func readStops(cursor cacheCursor, location *time.Location) (*Timetable, error) {
	timetable := &Timetable{
		location:   location,
		stopIDs:    make(map[StopNumber]StopID),
		stopPlaces: make(map[StopID]stopPosition),
		departures: make(map[StopID][]stopDeparture),
		calendars:  make(map[ServiceID]serviceCalendar),
		exceptions: make(map[ServiceID]map[string]int),
		tripIndex:  make(map[TripID]int),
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

		timetable.stopIDs[StopNumber(stopNumber)] = StopID(stopID)
		timetable.stopPlaces[StopID(stopID)] = stopPosition{Lat: lat, Lon: lon}
	}

	return timetable, nil
}

func readTrips(cursor cacheCursor, timetable *Timetable) error {
	infos, err := readCounted(cursor, readTripInfo)
	if err != nil {
		return err
	}

	timetable.tripInfos = infos

	for i, info := range infos {
		timetable.tripIndex[info.TripID] = i
	}

	return nil
}

// readTripInfo decodes one trip's five string fields in encode order:
// trip ID, service ID, route, destination, shape ID.
func readTripInfo(cursor cacheCursor) (tripInfo, error) {
	var values [5]string

	for i := range values {
		value, err := readString(cursor)
		if err != nil {
			return tripInfo{}, err
		}

		values[i] = value
	}

	return tripInfo{
		TripID:      TripID(values[0]),
		ServiceID:   ServiceID(values[1]),
		Route:       values[2],
		Destination: values[3],
		ShapeID:     values[4],
	}, nil
}
