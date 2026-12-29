package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

type AlarmRepository struct {
	db *sql.DB
}

func NewAlarmRepository(db *sql.DB) *AlarmRepository {
	return &AlarmRepository{db: db}
}

// alarmRow mirrors the alarms table columns. The db tags are the single
// source of truth for column names and ordering — SELECT column lists,
// INSERT/UPDATE statements, and scan destinations are all derived from
// this struct via reflection, eliminating the positional mapping
// duplication that previously existed across alarmColumns, scanAlarm,
// Create, and Update.
type alarmRow struct {
	ID                        string         `db:"id"`
	Name                      string         `db:"name"`
	Time                      string         `db:"time"`
	Enabled                   bool           `db:"enabled"`
	Days                      string         `db:"days"`
	Date                      sql.NullString `db:"date"`
	TargetType                string         `db:"target_type"`
	TargetID                  string         `db:"target_id"`
	SourceType                string         `db:"source_type"`
	SourceURI                 string         `db:"source_uri"`
	SourceName                string         `db:"source_name"`
	SonosEnabled              bool           `db:"sonos_enabled"`
	Volume                    int            `db:"volume"`
	GradualVolume             bool           `db:"gradual_volume"`
	VolumeDuration            int            `db:"volume_duration"`
	SonosStartVolume          int            `db:"sonos_start_volume"`
	SonosStartOffset          int            `db:"sonos_start_offset"`
	HueEnabled                bool           `db:"hue_enabled"`
	HueLightIDs               string         `db:"hue_light_ids"`
	HueStartOffset            int            `db:"hue_start_offset"`
	HueStartBrightness        int            `db:"hue_start_brightness"`
	HueBrightness             int            `db:"hue_brightness"`
	HueGradualBrightness      bool           `db:"hue_gradual_brightness"`
	HueBrightnessDuration     int            `db:"hue_brightness_duration"`
	HueColourTemperature      sql.NullInt64  `db:"hue_colour_temperature"`
	KasaEnabled               bool           `db:"kasa_enabled"`
	KasaPlugIDs               string         `db:"kasa_plug_ids"`
	ChromecastEnabled         bool           `db:"chromecast_enabled"`
	ChromecastDeviceID        string         `db:"chromecast_device_id"`
	ChromecastDisplayOffset   int            `db:"chromecast_display_offset"`
	ChromecastDisplayDuration int            `db:"chromecast_display_duration"`
	BoardTimeline             string         `db:"board_timeline"`
	BoardTimelinePreset       sql.NullString `db:"board_timeline_preset"`
	BoardIntro                string         `db:"board_intro"`
	BoardIntroDuration        sql.NullInt64  `db:"board_intro_duration"`
	ChromecastCalendarID      sql.NullString `db:"chromecast_calendar_id"`
	CreatedAt                 string         `db:"created_at"`
	UpdatedAt                 string         `db:"updated_at"`
}

// alarmColumns derives the SELECT column list from the alarmRow db tags.
var alarmColumns = func() string {
	cols := make([]string, 0, reflect.TypeOf(alarmRow{}).NumField())
	t := reflect.TypeOf(alarmRow{})
	for i := 0; i < t.NumField(); i++ {
		cols = append(cols, t.Field(i).Tag.Get("db"))
	}
	return strings.Join(cols, ", ")
}()

// scanDestinations returns pointers to each alarmRow field in db-tag
// order, suitable for passing to row.Scan.
func scanDestinations(row *alarmRow) []any {
	v := reflect.ValueOf(row).Elem()
	dests := make([]any, 0, v.NumField())
	for i := 0; i < v.NumField(); i++ {
		dests = append(dests, v.Field(i).Addr().Interface())
	}
	return dests
}

// writeValues returns the field values in db-tag order, suitable for
// passing as INSERT/UPDATE arguments. Nullable fields are unwrapped to
// their underlying value or nil.
func writeValues(row *alarmRow) []any {
	v := reflect.ValueOf(row).Elem()
	vals := make([]any, 0, v.NumField())
	for i := 0; i < v.NumField(); i++ {
		vals = append(vals, writeValue(v.Field(i)))
	}
	return vals
}

// writeValue unwraps one alarmRow field for a write: sql.Null* types
// become their underlying value or nil, everything else passes through.
func writeValue(f reflect.Value) any {
	switch value := f.Interface().(type) {
	case sql.NullString:
		if !value.Valid {
			return nil
		}
		return value.String
	case sql.NullInt64:
		if !value.Valid {
			return nil
		}
		return value.Int64
	default:
		return value
	}
}

// placeholders returns a comma-separated list of ? placeholders matching
// the number of alarmRow fields.
var placeholders = func() string {
	n := reflect.TypeOf(alarmRow{}).NumField()
	ph := make([]string, n)
	for i := range ph {
		ph[i] = "?"
	}
	return strings.Join(ph, ", ")
}()

