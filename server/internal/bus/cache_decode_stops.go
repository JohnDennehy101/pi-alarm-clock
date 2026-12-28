package bus

import "time"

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
