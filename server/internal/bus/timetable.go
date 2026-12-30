package bus

import (
	"archive/zip"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Timetable struct {
	location   *time.Location
	stopIDs    map[StopNumber]StopID
	stopPlaces map[StopID]stopPosition
	departures map[StopID][]stopDeparture
	calendars  map[ServiceID]serviceCalendar
	exceptions map[ServiceID]map[string]int
	tripIndex  map[TripID]int
	tripInfos  []tripInfo
	focusTrips map[TripID]*focusTrip
	cacheMmap  []byte
}

func (t *Timetable) stopID(stopNumber StopNumber) (StopID, error) {
	stopID, ok := t.stopIDs[stopNumber]
	if !ok {
		return "", fmt.Errorf("unknown bus stop number %q", stopNumber)
	}
	return stopID, nil
}

func NewTimetable(
	zipPath string,
	location *time.Location,
	focusStopNumbers ...StopNumber,
) (*Timetable, error) {
	if location == nil {
		return nil, errors.New("timezone is required")
	}

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open GTFS dataset: %w", err)
	}
	defer func() { _ = reader.Close() }()

	timetable := &Timetable{
		location:   location,
		stopIDs:    make(map[StopNumber]StopID),
		stopPlaces: make(map[StopID]stopPosition),
		departures: make(map[StopID][]stopDeparture),
		calendars:  make(map[ServiceID]serviceCalendar),
		exceptions: make(map[ServiceID]map[string]int),
		tripIndex:  make(map[TripID]int),
	}

	if err := timetable.loadStops(&reader.Reader); err != nil {
		return nil, err
	}

	if err := timetable.loadRoutesAndTrips(&reader.Reader); err != nil {
		return nil, err
	}

	if err := timetable.loadCalendars(&reader.Reader); err != nil {
		return nil, err
	}

	if err := timetable.loadStopTimes(&reader.Reader); err != nil {
		return nil, err
	}

	if err := timetable.loadFocusTrips(&reader.Reader, focusStopNumbers); err != nil {
		return nil, err
	}

	return timetable, nil
}

// gtfsFileName identifies a CSV member of the GTFS archive, such as
// "stops.txt".
type gtfsFileName string

// csvColumn identifies a column of a GTFS CSV file by its header name.
type csvColumn string

func (t *Timetable) streamCSV(
	reader *zip.Reader,
	name gtfsFileName,
	rowFn func(record []string, headers map[string]int) error,
) error {
	file := findCSVFile(reader, name)
	if file == nil {
		return nil
	}

	return streamCSVFile(file, name, rowFn)
}

// findCSVFile returns the first archive member whose base name
// matches, or nil when the archive has no such file.
func findCSVFile(reader *zip.Reader, name gtfsFileName) *zip.File {
	for _, file := range reader.File {
		if path.Base(file.Name) == string(name) {
			return file
		}
	}

	return nil
}

// streamCSVFile streams one CSV member, invoking rowFn for each data
// record with the column index built from the header row.
func streamCSVFile(
	file *zip.File,
	name gtfsFileName,
	rowFn func(record []string, headers map[string]int) error,
) error {
	rc, err := file.Open()
	if err != nil {
		return fmt.Errorf("open %s: %w", name, err)
	}
	defer func() { _ = rc.Close() }()

	csvReader := csv.NewReader(rc)
	csvReader.FieldsPerRecord = -1
	csvReader.ReuseRecord = true

	headers, err := readCSVHeaders(csvReader, name)
	if errors.Is(err, errEmptyGTFSFile) {
		// Empty file: no header row, no records.
		return nil
	}
	if err != nil {
		return err
	}

	return streamCSVRows(csvReader, name, func(record []string) error {
		return rowFn(record, headers)
	})
}

// errEmptyGTFSFile signals that a GTFS CSV file is empty — no header
// row and no records — so the streaming load has nothing to read.
var errEmptyGTFSFile = errors.New("empty GTFS file")

// readCSVHeaders reads the header record and builds the column index,
// trimming whitespace and a leading byte-order mark. An empty file
// yields errEmptyGTFSFile.
func readCSVHeaders(csvReader *csv.Reader, name gtfsFileName) (map[string]int, error) {
	record, err := csvReader.Read()
	if err != nil {
		if err == io.EOF {
			return nil, errEmptyGTFSFile
		}

		return nil, fmt.Errorf("read %s header: %w", name, err)
	}

	headers := make(map[string]int, len(record))
	for i, header := range record {
		headers[strings.TrimPrefix(
			strings.TrimSpace(header),
			"\ufeff",
		)] = i
	}

	return headers, nil
}