// updateAssignments returns "col = ?" pairs for all fields except id and
// created_at, which are not updated.
var updateAssignments = func() string {
	t := reflect.TypeOf(alarmRow{})
	parts := make([]string, 0, t.NumField()-2)
	for i := 0; i < t.NumField(); i++ {
		col := t.Field(i).Tag.Get("db")
		if col == "id" || col == "created_at" {
			continue
		}
		parts = append(parts, col+" = ?")
	}
	return strings.Join(parts, ", ")
}()

// updateValues returns write values excluding id and created_at, with
// the id appended last for the WHERE clause.
func updateValues(row *alarmRow) []any {
	all := writeValues(row)
	t := reflect.TypeOf(alarmRow{})
	vals := make([]any, 0, len(all))
	for i := 0; i < t.NumField(); i++ {
		col := t.Field(i).Tag.Get("db")
		if col == "id" || col == "created_at" {
			continue
		}
		vals = append(vals, all[i])
	}
	// Append id for the WHERE clause.
	vals = append(vals, row.ID)
	return vals
}

// alarmToRow converts a domain alarm to its database row representation,
// handling JSON encoding, nullable fields, and reference trimming.
func alarmToRow(a *alarm.Alarm, id string, now time.Time) (*alarmRow, error) {
	jsonFields, err := marshalAlarmJSON(a)
	if err != nil {
		return nil, err
	}

	row := &alarmRow{
		ID:                        id,
		Name:                      a.Name,
		Time:                      a.Time,
		Enabled:                   a.Enabled,
		Days:                      jsonFields.days,
		TargetType:                a.Sonos.Target.Type,
		TargetID:                  a.Sonos.Target.ID,
		SourceType:                a.Sonos.Source.Type,
		SourceURI:                 a.Sonos.Source.URI,
		SourceName:                a.Sonos.Source.Name,
		SonosEnabled:              a.Sonos.Enabled,
		Volume:                    a.Sonos.Volume,
		GradualVolume:             a.Sonos.GradualVolume,
		VolumeDuration:            a.Sonos.VolumeDuration,
		SonosStartVolume:          a.Sonos.StartVolume,
		SonosStartOffset:          a.Sonos.StartOffsetMinutes,
		HueEnabled:                a.Hue.Enabled,
		HueLightIDs:               jsonFields.lightIDs,
		HueStartOffset:            a.Hue.StartOffsetMinutes,
		HueStartBrightness:        a.Hue.StartBrightness,
		HueBrightness:             a.Hue.Brightness,
		HueGradualBrightness:      a.Hue.GradualBrightness,
		HueBrightnessDuration:     a.Hue.BrightnessDuration,
		KasaEnabled:               a.Kasa.Enabled,
		KasaPlugIDs:               jsonFields.plugIDs,
		ChromecastEnabled:         a.Chromecast.Enabled,
		ChromecastDeviceID:        a.Chromecast.DeviceID,
		ChromecastDisplayOffset:   a.Chromecast.DisplayOffsetMinutes,
		ChromecastDisplayDuration: a.Chromecast.DisplayDurationMinutes,
		BoardTimeline:             a.Chromecast.BoardTimeline,
		BoardIntro:                a.Chromecast.BoardIntro,
		CreatedAt:                 now.Format(time.RFC3339Nano),
		UpdatedAt:                 now.Format(time.RFC3339Nano),
	}

	setNullableFields(row, a)

	return row, nil
}

// alarmJSONFields holds the JSON-encoded columns of an alarm row.
type alarmJSONFields struct {
	days     string
	lightIDs string
	plugIDs  string
}

// marshalAlarmJSON encodes the alarm's JSON columns in row order:
// days, Hue light IDs, Kasa plug IDs.
func marshalAlarmJSON(a *alarm.Alarm) (alarmJSONFields, error) {
	days, err := marshalJSON(a.Days, "alarm days")
	if err != nil {
		return alarmJSONFields{}, err
	}

	lightIDs, err := marshalJSON(a.Hue.LightIDs, "Hue light IDs")
	if err != nil {
		return alarmJSONFields{}, err
	}

	plugIDs, err := marshalJSON(a.Kasa.PlugIDs, "Kasa plug IDs")
	if err != nil {
		return alarmJSONFields{}, err
	}

	return alarmJSONFields{days: days, lightIDs: lightIDs, plugIDs: plugIDs}, nil
}

func marshalJSON(v any, what string) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encoding %s: %w", what, err)
	}

	return string(raw), nil
}

