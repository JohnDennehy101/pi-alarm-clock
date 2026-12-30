package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
)

func loadBusTimetable(
	ctx context.Context,
	dataDir string,
	focusStopNumber string,
) (*bus.Timetable, error) {
	datasetManager := bus.NewDatasetManager(
		filepath.Join(dataDir, "bus"),
	)

	datasetPath, err := datasetManager.Ensure(ctx)
	if err != nil && datasetPath == "" {
		return nil, fmt.Errorf("ensuring bus dataset: %w", err)
	}

	if err != nil {
		log.Printf("Bus timetable refresh failed; using cached dataset: %v", err)
	}

	location, err := time.LoadLocation("Europe/Dublin")
	if err != nil {
		return nil, fmt.Errorf("loading Dublin timezone: %w", err)
	}

	timetable, err := bus.OpenTimetable(
		string(datasetPath),
		filepath.Join(dataDir, "bus", "timetable.cache"),
		location,
		bus.StopNumber(focusStopNumber),
	)
	if err != nil {
		return nil, fmt.Errorf("loading bus timetable: %w", err)
	}

	return timetable, nil
}
