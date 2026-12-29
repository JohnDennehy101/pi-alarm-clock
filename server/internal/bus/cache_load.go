package bus

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"syscall"
)

func loadTimetableCache(
	path string,
	params cacheDecodeContext,
) (*Timetable, error) {
	// #nosec G304 -- path is the configured data dir joined with the
	// fixed timetable.cache name.
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	timetable, err := loadTimetableCacheMmap(file, info.Size(), params)
	if err == nil {
		return timetable, nil
	}

	if !errors.Is(err, errNoTimetableCache) {
		return nil, err
	}

	return loadTimetableCacheStream(file, params)
}

// errNoTimetableCache signals that the mmap fast path is unavailable —
// an empty file or a failed mapping — so the caller falls back to the
// streaming decode.
var errNoTimetableCache = errors.New("timetable cache not mappable")

// loadTimetableCacheMmap attempts the mmap fast path. It returns
// errNoTimetableCache when mapping is unavailable, signalling the
// caller to fall back to the streaming decode.
func loadTimetableCacheMmap(
	file *os.File,
	size int64,
	params cacheDecodeContext,
) (*Timetable, error) {
	if size == 0 {
		return nil, errNoTimetableCache
	}

	data, err := syscall.Mmap(
		int(file.Fd()),
		0,
		int(size),
		syscall.PROT_READ,
		syscall.MAP_PRIVATE,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoTimetableCache, err)
	}

	timetable, decodeErr := decodeCacheBytes(data, params)
	if decodeErr != nil {
		_ = syscall.Munmap(data)

		return nil, decodeErr
	}

	timetable.cacheMmap = data

	return timetable, nil
}

// loadTimetableCacheStream decodes the cache through a buffered reader,
// the fallback when the file cannot be memory-mapped.
func loadTimetableCacheStream(
	file *os.File,
	params cacheDecodeContext,
) (*Timetable, error) {
	counter := &readCounter{r: bufio.NewReaderSize(file, 1<<20)}

	timetable, err := decodeCache(counter, params, func(rows int) ([]stopDeparture, error) {
		entries := make([]stopDeparture, rows)

		if err := binary.Read(counter.r, binary.LittleEndian, &entries); err != nil {
			return nil, err
		}

		counter.n += int64(rows) * 8

		return entries, nil
	})
	if err != nil {
		return nil, err
	}

	if err := counter.ensureDrained(); err != nil {
		return nil, err
	}

	return timetable, nil
}
