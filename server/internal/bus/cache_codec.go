package bus

import (
	"encoding/binary"
	"errors"
	"math"
)

const (
	// cacheMagic identifies the file; the final byte is NUL.
	cacheMagic   = "PIBUSC\x00"
	cacheVersion = 1

	// cacheAlignment pads the stop-times rows section so a mapped
	// []stopDeparture is naturally aligned on every platform.
	cacheAlignment = 4096

	// cacheStringMax guards against corrupt length prefixes.
	cacheStringMax = 1 << 24
)

var ErrCacheInvalid = errors.New("bus timetable cache is invalid")

func cursorUint8(cursor cacheCursor) (uint8, error) {
	b, err := cursor.next(1)
	if err != nil {
		return 0, err
	}

	return b[0], nil
}

func cursorUint16(cursor cacheCursor) (uint16, error) {
	b, err := cursor.next(2)
	if err != nil {
		return 0, err
	}

	return binary.LittleEndian.Uint16(b), nil
}

func cursorUint32(cursor cacheCursor) (uint32, error) {
	b, err := cursor.next(4)
	if err != nil {
		return 0, err
	}

	return binary.LittleEndian.Uint32(b), nil
}

func cursorUint64(cursor cacheCursor) (uint64, error) {
	b, err := cursor.next(8)
	if err != nil {
		return 0, err
	}

	return binary.LittleEndian.Uint64(b), nil
}

func cursorInt32(cursor cacheCursor) (int32, error) {
	value, err := cursorUint32(cursor)

	return int32(value), err // #nosec G115 -- two's-complement reinterpretation of the cache word; mirrors the encode side
}

func cursorInt64(cursor cacheCursor) (int64, error) {
	value, err := cursorUint64(cursor)

	return int64(value), err // #nosec G115 -- two's-complement reinterpretation of the cache word; mirrors the encode side
}

func cursorFloat64(cursor cacheCursor) (float64, error) {
	bits, err := cursorUint64(cursor)

	return math.Float64frombits(bits), err
}

func readString(cursor cacheCursor) (string, error) {
	length, err := cursorUint32(cursor)
	if err != nil {
		return "", err
	}

	if length > cacheStringMax {
		return "", ErrCacheInvalid
	}

	b, err := cursor.next(int(length))
	if err != nil {
		return "", err
	}

	return string(b), nil
}

func readStringSlice(cursor cacheCursor) ([]string, error) {
	count, err := cursorUint32(cursor)
	if err != nil {
		return nil, err
	}

	if count > 1024 {
		return nil, ErrCacheInvalid
	}

	values := make([]string, 0, count)
	for i := uint32(0); i < count; i++ {
		value, err := readString(cursor)
		if err != nil {
			return nil, err
		}

		values = append(values, value)
	}

	return values, nil
}

// readCounted decodes a uint32 item count followed by that many
// items, each decoded by readOne in encode order.
func readCounted[T any](cursor cacheCursor, readOne func(cacheCursor) (T, error)) ([]T, error) {
	count, err := cursorUint32(cursor)
	if err != nil {
		return nil, err
	}

	items := make([]T, 0, count)

	for i := uint32(0); i < count; i++ {
		item, err := readOne(cursor)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return items, nil
}

func stringSlicesEqual[A ~string, B ~string](a []A, b []B) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if string(a[i]) != string(b[i]) {
			return false
		}
	}

	return true
}

// stringsOf converts named string values to plain strings.
func stringsOf[T ~string](values []T) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = string(value)
	}

	return out
}
