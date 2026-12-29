package board

import (
	"context"
	"errors"
	"log"
	"math"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func (b *BoardService) approachingTrips(
	stopNumber string,
	renderTime time.Time,
	windowMinutes int,
) ([]bus.MapTrip, error) {
	if b.timetable == nil || stopNumber == "" {
		return nil, errors.New("bus timetable is not configured")
	}

	return b.timetable.MapTrips(
		bus.StopNumber(stopNumber),
		renderTime,
		windowMinutes,
		b.realtime.Updates(),
	)
}

func (b *BoardService) loadBusProgress(
	stopNumber string,
	renderTime time.Time,
	tick int,
) (*display.BusProgress, error) {
	trips, err := b.approachingTrips(
		stopNumber,
		renderTime,
		boardProgressWindowMinutes,
	)
	if err != nil {
		return nil, err
	}

	if len(trips) == 0 {
		return &display.BusProgress{StopNumber: stopNumber}, nil
	}

	trip := trips[tick%len(trips)]

	return &display.BusProgress{
		Route:            trip.Route,
		Destination:      trip.Destination,
		StopNumber:       stopNumber,
		ProgressFraction: trip.ProgressFraction,
		PreviousFraction: trip.PreviousFraction,
		StopFractions:    trip.StopFractions,
		StopsRemaining:   trip.StopsRemaining,
		ExpectedArrival:  trip.Arrival,
		ScheduledArrival: trip.ScheduledArrival,
		IsRealtime:       trip.IsRealtime,
	}, nil
}

func (b *BoardService) loadBusMap(
	stopNumber string,
	renderTime time.Time,
) (*display.MapBoard, error) {
	if b.timetable == nil || stopNumber == "" {
		return nil, errors.New("bus timetable is not configured")
	}

	position, err := b.timetable.StopPosition(bus.StopNumber(stopNumber))
	if err != nil {
		return nil, err
	}

	trips, err := b.approachingTrips(
		stopNumber,
		renderTime,
		boardMapWindowMinutes,
	)
	if err != nil {
		return nil, err
	}

	mapBoard := &display.MapBoard{
		StopNumber: stopNumber,
		StopPosition: display.MapPoint{
			Lat: position.Lat,
			Lon: position.Lon,
		},
		Trips: make([]display.MapTrip, 0, len(trips)),
	}

	for _, trip := range trips {
		mapBoard.Trips = append(mapBoard.Trips, display.MapTrip{
			Route:            trip.Route,
			Destination:      trip.Destination,
			ShapeID:          trip.ShapeID,
			Position:         display.MapPoint{Lat: trip.Lat, Lon: trip.Lon},
			Previous:         display.MapPoint{Lat: trip.PrevLat, Lon: trip.PrevLon},
			MinutesToStop:    trip.MinutesToStop,
			IsRealtime:       trip.IsRealtime,
			Arrival:          trip.Arrival,
			ScheduledArrival: trip.ScheduledArrival,
			Polyline:         mapCoordinates(trip.Polyline),
			Stops:            mapCoordinates(trip.Stops),
		})
	}

	return mapBoard, nil
}

func mapCoordinates(coords []bus.MapCoordinate) []display.MapPoint {
	points := make([]display.MapPoint, len(coords))
	for i, coord := range coords {
		points[i] = display.MapPoint{Lat: coord.Lat, Lon: coord.Lon}
	}

	return points
}

// SetBusStopNumber records the configured bus stop the live preview
// render loads its panels' data for.
func (b *BoardService) SetBusStopNumber(stopNumber string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.stopNumber = stopNumber
}

// LiveBusView loads one bus panel's payload for the media server's live
// board endpoint, through the same loaders the cast path uses, with the
// configured bus stop, so bus previews show what the board renders. With
// no stop configured — or a load failure — the panel's payload stays zero
// and it renders its no-data state instead of the request failing.
func (b *BoardService) LiveBusView(
	ctx context.Context,
	now time.Time,
	panel display.Panel,
) ([]display.BusDeparture, *display.MapBoard, *display.BusProgress) {
	b.mu.Lock()
	stopNumber := b.stopNumber
	b.mu.Unlock()

	switch panel {
	case display.PanelBus:
		departures, err := b.loadBusDepartures(ctx, stopNumber, now)
		if err != nil {
			log.Printf("Bus departures preview load failed: %v", err)
			return nil, nil, nil
		}

		return departures, nil, nil
	case display.PanelBusMap:
		mapBoard, err := b.loadBusMap(stopNumber, now)
		if err != nil {
			log.Printf("Bus map preview load failed: %v", err)
			return nil, nil, nil
		}

		return nil, mapBoard, nil
	case display.PanelBusProgress:
		progress, err := b.loadBusProgress(stopNumber, now, 0)
		if err != nil {
			log.Printf("Bus progress preview load failed: %v", err)
			return nil, nil, nil
		}

		return nil, nil, progress
	default:
		return nil, nil, nil
	}
}

func (b *BoardService) loadBusDepartures(
	ctx context.Context,
	stopNumber string,
	now time.Time,
) ([]display.BusDeparture, error) {
	if b.timetable == nil || stopNumber == "" {
		return nil, nil
	}

	if b.realtime != nil {
		if err := b.realtime.Refresh(ctx, bus.StopNumber(stopNumber)); err != nil {
			log.Printf("Bus realtime refresh for stop %s failed: %v", stopNumber, err)
		}
	}

	scheduled, err := b.timetable.GetDepartures(bus.StopNumber(stopNumber), now, boardDeparturesShown)
	if err != nil {
		return nil, err
	}

	enriched := b.realtime.Enrich(scheduled)

	departures := make([]display.BusDeparture, 0, len(enriched))
	for _, departure := range enriched {
		departures = append(departures, display.BusDeparture{
			Route:         departure.Route,
			Destination:   departure.Destination,
			ScheduledTime: departure.ScheduledTime,
			ExpectedTime:  departure.ExpectedTime,
			MinutesAway:   minutesAway(departure.ExpectedTime, now),
			IsRealtime:    departure.IsRealtime,
		})
	}

	return departures, nil
}

func minutesAway(at time.Time, now time.Time) int {
	remaining := at.Sub(now)
	if remaining <= 0 {
		return 0
	}

	return int(math.Ceil(remaining.Minutes()))
}