// setNullableFields fills the row's nullable columns from the domain
// alarm: zero values stay NULL.
func setNullableFields(row *alarmRow, a *alarm.Alarm) {
	if a.Date != nil {
		row.Date = sql.NullString{String: a.Date.Format("2006-01-02"), Valid: true}
	}
	if a.Hue.ColourTemperature != 0 {
		row.HueColourTemperature = sql.NullInt64{Int64: int64(a.Hue.ColourTemperature), Valid: true}
	}
	// Trim to match the cast path's lookup, so a padded reference cannot
	// reach the foreign key and fail with an opaque constraint error.
	if preset := strings.TrimSpace(a.Chromecast.BoardTimelinePreset); preset != "" {
		row.BoardTimelinePreset = sql.NullString{String: preset, Valid: true}
	}
	if a.Chromecast.BoardIntroDuration != nil {
		row.BoardIntroDuration = sql.NullInt64{Int64: int64(*a.Chromecast.BoardIntroDuration), Valid: true}
	}
	// Trim to match the calendar lookup's IDs, so a padded reference
	// cannot reach the foreign key and fail with an opaque constraint
	// error.
	if trimmed := strings.TrimSpace(a.Chromecast.CalendarID); trimmed != "" {
		row.ChromecastCalendarID = sql.NullString{String: trimmed, Valid: true}
	}
}

// rowToAlarm converts a database row back to a domain alarm, handling
// JSON decoding, nullable field extraction, and timestamp parsing.
func rowToAlarm(row *alarmRow) (*alarm.Alarm, error) {
	a := &alarm.Alarm{
		ID:      row.ID,
		Name:    row.Name,
		Time:    row.Time,
		Enabled: row.Enabled,
		Sonos: alarm.SonosSettings{
			Enabled: row.SonosEnabled,
			Target: alarm.SonosTarget{
				Type: row.TargetType,
				ID:   row.TargetID,
			},
			Source: alarm.AudioSource{
				Type: row.SourceType,
				URI:  row.SourceURI,
				Name: row.SourceName,
			},
			Volume:             row.Volume,
			StartVolume:        row.SonosStartVolume,
			GradualVolume:      row.GradualVolume,
			VolumeDuration:     row.VolumeDuration,
			StartOffsetMinutes: row.SonosStartOffset,
		},
		Hue: alarm.HueSettings{
			Enabled:            row.HueEnabled,
			StartOffsetMinutes: row.HueStartOffset,
			StartBrightness:    row.HueStartBrightness,
			Brightness:         row.HueBrightness,
			GradualBrightness:  row.HueGradualBrightness,
			BrightnessDuration: row.HueBrightnessDuration,
		},
		Kasa: alarm.KasaSettings{
			Enabled: row.KasaEnabled,
		},
		Chromecast: alarm.ChromecastSettings{
			Enabled:                row.ChromecastEnabled,
			DeviceID:               row.ChromecastDeviceID,
			DisplayOffsetMinutes:   row.ChromecastDisplayOffset,
			DisplayDurationMinutes: row.ChromecastDisplayDuration,
			BoardTimeline:          row.BoardTimeline,
			BoardIntro:             row.BoardIntro,
		},
	}

	if err := decodeAlarmJSON(row, a); err != nil {
		return nil, err
	}

	if err := extractNullableFields(row, a); err != nil {
		return nil, err
	}

	if err := parseAlarmTimestamps(row, a); err != nil {
		return nil, err
	}

	return a, nil
}

// decodeAlarmJSON decodes the row's JSON columns into the domain alarm,
// in row order: days, Hue light IDs, Kasa plug IDs.
func decodeAlarmJSON(row *alarmRow, a *alarm.Alarm) error {
	if err := unmarshalJSON(row.Days, &a.Days, "alarm days"); err != nil {
		return err
	}

	if err := unmarshalJSON(row.HueLightIDs, &a.Hue.LightIDs, "Hue light IDs"); err != nil {
		return err
	}

	if err := unmarshalJSON(row.KasaPlugIDs, &a.Kasa.PlugIDs, "Kasa plug IDs"); err != nil {
		return err
	}

	return nil
}

func unmarshalJSON(data string, dest any, what string) error {
	if err := json.Unmarshal([]byte(data), dest); err != nil {
		return fmt.Errorf("decoding %s: %w", what, err)
	}

	return nil
}

// extractNullableFields fills the domain alarm's optional fields from
// the row's nullable columns: invalid columns leave the zero value.
func extractNullableFields(row *alarmRow, a *alarm.Alarm) error {
	if row.Date.Valid {
		parsed, err := time.Parse("2006-01-02", row.Date.String)
		if err != nil {
			return fmt.Errorf("parsing alarm date: %w", err)
		}
		a.Date = &parsed
	}

	if row.HueColourTemperature.Valid {
		a.Hue.ColourTemperature = int(row.HueColourTemperature.Int64)
	}

	if row.BoardTimelinePreset.Valid {
		a.Chromecast.BoardTimelinePreset = row.BoardTimelinePreset.String
	}

	if row.BoardIntroDuration.Valid {
		duration := int(row.BoardIntroDuration.Int64)
		a.Chromecast.BoardIntroDuration = &duration
	}

	if row.ChromecastCalendarID.Valid {
		a.Chromecast.CalendarID = row.ChromecastCalendarID.String
	}

	return nil
}

