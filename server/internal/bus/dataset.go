package bus

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"
)

const (
	datasetURL    = "https://www.transportforireland.ie/transitData/Data/GTFS_All.zip"
	datasetName   = "GTFS.zip"
	datasetMaxAge = 7 * 24 * time.Hour
)

// DatasetPath is the filesystem path of the GTFS dataset archive.
type DatasetPath string

type DatasetManager struct {
	dataDir string
	client  *http.Client
}

func NewDatasetManager(dataDir string) *DatasetManager {
	return &DatasetManager{
		dataDir: dataDir,
		client: &http.Client{
			Timeout: 10 * time.Minute,
		},
	}
}

func (m *DatasetManager) Ensure(ctx context.Context) (DatasetPath, error) {
	if err := os.MkdirAll(m.dataDir, 0750); err != nil {
		return "", fmt.Errorf("create bus data directory: %w", err)
	}

	datasetPath := DatasetPath(filepath.Join(m.dataDir, datasetName))

	if m.isUpToDate(datasetPath) {
		return datasetPath, nil
	}

	if err := m.download(ctx, datasetPath); err != nil {
		if validateDataset(datasetPath) == nil {
			return datasetPath, fmt.Errorf(
				"refresh GTFS dataset; using existing cache: %w",
				err,
			)
		}

		return "", err
	}

	return datasetPath, nil
}

func (m *DatasetManager) isUpToDate(datasetPath DatasetPath) bool {
	info, err := os.Stat(string(datasetPath))
	if err != nil {
		return false
	}

	age := time.Since(info.ModTime())
	if age < 0 || age >= datasetMaxAge {
		return false
	}

	return validateDataset(datasetPath) == nil
}

func (m *DatasetManager) download(
	ctx context.Context,
	destination DatasetPath,
) error {
	body, err := m.fetchDataset(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()

	tempPath, err := m.saveToTempFile(body)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(string(tempPath)) }()

	return installDataset(tempPath, destination)
}

// fetchDataset requests the GTFS archive and returns the response
// body, rejecting non-OK statuses.
func (m *DatasetManager) fetchDataset(ctx context.Context) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		datasetURL,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create GTFS request: %w", err)
	}

	resp, err := m.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download GTFS dataset: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()

		return nil, fmt.Errorf(
			"GTFS download returned status %s",
			resp.Status,
		)
	}

	return resp.Body, nil
}

// saveToTempFile streams the dataset into a temporary file in the
// data directory and returns its path. The caller removes the file
// after a successful save; this function removes it on failure.
func (m *DatasetManager) saveToTempFile(body io.Reader) (DatasetPath, error) {
	tempFile, err := os.CreateTemp(m.dataDir, "gtfs-*.zip")
	if err != nil {
		return "", fmt.Errorf("create temporary GTFS file: %w", err)
	}

	tempPath := DatasetPath(tempFile.Name())

	if _, err := io.Copy(tempFile, body); err != nil {
		_ = tempFile.Close()
		_ = os.Remove(string(tempPath))

		return "", fmt.Errorf("save GTFS dataset: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		_ = os.Remove(string(tempPath))

		return "", fmt.Errorf("close GTFS dataset: %w", err)
	}

	return tempPath, nil
}

// installDataset validates the downloaded archive and replaces the
// destination with it.
func installDataset(tempPath, destination DatasetPath) error {
	if err := validateDataset(tempPath); err != nil {
		return fmt.Errorf("validate downloaded GTFS dataset: %w", err)
	}

	if err := os.Rename(string(tempPath), string(destination)); err != nil {
		return fmt.Errorf("replace GTFS dataset: %w", err)
	}

	return nil
}

func validateDataset(filename DatasetPath) error {
	reader, err := zip.OpenReader(string(filename))
	if err != nil {
		return fmt.Errorf("open GTFS archive: %w", err)
	}
	defer func() { _ = reader.Close() }()

	files := scanDatasetFiles(reader)

	if err := checkRequiredFiles(files.required); err != nil {
		return err
	}

	if !files.hasCalendar {
		return errors.New("missing calendar.txt and calendar_dates.txt")
	}

	return nil
}

// datasetFiles is the result of scanning a GTFS archive: which
// required files are present and whether a calendar file exists.
type datasetFiles struct {
	required    map[string]bool
	hasCalendar bool
}

// scanDatasetFiles walks the archive once, recording which required
// files are present and whether any calendar file exists.
func scanDatasetFiles(reader *zip.ReadCloser) datasetFiles {
	files := datasetFiles{
		required: map[string]bool{
			"agency.txt":     false,
			"routes.txt":     false,
			"trips.txt":      false,
			"stops.txt":      false,
			"stop_times.txt": false,
		},
	}

	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}

		name := path.Base(file.Name)

		if _, ok := files.required[name]; ok {
			files.required[name] = true
		}

		if name == "calendar.txt" || name == "calendar_dates.txt" {
			files.hasCalendar = true
		}
	}

	return files
}

// checkRequiredFiles reports a required file missing from the scan.
func checkRequiredFiles(required map[string]bool) error {
	for name, found := range required {
		if !found {
			return fmt.Errorf("missing required GTFS file: %s", name)
		}
	}

	return nil
}
