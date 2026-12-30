package bus

import (
	"math"
	"sort"
	"time"
)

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
