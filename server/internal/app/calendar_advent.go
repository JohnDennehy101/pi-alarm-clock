package app

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const adventDays = 24

type adventLedger struct {
	Season      string            `json:"season"`
	Assignments map[string]string `json:"assignments"`
	Used        []string          `json:"used"`
}

type DayContent struct {
	Title   string
	Message string
	Image   image.Image
}

// adventActive reports whether "now" is inside the advent season: the
// configured inclusive date range, defaulting to December 1-24.
func (s *CalendarService) adventActive(now time.Time) bool {
	if _, err := s.resolve(); err != nil {
		log.Printf("Calendar: resolving config for advent season: %v", err)
	}

	s.mu.Lock()
	config := s.config
	s.mu.Unlock()

	if config != nil && len(config.Advent.Active) == 2 {
		today := now.Format("2006-01-02")

		return today >= config.Advent.Active[0] && today <= config.Advent.Active[1]
	}

	return now.Month() == time.December && now.Day() <= adventDays
}

func (s *CalendarService) DayContent(ctx context.Context, now time.Time) (*DayContent, error) {
	if !s.adventActive(now) {
		return nil, nil
	}

	resolved, err := s.resolve()
	if err != nil {
		return nil, err
	}

	date := now.Format("2006-01-02")

	if pinned, ok := resolved.Entries[date]; ok {
		return s.contentFor(now, pinned)
	}

	assignment, err := s.assignAdventImage(resolved.AdventDir, date)
	if err != nil {
		return nil, err
	}

	return s.contentFor(now, calendarEntryConfig{Image: assignment})
}

func (s *CalendarService) contentFor(
	now time.Time,
	entry calendarEntryConfig,
) (*DayContent, error) {
	if entry.Image == "" {
		return &DayContent{Title: ordinalDay(now), Message: entry.Message}, nil
	}

	img, err := s.normalisedImage(entry.Image)
	if err != nil {
		return nil, err
	}

	return &DayContent{
		Title:   ordinalDay(now),
		Message: entry.Message,
		Image:   img,
	}, nil
}

func ordinalDay(now time.Time) string {
	day := now.Day()

	suffix := "th"
	switch {
	case day%10 == 1 && day != 11:
		suffix = "st"
	case day%10 == 2 && day != 12:
		suffix = "nd"
	case day%10 == 3 && day != 13:
		suffix = "rd"
	}

	return fmt.Sprintf("December %d%s", day, suffix)
}

func (s *CalendarService) assignAdventImage(dir, date string) (string, error) {
	s.ledgerMu.Lock()
	defer s.ledgerMu.Unlock()

	seasonKey := date[:4]

	if err := s.loadLedgerLocked(seasonKey); err != nil {
		return "", err
	}

	if assigned, ok := s.ledger.Assignments[date]; ok {
		return assigned, nil
	}

	candidates, err := s.adventCandidates(dir)
	if err != nil {
		return "", err
	}

	used := map[string]bool{}
	for _, name := range s.ledger.Used {
		used[name] = true
	}

	available := make([]string, 0, len(candidates))
	for _, name := range candidates {
		if !used[name] {
			available = append(available, name)
		}
	}

	var chosen string
	switch {
	case len(available) > 0:
		chosen = available[int(sumHash(seasonKey+date))%len(available)]
	case len(candidates) > 0:
		log.Printf(
			"Calendar: advent image pool exhausted for season %s; reusing an image",
			seasonKey,
		)
		chosen = candidates[int(sumHash(date))%len(candidates)]
	default:
		return "", fmt.Errorf("no advent images found in %s", dir)
	}

	if s.ledger.Assignments == nil {
		s.ledger.Assignments = map[string]string{}
	}

	s.ledger.Assignments[date] = chosen
	s.ledger.Used = append(s.ledger.Used, chosen)

	if err := s.saveLedgerLocked(); err != nil {
		return "", err
	}

	return chosen, nil
}

func (s *CalendarService) loadLedgerLocked(seasonKey string) error {
	if s.ledger != nil && s.ledger.Season == seasonKey {
		return nil
	}

	path := filepath.Join(s.adventDir, seasonKey+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}

		s.ledger = &adventLedger{
			Season:      seasonKey,
			Assignments: map[string]string{},
		}

		return nil
	}

	var ledger adventLedger
	if err := json.Unmarshal(data, &ledger); err != nil {
		return fmt.Errorf("reading advent ledger for %s: %w", seasonKey, err)
	}

	s.ledger = &ledger

	return nil
}

func (s *CalendarService) saveLedgerLocked() error {
	if err := os.MkdirAll(s.adventDir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(s.adventDir, s.ledger.Season+".json")

	data, err := json.MarshalIndent(s.ledger, "", "  ")
	if err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}

	return os.Rename(tmp, path)
}

func sumHash(value string) uint64 {
	var sum uint64

	for i := 0; i < len(value); i++ {
		sum = sum*31 + uint64(value[i])
	}

	return sum
}

func (s *CalendarService) adventCandidates(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("advent image dir %s does not exist", dir)
		}

		return nil, err
	}

	names := make([]string, 0, len(entries))

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext == ".jpg" || ext == ".jpeg" {
			names = append(names, entry.Name())
		}
	}

	if len(names) == 0 {
		return nil, fmt.Errorf("no jpeg advent images in %s", dir)
	}

	return names, nil
}