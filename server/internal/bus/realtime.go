package bus

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	DefaultRealtimeURL = "https://api.nationaltransport.ie/gtfsr/v2/gtfsr"

	realtimeMaxResponseBytes = 20 << 20
)

// RealtimeConfig is the connection configuration for a RealtimeClient.
type RealtimeConfig struct {
	URL    string
	APIKey string
}

type RealtimeClient struct {
	url    string
	apiKey string
	client *http.Client
}

func NewRealtimeClient(cfg RealtimeConfig) *RealtimeClient {
	url := cfg.URL
	if url == "" {
		url = DefaultRealtimeURL
	}

	return &RealtimeClient{
		url:    url,
		apiKey: cfg.APIKey,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

type RealtimeUpdate struct {
	TripID TripID
	StopID StopID
	Time   time.Time
}

func (c *RealtimeClient) Fetch(ctx context.Context) ([]RealtimeUpdate, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, fmt.Errorf("create realtime request: %w", err)
	}

	req.Header.Set("x-api-key", c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download realtime feed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("realtime feed returned status %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, realtimeMaxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("read realtime feed: %w", err)
	}

	updates, err := parseRealtimeFeed(body)
	if err != nil {
		return nil, fmt.Errorf("parse realtime feed: %w", err)
	}

	return updates, nil
}

//	FeedMessage{
//	  entity = 2 => FeedEntity{
//	    trip_update = 3 => TripUpdate{
//	      trip = 1 => TripDescriptor{ trip_id = 1 },
//	      stop_time_update = 2 => StopTimeUpdate{
//	        stop_id = 4, arrival = 2, departure = 3,
//	        schedule_relationship = 5 } } } }
//
// StopTimeEvent{ time = 2 }
func parseRealtimeFeed(data []byte) ([]RealtimeUpdate, error) {
	var updates []RealtimeUpdate

	err := walkProto(data, func(field protoField) error {
		if field.number == 2 {
			return parseRealtimeEntity(field.value, &updates)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return updates, nil
}

func parseRealtimeEntity(data []byte, updates *[]RealtimeUpdate) error {
	return walkProto(data, func(field protoField) error {
		if field.number == 3 {
			return parseRealtimeTripUpdate(field.value, updates)
		}

		return nil
	})
}

func parseRealtimeTripUpdate(data []byte, updates *[]RealtimeUpdate) error {
	var tripID TripID

	return walkProto(data, func(field protoField) error {
		switch field.number {
		case 1:
			return parseRealtimeTripDescriptor(field.value, &tripID)

		case 2:
			return appendRealtimeStopTimeUpdate(field.value, tripID, updates)

		default:
			return nil
		}
	})
}

// parseRealtimeTripDescriptor walks a TripDescriptor message,
// overwriting tripID only when the message carries a trip_id — a
// descriptor without one leaves any earlier value intact.
func parseRealtimeTripDescriptor(data []byte, tripID *TripID) error {
	return walkProto(data, func(field protoField) error {
		if field.number == 1 {
			*tripID = TripID(field.value)
		}

		return nil
	})
}

// appendRealtimeStopTimeUpdate parses one StopTimeUpdate and appends
// it to updates when it carries a usable time for the trip. The trip
// ID is read as it stands when this field is processed, since
// protobuf fields may arrive in any order.
func appendRealtimeStopTimeUpdate(
	data []byte,
	tripID TripID,
	updates *[]RealtimeUpdate,
) error {
	update, err := parseRealtimeStopTimeUpdate(data)
	if err != nil {
		return err
	}

	if unusableStopTimeUpdate(update, tripID) {
		return nil
	}

	*updates = append(*updates, RealtimeUpdate{
		TripID: tripID,
		StopID: update.stopID,
		Time:   update.at,
	})

	return nil
}

// unusableStopTimeUpdate reports whether a parsed StopTimeUpdate
// carries nothing worth recording: a SKIPPED schedule relationship,
// or a missing trip ID, stop ID, or event time.
func unusableStopTimeUpdate(update parsedStopTimeUpdate, tripID TripID) bool {
	return update.skipped || tripID == "" || update.stopID == "" || update.at.IsZero()
}

// parsedStopTimeUpdate is a parsed StopTimeUpdate: the stop, the resolved
// event time, and whether the schedule relationship is SKIPPED.
type parsedStopTimeUpdate struct {
	stopID  StopID
	at      time.Time
	skipped bool
}

// stopTimeUpdateFields is the raw parse state of a StopTimeUpdate
// message before the event time is resolved.
type stopTimeUpdateFields struct {
	stopID    StopID
	arrival   int64
	departure int64
	skipped   bool
}

func parseRealtimeStopTimeUpdate(data []byte) (parsedStopTimeUpdate, error) {
	fields, err := parseStopTimeUpdateFields(data)
	if err != nil {
		return parsedStopTimeUpdate{}, err
	}

	return fields.resolve(), nil
}

// parseStopTimeUpdateFields walks a StopTimeUpdate message,
// collecting the stop ID, arrival and departure event times, and
// the schedule relationship.
func parseStopTimeUpdateFields(data []byte) (stopTimeUpdateFields, error) {
	var fields stopTimeUpdateFields

	if err := walkProto(data, fields.visit); err != nil {
		return stopTimeUpdateFields{}, err
	}

	return fields, nil
}

// visit handles one field of a StopTimeUpdate message.
func (f *stopTimeUpdateFields) visit(field protoField) error {
	switch field.number {
	case 2, 3:
		return f.visitEventTime(field.number, field.value)

	case 4:
		f.stopID = StopID(field.value)

	case 5:
		f.visitScheduleRelationship(field.varint)
	}

	return nil
}

// visitEventTime parses an arrival (field 2) or departure (field 3)
// event time.
func (f *stopTimeUpdateFields) visitEventTime(field int, value []byte) error {
	at, err := parseRealtimeStopTimeEvent(value)
	if err != nil {
		return err
	}

	if field == 2 {
		f.arrival = at
	} else {
		f.departure = at
	}

	return nil
}

// visitScheduleRelationship records a SKIPPED (1) relationship.
func (f *stopTimeUpdateFields) visitScheduleRelationship(varint uint64) {
	if varint == 1 {
		f.skipped = true
	}
}

// resolve turns the raw fields into a parsedStopTimeUpdate: SKIPPED wins,
// then the departure time, then the arrival time; no time at all
// means an empty update.
func (f stopTimeUpdateFields) resolve() parsedStopTimeUpdate {
	if f.skipped {
		return parsedStopTimeUpdate{skipped: true}
	}

	at := f.departure
	if at == 0 {
		at = f.arrival
	}

	if at == 0 {
		return parsedStopTimeUpdate{}
	}

	return parsedStopTimeUpdate{stopID: f.stopID, at: time.Unix(at, 0)}
}

func parseRealtimeStopTimeEvent(data []byte) (int64, error) {
	at := int64(0)

	err := walkProto(data, func(field protoField) error {
		if field.number == 2 {
			at = int64(field.varint) // #nosec G115 -- GTFS-realtime timestamp in seconds since epoch, far below the int64 max
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return at, nil
}

// protoField is one decoded protobuf field: its number, the raw
// bytes for length-delimited and fixed-width fields, and the decoded
// value for varint fields.
type protoField struct {
	number int
	value  []byte
	varint uint64
}

// protoVisitor handles one decoded protobuf field.
type protoVisitor func(field protoField) error

// protoWalker decodes protobuf wire format, invoking the visitor for
// each field.
type protoWalker struct {
	visit protoVisitor
}

func walkProto(data []byte, visit protoVisitor) error {
	return protoWalker{visit: visit}.walk(data)
}

// walk consumes fields until data is exhausted.
func (w protoWalker) walk(data []byte) error {
	for len(data) > 0 {
		tag, n := binary.Uvarint(data)
		if n <= 0 {
			return errors.New("invalid protobuf tag")
		}
		data = data[n:]

		rest, err := w.field(data, tag)
		if err != nil {
			return err
		}

		data = rest
	}

	return nil
}

// field consumes one field of the given tag and returns the
// remaining bytes.
func (w protoWalker) field(data []byte, tag uint64) ([]byte, error) {
	switch wire := tag & 7; wire {
	case 0:
		return w.varint(data, tag)

	case 1:
		return w.fixed(data, tag, fixed64Field)

	case 2:
		return w.lengthDelimited(data, tag)

	case 5:
		return w.fixed(data, tag, fixed32Field)

	default:
		return nil, fmt.Errorf("unsupported protobuf wire type %d", wire)
	}
}

// fixedField describes a fixed-width wire type: its byte width and
// the label used in truncation errors.
type fixedField struct {
	width int
	bits  string
}

var (
	fixed64Field = fixedField{width: 8, bits: "64-bit"}
	fixed32Field = fixedField{width: 4, bits: "32-bit"}
)

// varint consumes a wire-type 0 varint field.
func (w protoWalker) varint(data []byte, tag uint64) ([]byte, error) {
	varint, n := binary.Uvarint(data)
	if n <= 0 {
		return nil, errors.New("invalid protobuf varint")
	}

	if err := w.visit(protoField{number: int(tag >> 3), varint: varint}); err != nil {
		return nil, err
	}

	return data[n:], nil
}

// fixed consumes a fixed-width field of the given kind.
func (w protoWalker) fixed(data []byte, tag uint64, kind fixedField) ([]byte, error) {
	if len(data) < kind.width {
		return nil, fmt.Errorf("truncated protobuf %s field", kind.bits)
	}

	if err := w.visit(protoField{number: int(tag >> 3), value: data[:kind.width]}); err != nil {
		return nil, err
	}

	return data[kind.width:], nil
}

// lengthDelimited consumes a wire-type 2 length-delimited field.
func (w protoWalker) lengthDelimited(data []byte, tag uint64) ([]byte, error) {
	length, n := binary.Uvarint(data)
	if n <= 0 {
		return nil, errors.New("invalid protobuf length")
	}
	data = data[n:]

	if uint64(len(data)) < length {
		return nil, errors.New("truncated protobuf field")
	}

	if err := w.visit(protoField{number: int(tag >> 3), value: data[:length]}); err != nil {
		return nil, err
	}

	return data[length:], nil
}
