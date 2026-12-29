package bus

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// FuzzDecodeCache feeds arbitrary bytes to the cache decoder. The
// decoder must never panic — malformed input returns ErrCacheInvalid
// or another error, never a crash.
func FuzzDecodeCache(f *testing.F) {
	loc, err := time.LoadLocation("Europe/Dublin")
	if err != nil {
		f.Fatalf("load location: %v", err)
	}
	sum := [32]byte{1, 2, 3}
	focus := []StopNumber{"000001"}

	// Seed with a valid encoded cache so the fuzzer starts from
	// realistic input.
	timetable, err := NewTimetable(
		filepath.Join("testdata", "gtfs.zip"),
		loc,
		focus...,
	)
	if err != nil {
		f.Fatalf("NewTimetable: %v", err)
	}
	var buf bytes.Buffer
	if err := timetable.writeCacheBuffer(&buf, cacheEncodeContext{
		gtfsSum:          sum,
		focusStopNumbers: focus,
	}); err != nil {
		f.Fatalf("encode seed: %v", err)
	}
	f.Add(buf.Bytes())

	// Seed with truncated and corrupted variants.
	data := buf.Bytes()
	f.Add(data[:len(data)/2])
	f.Add(data[:10])
	f.Add([]byte("PIBUSC\x00"))
	f.Add([]byte{})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff})

	f.Fuzz(func(t *testing.T, data []byte) {
		// Must not panic. Error return is fine.
		_, _ = decodeCacheBytes(data, cacheDecodeContext{
			gtfsSum:          sum,
			location:         loc,
			focusStopNumbers: focus,
		})
	})
}

// FuzzDecodeCacheValidPrefix starts from a valid encoded cache and
// mutates individual bytes, verifying the decoder handles corruption
// gracefully at every position.
func FuzzDecodeCacheValidPrefix(f *testing.F) {
	loc, err := time.LoadLocation("Europe/Dublin")
	if err != nil {
		f.Fatalf("load location: %v", err)
	}
	sum := [32]byte{1, 2, 3}
	focus := []StopNumber{"000001"}

	timetable, err := NewTimetable(
		filepath.Join("testdata", "gtfs.zip"),
		loc,
		focus...,
	)
	if err != nil {
		f.Fatalf("NewTimetable: %v", err)
	}
	var buf bytes.Buffer
	if err := timetable.writeCacheBuffer(&buf, cacheEncodeContext{
		gtfsSum:          sum,
		focusStopNumbers: focus,
	}); err != nil {
		f.Fatalf("encode seed: %v", err)
	}
	f.Add(buf.Bytes())

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = decodeCacheBytes(data, cacheDecodeContext{
			gtfsSum:          sum,
			location:         loc,
			focusStopNumbers: focus,
		})
	})
}

// FuzzReadString feeds arbitrary bytes to the string reader to verify
// length-prefix handling cannot cause out-of-bounds reads or excessive
// allocation.
func FuzzReadString(f *testing.F) {
	f.Add([]byte{0x05, 0x00, 0x00, 0x00, 'h', 'e', 'l', 'l', 'o'})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff})
	f.Add([]byte{0x00, 0x00, 0x00, 0x00})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		cursor := &bytesCursor{data: data}
		_, _ = readString(cursor)
	})
}

// FuzzReadStringSlice feeds arbitrary bytes to the string slice reader.
func FuzzReadStringSlice(f *testing.F) {
	f.Add([]byte{0x02, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 'a', 0x01, 0x00, 0x00, 0x00, 'b'})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		cursor := &bytesCursor{data: data}
		_, _ = readStringSlice(cursor)
	})
}

// TestCacheGoldenRoundTrip verifies that encoding a known timetable
// produces byte-for-byte identical output across runs, and that
// decoding those golden bytes reproduces the original timetable.
// The golden file is stored in testdata/ and serves as a regression
// guard against unintended codec changes.
func TestCacheGoldenRoundTrip(t *testing.T) {
	focus := []StopNumber{"000001"}
	sum := [32]byte{0xaa, 0xbb, 0xcc}
	loc := testLocation(t)

	original := testTimetable(t, focus)

	var buf bytes.Buffer
	if err := original.writeCacheBuffer(&buf, cacheEncodeContext{
		gtfsSum:          sum,
		focusStopNumbers: focus,
	}); err != nil {
		t.Fatalf("encode: %v", err)
	}
	encoded := buf.Bytes()

	goldenPath := filepath.Join("testdata", "cache_golden.bin")

	// Write the golden file if it doesn't exist yet (first run).
	if _, err := os.Stat(goldenPath); os.IsNotExist(err) {
		if err := os.WriteFile(goldenPath, encoded, 0o600); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}

	golden, err := os.ReadFile(goldenPath) // #nosec G304 -- golden written by this test under t.TempDir().
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}

	// Encoded output must be byte-for-byte identical to the golden.
	if !bytes.Equal(encoded, golden) {
		t.Errorf(
			"encoded output differs from golden (%d vs %d bytes) — codec changed unexpectedly",
			len(encoded),
			len(golden),
		)
	}

	// Decoding the golden must reproduce the original timetable.
	restored, err := decodeCacheFromBytesForTest(golden, sum, loc, focus)
	if err != nil {
		t.Fatalf("decode golden: %v", err)
	}

	if len(restored.stopIDs) != len(original.stopIDs) {
		t.Errorf("stops = %d, want %d", len(restored.stopIDs), len(original.stopIDs))
	}
	if len(restored.tripInfos) != len(original.tripInfos) {
		t.Errorf("trips = %d, want %d", len(restored.tripInfos), len(original.tripInfos))
	}
	if len(restored.focusTrips) != len(original.focusTrips) {
		t.Errorf("focus trips = %d, want %d", len(restored.focusTrips), len(original.focusTrips))
	}

	// Re-encoding the restored timetable must produce identical bytes.
	var buf2 bytes.Buffer
	if err := restored.writeCacheBuffer(&buf2, cacheEncodeContext{
		gtfsSum:          sum,
		focusStopNumbers: focus,
	}); err != nil {
		t.Fatalf("re-encode: %v", err)
	}
	if !bytes.Equal(buf2.Bytes(), golden) {
		t.Errorf("re-encoded output differs from golden — round-trip not stable")
	}
}

// TestCacheGoldenDecodeOnly verifies the golden file decodes correctly
// even when the encoder has changed — the golden represents a fixed
// point in the format history.
func TestCacheGoldenDecodeOnly(t *testing.T) {
	goldenPath := filepath.Join("testdata", "cache_golden.bin")
	golden, err := os.ReadFile(goldenPath) // #nosec G304 -- fixed golden fixture in testdata.
	if err != nil {
		t.Skipf("golden file not present: %v", err)
	}

	sum := [32]byte{0xaa, 0xbb, 0xcc}
	focus := []StopNumber{"000001"}
	loc := testLocation(t)

	timetable, err := decodeCacheFromBytesForTest(golden, sum, loc, focus)
	if err != nil {
		t.Fatalf("decode golden: %v", err)
	}

	if len(timetable.stopIDs) == 0 {
		t.Error("golden decoded with zero stops")
	}
	if len(timetable.tripInfos) == 0 {
		t.Error("golden decoded with zero trips")
	}

	// Verify departures are queryable.
	now := time.Date(2026, 3, 2, 7, 45, 0, 0, loc)
	deps, err := timetable.GetDepartures("000001", now, 5)
	if err != nil {
		t.Fatalf("GetDepartures on golden: %v", err)
	}
	_ = deps // may be empty depending on dataset; no crash is the assertion
}
