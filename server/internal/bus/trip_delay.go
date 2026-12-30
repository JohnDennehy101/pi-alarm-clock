package bus

import "time"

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

	expected, ok := updates[string(focusStop.StopID)][string(trip.TripID)]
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
	stopDurations := make(map[StopID]time.Duration, len(trip.Stops))
	for _, stop := range trip.Stops {
		stopDurations[stop.StopID] = stop.Duration
	}

	for stopID, byTrip := range updates {
		expected, ok := byTrip[string(trip.TripID)]
		if !ok {
			continue
		}

		duration, ok := stopDurations[StopID(stopID)]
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
