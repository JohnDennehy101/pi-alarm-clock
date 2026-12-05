package hue

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBridgeCallRetriesOnce(t *testing.T) {
	client := &Client{}

	var calls int32

	err := client.bridgeCall(context.Background(), func() error {
		if atomic.AddInt32(&calls, 1) == 1 {
			return errors.New("bridge busy")
		}

		return nil
	})
	if err != nil {
		t.Fatalf("bridgeCall: %v", err)
	}

	if calls != 2 {
		t.Fatalf("calls = %d, want 2 (one failure, one retry)", calls)
	}
}

func TestBridgeCallGivesUpAfterRetry(t *testing.T) {
	client := &Client{}

	var calls int32

	err := client.bridgeCall(context.Background(), func() error {
		atomic.AddInt32(&calls, 1)

		return errors.New("bridge unreachable")
	})
	if err == nil {
		t.Fatal("bridgeCall: expected an error after the retry")
	}

	if calls != 2 {
		t.Fatalf("calls = %d, want exactly 2 attempts", calls)
	}
}

func TestBridgeCallSkipsRetryWhenContextCancelled(t *testing.T) {
	client := &Client{}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var calls int32

	_ = client.bridgeCall(ctx, func() error {
		atomic.AddInt32(&calls, 1)

		return errors.New("bridge busy")
	})

	if calls != 1 {
		t.Fatalf("calls = %d, want 1 (no retry after cancellation)", calls)
	}
}

func TestBridgeCallSerialisesConcurrentRequests(t *testing.T) {
	client := &Client{}

	var (
		mu       sync.Mutex
		inFlight int
		maxSeen  int
	)

	var wg sync.WaitGroup

	for range 5 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_ = client.bridgeCall(context.Background(), func() error {
				mu.Lock()
				inFlight++
				if inFlight > maxSeen {
					maxSeen = inFlight
				}
				mu.Unlock()

				time.Sleep(10 * time.Millisecond)

				mu.Lock()
				inFlight--
				mu.Unlock()

				return nil
			})
		}()
	}

	wg.Wait()

	if maxSeen != 1 {
		t.Fatalf("max concurrent bridge requests = %d, want 1", maxSeen)
	}
}