// parseAlarmTimestamps parses the row's RFC3339Nano timestamps into the
// domain alarm.
func parseAlarmTimestamps(row *alarmRow, a *alarm.Alarm) error {
	createdAt, err := parseTimestamp(row.CreatedAt, "creation time")
	if err != nil {
		return err
	}
	a.CreatedAt = createdAt

	updatedAt, err := parseTimestamp(row.UpdatedAt, "update time")
	if err != nil {
		return err
	}
	a.UpdatedAt = updatedAt

	return nil
}

func parseTimestamp(value, what string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parsing %s: %w", what, err)
	}

	return parsed, nil
}

func (r *AlarmRepository) Create(
	ctx context.Context,
	a *alarm.Alarm,
) error {
	now := time.Now().UTC()

	id, err := newID()
	if err != nil {
		return fmt.Errorf("generating alarm ID: %w", err)
	}

	row, err := alarmToRow(a, id, now)
	if err != nil {
		return err
	}

	// #nosec G201 -- the column and placeholder lists derive from
	// alarmRow's struct tags at package init; every value is a bound
	// parameter, so no request input reaches the query text.
	query := fmt.Sprintf(
		"INSERT INTO alarms (%s) VALUES (%s)",
		alarmColumns,
		placeholders,
	)

	_, err = r.db.ExecContext(ctx, query, writeValues(row)...)
	if err != nil {
		return fmt.Errorf("creating alarm: %w", err)
	}

	a.ID = id
	a.CreatedAt = now
	a.UpdatedAt = now

	return nil
}

func (r *AlarmRepository) Get(
	ctx context.Context,
	id string,
) (*alarm.Alarm, error) {
	query := "SELECT " + alarmColumns + " FROM alarms WHERE id = ?"

	var row alarmRow
	err := r.db.QueryRowContext(ctx, query, id).Scan(scanDestinations(&row)...)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, alarm.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("getting alarm: %w", err)
	}

	return rowToAlarm(&row)
}

func (r *AlarmRepository) List(
	ctx context.Context,
) ([]alarm.Alarm, error) {
	// #nosec G202 -- alarmColumns derives from alarmRow's struct tags at
	// package init; no request input is concatenated into the query.
	query := "SELECT " + alarmColumns + " FROM alarms ORDER BY time ASC"

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("listing alarms: %w", err)
	}
	defer func() { _ = rows.Close() }()

	alarms := make([]alarm.Alarm, 0)

	for rows.Next() {
		var row alarmRow
		if err := rows.Scan(scanDestinations(&row)...); err != nil {
			return nil, fmt.Errorf("scanning alarm: %w", err)
		}

		a, err := rowToAlarm(&row)
		if err != nil {
			return nil, fmt.Errorf("scanning alarm: %w", err)
		}

		alarms = append(alarms, *a)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating alarms: %w", err)
	}

	return alarms, nil
}

func (r *AlarmRepository) Update(
	ctx context.Context,
	a *alarm.Alarm,
) error {
	now := time.Now().UTC()

	row, err := alarmToRow(a, a.ID, now)
	if err != nil {
		return err
	}

	// #nosec G201 -- updateAssignments derives from alarmRow's struct
	// tags at package init; every value, including the WHERE id, is a
	// bound parameter.
	query := fmt.Sprintf(
		"UPDATE alarms SET %s WHERE id = ?",
		updateAssignments,
	)

	result, err := r.db.ExecContext(ctx, query, updateValues(row)...)
	if err != nil {
		return fmt.Errorf("updating alarm: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking updated alarm: %w", err)
	}

	if affected == 0 {
		return alarm.ErrNotFound
	}

	a.UpdatedAt = now

	return nil
}

func (r *AlarmRepository) Delete(
	ctx context.Context,
	id string,
) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM alarms
		WHERE id = ?
	`, id)
	if err != nil {
		return fmt.Errorf("deleting alarm: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted alarm: %w", err)
	}

	if affected == 0 {
		return alarm.ErrNotFound
	}

	return nil
}

func newID() (string, error) {
	var id [16]byte

	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}

	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80

	encoded := make([]byte, 32)
	hex.Encode(encoded, id[:])

	return fmt.Sprintf(
		"%s-%s-%s-%s-%s",
		encoded[0:8],
		encoded[8:12],
		encoded[12:16],
		encoded[16:20],
		encoded[20:32],
	), nil
}

var _ alarm.Repository = (*AlarmRepository)(nil)
