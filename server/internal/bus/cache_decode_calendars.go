package bus

import "time"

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

		timetable.calendars[ServiceID(serviceID)] = calendar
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

	key := ServiceID(serviceID)

	if timetable.exceptions[key] == nil {
		timetable.exceptions[key] = make(map[string]int)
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

		timetable.exceptions[key][dateKey] = int(exceptionType)
	}

	return nil
}
