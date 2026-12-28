package bus

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"time"
)

func GTFSChecksum(path string) ([32]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return [32]byte{}, err
	}
	defer file.Close()

	var sum [32]byte

	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return sum, err
	}

	copy(sum[:], digest.Sum(nil))

	return sum, nil
}

func OpenTimetable(
	zipPath string,
	cachePath string,
	location *time.Location,
	focusStopNumbers ...string,
) (*Timetable, error) {
	sum, sumErr := GTFSChecksum(zipPath)

	if sumErr == nil && cachePath != "" {
		timetable, err := loadTimetableCache(
			cachePath,
			cacheDecodeContext{
				gtfsSum:          sum,
				location:         location,
				focusStopNumbers: focusStopNumbers,
			},
		)
		if err == nil {
			return timetable, nil
		}
	}

	timetable, err := NewTimetable(zipPath, location, focusStopNumbers...)
	if err != nil {
		return nil, err
	}

	if cachePath != "" && sumErr == nil {
		_ = timetable.WriteCache(cachePath, sum, focusStopNumbers)
	}

	return timetable, nil
}

func (t *Timetable) WriteCache(
	path string,
	gtfsSum [32]byte,
	focusStopNumbers []string,
) error {
	tmpPath := path + ".tmp"

	file, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("creating timetable cache: %w", err)
	}

	err = t.writeCache(bufio.NewWriterSize(file, 1<<20), gtfsSum, focusStopNumbers)

	if flushErr := file.Sync(); flushErr != nil && err == nil {
		err = flushErr
	}

	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		_ = os.Remove(tmpPath)

		return fmt.Errorf("writing timetable cache: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)

		return fmt.Errorf("publishing timetable cache: %w", err)
	}

	return nil
}

func (t *Timetable) writeCache(
	w *bufio.Writer,
	gtfsSum [32]byte,
	focusStopNumbers []string,
) error {
	counter := &writeCounter{w: w}

	err := t.encode(counter, gtfsSum, focusStopNumbers)

	if flushErr := w.Flush(); err == nil {
		err = flushErr
	}

	return err
}

func (t *Timetable) writeCacheBuffer(
	w io.Writer,
	gtfsSum [32]byte,
	focusStopNumbers []string,
) error {
	return t.writeCache(bufio.NewWriterSize(w, 1<<16), gtfsSum, focusStopNumbers)
}