// streamCSVRows invokes rowFn for each data record until EOF.
func streamCSVRows(
	csvReader *csv.Reader,
	name gtfsFileName,
	rowFn func(record []string) error,
) error {
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}

		if err := rowFn(record); err != nil {
			return err
		}
	}
}

func field(record []string, headers map[string]int, name csvColumn) string {
	index, ok := headers[string(name)]
	if !usableFieldIndex(index, ok, len(record)) {
		return ""
	}

	return record[index]
}

// usableFieldIndex reports whether a header lookup result addresses
// a field within the record: the column exists and its index falls
// inside the record's fields.
func usableFieldIndex(index int, ok bool, recordLen int) bool {
	return ok && index >= 0 && index < recordLen
}

func (t *Timetable) loadStops(reader *zip.Reader) error {
	return t.streamCSV(reader, "stops.txt", func(record []string, headers map[string]int) error {
		stopNumber := StopNumber(field(record, headers, "stop_code"))
		stopID := StopID(field(record, headers, "stop_id"))
		if stopNumber == "" || stopID == "" {
			return nil
		}

		t.stopIDs[stopNumber] = stopID

		lat, latErr := strconv.ParseFloat(field(record, headers, "stop_lat"), 64)
		lon, lonErr := strconv.ParseFloat(field(record, headers, "stop_lon"), 64)
		if latErr == nil && lonErr == nil {
			t.stopPlaces[stopID] = stopPosition{Lat: lat, Lon: lon}
		}

		return nil
	})
}

func (t *Timetable) loadRoutesAndTrips(reader *zip.Reader) error {
	routes := make(map[string]string)

	if err := t.streamCSV(reader, "routes.txt", func(record []string, headers map[string]int) error {
		routeID := field(record, headers, "route_id")
		if routeID == "" {
			return nil
		}

		routeName := field(record, headers, "route_short_name")
		if routeName == "" {
			routeName = routeID
		}

		routes[routeID] = routeName

		return nil
	}); err != nil {
		return err
	}

	return t.streamCSV(reader, "trips.txt", func(record []string, headers map[string]int) error {
		tripID := TripID(field(record, headers, "trip_id"))
		if tripID == "" {
			return nil
		}

		t.tripIndex[tripID] = len(t.tripInfos)
		t.tripInfos = append(t.tripInfos, tripInfo{
			TripID:      tripID,
			ServiceID:   ServiceID(field(record, headers, "service_id")),
			Route:       routes[field(record, headers, "route_id")],
			Destination: field(record, headers, "trip_headsign"),
			ShapeID:     field(record, headers, "shape_id"),
		})

		return nil
	})
}

func (t *Timetable) loadCalendars(reader *zip.Reader) error {
	if err := t.streamCSV(reader, "calendar.txt", func(record []string, headers map[string]int) error {
		startDate, err := parseGTFSDate(field(record, headers, "start_date"), t.location)
		if err != nil {
			return fmt.Errorf("parse calendar start date: %w", err)
		}

		endDate, err := parseGTFSDate(field(record, headers, "end_date"), t.location)
		if err != nil {
			return fmt.Errorf("parse calendar end date: %w", err)
		}

		t.calendars[ServiceID(field(record, headers, "service_id"))] = serviceCalendar{
			StartDate: startDate,
			EndDate:   endDate,
			Weekdays: [7]bool{
				field(record, headers, "monday") == "1",
				field(record, headers, "tuesday") == "1",
				field(record, headers, "wednesday") == "1",
				field(record, headers, "thursday") == "1",
				field(record, headers, "friday") == "1",
				field(record, headers, "saturday") == "1",
				field(record, headers, "sunday") == "1",
			},
		}

		return nil
	}); err != nil {
		return err
	}

	return t.streamCSV(reader, "calendar_dates.txt", func(record []string, headers map[string]int) error {
		serviceID := ServiceID(field(record, headers, "service_id"))

		date, err := parseGTFSDate(field(record, headers, "date"), t.location)
		if err != nil {
			return fmt.Errorf("parse calendar exception date: %w", err)
		}

		if t.exceptions[serviceID] == nil {
			t.exceptions[serviceID] = make(map[string]int)
		}

		exceptionType, err := strconv.Atoi(field(record, headers, "exception_type"))
		if err != nil {
			return fmt.Errorf("parse calendar exception type: %w", err)
		}

		t.exceptions[serviceID][date.Format("20060102")] = exceptionType

		return nil
	})
}

