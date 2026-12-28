package bus

import (
	"fmt"
	"math"
	"sort"
	"time"
)

const (
	mapTripWindowMinutes = 25
)

func (t *Timetable) MapTrips(
	stopNumber StopNumber,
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
	stopID  StopID
	now     time.Time
	today   time.Time
	window  time.Duration
	updates map[string]map[string]time.Time
}

// newMapTripQuery resolves and validates the MapTrips inputs.
func (t *Timetable) newMapTripQuery(
	stopNumber StopNumber,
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
		TripID:      string(trip.TripID),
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

func (t *Timetable) StopPosition(stopNumber StopNumber) (MapCoordinate, error) {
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
