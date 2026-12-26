package hueapp

import (
	"context"
	"errors"
	"testing"
	"time"
)

type acquireResult struct {
	release func()
	err     error
}

// acquireAsync runs an acquire in a goroutine so a test can assert
// blocking behaviour with timeouts.
func acquireAsync(a *lightArbiter, lightIDs ...string) chan acquireResult {
	result := make(chan acquireResult, 1)

	go func() {
		release, err := a.acquire(context.Background(), lightIDs)
		result <- acquireResult{release: release, err: err}
	}()

	return result
}

func TestLightArbiterAcquireFreeLights(t *testing.T) {
	a := newLightArbiter()

	release, err := a.acquire(context.Background(), []string{"1", "2"})
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}

	release()

	// Once released, the same lights are free again.
	again, err := a.acquire(context.Background(), []string{"1", "2"})
	if err != nil {
		t.Fatalf("acquire after release: %v", err)
	}

	again()
}

func TestLightArbiterBlocksUntilRelease(t *testing.T) {
	a := newLightArbiter()

	release, err := a.acquire(context.Background(), []string{"1"})
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}

	waiting := acquireAsync(a, "1")

	select {
	case res := <-waiting:
		res.release()
		t.Fatal("second acquire succeeded while the light was held")
	case <-time.After(100 * time.Millisecond):
	}

	release()

	select {
	case res := <-waiting:
		if res.err != nil {
			t.Fatalf("second acquire after release: %v", res.err)
		}

		res.release()
	case <-time.After(2 * time.Second):
		t.Fatal("second acquire did not proceed after the release")
	}
}

func TestLightArbiterPartialOverlapBlocks(t *testing.T) {
	a := newLightArbiter()

	release, err := a.acquire(context.Background(), []string{"1", "2"})
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer release()

	// Sharing one held light blocks...
	overlap := acquireAsync(a, "2", "3")

	select {
	case res := <-overlap:
		res.release()
		t.Fatal("overlapping acquire succeeded while light 2 was held")
	case <-time.After(100 * time.Millisecond):
	}

	// ...while a disjoint set is unaffected.
	disjoint := acquireAsync(a, "3")

	select {
	case res := <-disjoint:
		if res.err != nil {
			t.Fatalf("disjoint acquire: %v", res.err)
		}

		res.release()
	case <-time.After(2 * time.Second):
		t.Fatal("disjoint acquire blocked on an unrelated light")
	}
}

func TestLightArbiterAcquireRespectsContextCancellation(t *testing.T) {
	a := newLightArbiter()

	release, err := a.acquire(context.Background(), []string{"1"})
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer release()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := a.acquire(ctx, []string{"1"}); !errors.Is(err, context.Canceled) {
		t.Errorf("acquire error = %v, want context.Canceled", err)
	}
}

func TestLightArbiterReleaseIsTokenScoped(t *testing.T) {
	a := newLightArbiter()

	first, err := a.acquire(context.Background(), []string{"1"})
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}

	first()

	second, err := a.acquire(context.Background(), []string{"1"})
	if err != nil {
		t.Fatalf("second acquire: %v", err)
	}

	// A stale release from the first acquisition must not free the
	// light the second acquisition now holds.
	first()

	waiting := acquireAsync(a, "1")

	select {
	case res := <-waiting:
		res.release()
		t.Fatal("stale release freed the light held by the second acquisition")
	case <-time.After(100 * time.Millisecond):
	}

	second()

	select {
	case res := <-waiting:
		if res.err != nil {
			t.Fatalf("acquire after the second release: %v", res.err)
		}

		res.release()
	case <-time.After(2 * time.Second):
		t.Fatal("acquire did not proceed after the second release")
	}
}