func (t *Timetable) loadStopTimes(reader *zip.Reader) error {
	return t.streamCSV(reader, "stop_times.txt", func(record []string, headers map[string]int) error {
		tripKey, ok := headerField(headers, "trip_id")
		if !ok || tripKey >= len(record) {
			return nil
		}

		tripIndex, ok := t.tripIndex[TripID(record[tripKey])]
		if !ok {
			return nil
		}

		stopKey, ok := headerField(headers, "stop_id")
		if !ok || stopKey >= len(record) {
			return nil
		}

		departureValue := field(record, headers, "departure_time")
		if departureValue == "" {
			departureValue = field(record, headers, "arrival_time")
		}

		departure, err := parseGTFSTime(departureValue)
		if err != nil {
			// GTFS feeds carry occasional malformed rows; skip the
			// record rather than aborting the whole load.
			log.Printf("bus: skipping departures row with unparseable time %q: %v", departureValue, err)

			return nil
		}

		stopID := StopID(record[stopKey])

		t.departures[stopID] = append(
			t.departures[stopID],
			stopDeparture{
				TripIndex: int32(tripIndex),               // #nosec G115 -- trip index bounded by the trip slice length
				Seconds:   int32(departure / time.Second), // #nosec G115 -- seconds within the service day, far below the int32 max
			},
		)

		return nil
	})
}

func headerField(headers map[string]int, name csvColumn) (int, bool) {
	index, ok := headers[string(name)]

	return index, ok
}

func parseGTFSDate(value string, location *time.Location) (time.Time, error) {
	return time.ParseInLocation("20060102", value, location)
}

func parseGTFSTime(value string) (time.Duration, error) {
	fields, err := parseGTFSTimeFields(value)
	if err != nil {
		return 0, err
	}

	hours, minutes, seconds := fields[0], fields[1], fields[2]

	if invalidGTFSTimeFields(hours, minutes, seconds) {
		return 0, fmt.Errorf("invalid GTFS time %q", value)
	}

	return time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second, nil
}

// parseGTFSTimeFields splits a GTFS time into its hour, minute, and
// second components, parsing each as an integer.
func parseGTFSTimeFields(value string) ([3]int, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return [3]int{}, fmt.Errorf("invalid GTFS time %q", value)
	}

	var fields [3]int
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return [3]int{}, err
		}

		fields[i] = n
	}

	return fields, nil
}

// invalidGTFSTimeFields reports whether the parsed time fields fall
// outside their valid ranges: negative values anywhere, or minutes
// or seconds above 59. Hours are unbounded above because GTFS times
// past midnight run past 24.
func invalidGTFSTimeFields(hours, minutes, seconds int) bool {
	return hours < 0 || minutes < 0 || minutes > 59 || seconds < 0 || seconds > 59
}

func (t *Timetable) GetDepartures(
	stopNumber StopNumber,
	now time.Time,
	limit int,
) ([]Departure, error) {
	stopID, err := t.stopID(stopNumber)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 5
	}

	now = now.In(t.location)

	today := time.Date(
		now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, t.location,
	)

	var results []Departure

	for offset := -1; offset <= 1; offset++ {
		serviceDate := today.AddDate(0, 0, offset)

		for _, scheduled := range t.departures[stopID] {
			info := t.tripInfos[scheduled.TripIndex]

			if !t.isServiceActive(info.ServiceID, serviceDate) {
				continue
			}

			departureTime := serviceDate.Add(
				time.Duration(scheduled.Seconds) * time.Second,
			)

			if departureTime.Before(now) {
				continue
			}

			minutesAway := int(math.Ceil(
				departureTime.Sub(now).Minutes(),
			))

			results = append(results, Departure{
				StopNumber:    string(stopNumber),
				StopID:        string(stopID),
				TripID:        string(info.TripID),
				Route:         info.Route,
				Destination:   info.Destination,
				ScheduledTime: departureTime,
				ExpectedTime:  departureTime,
				MinutesAway:   minutesAway,
				IsRealtime:    false,
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].ScheduledTime.Before(results[j].ScheduledTime)
	})

	if len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

func (t *Timetable) isServiceActive(serviceID ServiceID, date time.Time) bool {
	dateKey := date.Format("20060102")

	// Calendar exceptions override the normal weekly calendar.
	if exceptions, exists := t.exceptions[serviceID]; exists {
		if exceptionType, exists := exceptions[dateKey]; exists {
			return exceptionType == 1
		}
	}

	calendar, exists := t.calendars[serviceID]
	if !exists {
		return false
	}

	if date.Before(calendar.StartDate) || date.After(calendar.EndDate) {
		return false
	}

	weekday := int(date.Weekday() - time.Monday)
	if weekday < 0 {
		weekday = 6
	}

	return calendar.Weekdays[weekday]
}
