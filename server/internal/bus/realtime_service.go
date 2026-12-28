package bus

import (
	"context"
	"sync"
	"time"
)

const realtimeSnapshotMaxAge = time.Minute

// RealtimeService caches realtime updates with a short TTL and enriches
// scheduled departures with expected times. A nil client means the
// service is disabled and all methods become no-ops.
type RealtimeService struct {
	mu      sync.Mutex
	client  *RealtimeClient
	updates map[string]map[string]time.Time
	fetched time.Time
}

// NewRealtimeService builds the realtime snapshot/enrichment adapter
// around a RealtimeClient. A nil client produces a disabled service.
func NewRealtimeService(client *RealtimeClient) *RealtimeService {
	return &RealtimeService{client: client}
}

// Enabled reports whether the service has a client configured.
func (s *RealtimeService) Enabled() bool {
	return s != nil && s.client != nil
}

// Updates returns a copy of the cached realtime updates, indexed by
// stop ID then trip ID. Returns nil when disabled or empty.
func (s *RealtimeService) Updates() map[string]map[string]time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.Enabled() || len(s.updates) == 0 {
		return nil
	}

	updates := make(map[string]map[string]time.Time, len(s.updates))
	for stopID, byTrip := range s.updates {
		stop := make(map[string]time.Time, len(byTrip))
		for tripID, expected := range byTrip {
			stop[tripID] = expected
		}

		updates[stopID] = stop
	}

	return updates
}

// Refresh fetches the latest realtime updates if the cache is stale.
// No-op when disabled or the stop number is empty.
func (s *RealtimeService) Refresh(ctx context.Context, stopNumber StopNumber) error {
	if !s.Enabled() || stopNumber == "" {
		return nil
	}

	s.mu.Lock()
	if !s.fetched.IsZero() && time.Since(s.fetched) < realtimeSnapshotMaxAge {
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()

	updates, err := s.client.Fetch(ctx)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.updates = indexRealtimeUpdates(updates)
	s.fetched = time.Now()

	return nil
}

// Enrich returns a copy of scheduled departures with expected times
// and realtime flags applied from the cached updates.
func (s *RealtimeService) Enrich(scheduled []Departure) []Departure {
	enriched := append([]Departure(nil), scheduled...)

	if !s.Enabled() {
		return enriched
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range enriched {
		stop, ok := s.updates[enriched[i].StopID]
		if !ok {
			continue
		}

		expected, ok := stop[enriched[i].TripID]
		if !ok || expected.IsZero() {
			continue
		}

		enriched[i].ExpectedTime = expected
		enriched[i].IsRealtime = true
	}

	return enriched
}

func indexRealtimeUpdates(
	updates []RealtimeUpdate,
) map[string]map[string]time.Time {
	byStop := make(map[string]map[string]time.Time)

	for _, update := range updates {
		stopID := string(update.StopID)

		stop, ok := byStop[stopID]
		if !ok {
			stop = make(map[string]time.Time)
			byStop[stopID] = stop
		}

		stop[string(update.TripID)] = update.Time
	}

	return byStop
}
