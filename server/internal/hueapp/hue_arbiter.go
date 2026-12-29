package hueapp

import (
	"context"
	"sync"
)

// lightArbiter coordinates ownership of Hue lights between the wake-up
// ramp and the festive ceremony so the two never write the same light
// at the same time. A holder acquires its lights before writing and
// releases them after; a contender blocks until the holder releases,
// which is what lets the ceremony take a light over mid-ramp and the
// ramp resume where it paused once the ceremony ends.
type lightArbiter struct {
	mu      sync.Mutex
	owners  map[string]uint64
	nextID  uint64
	changed chan struct{}
}

func newLightArbiter() *lightArbiter {
	return &lightArbiter{
		owners:  make(map[string]uint64),
		changed: make(chan struct{}),
	}
}

// acquire takes ownership of every listed light, blocking while any of
// them is held by another owner, and answers a release func that frees
// exactly this acquisition. The context bounds the wait: a cancelled
// context gives up instead of holding a goroutine forever.
func (a *lightArbiter) acquire(
	ctx context.Context,
	lightIDs []string,
) (func(), error) {
	for {
		token, changed, acquired := a.tryAcquire(lightIDs)
		if acquired {
			return func() { a.release(lightIDs, token) }, nil
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-changed:
		}
	}
}

// tryAcquire makes one locked attempt at taking every listed light.
// When any light is held it answers the current changed channel so the
// caller can wait for the next release; when all are free it records
// the new token as the owner of every light and answers it. The
// changed channel is only meaningful when acquired is false.
func (a *lightArbiter) tryAcquire(
	lightIDs []string,
) (token uint64, changed chan struct{}, acquired bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for _, id := range lightIDs {
		if _, held := a.owners[id]; held {
			return 0, a.changed, false
		}
	}

	a.nextID++
	token = a.nextID

	for _, id := range lightIDs {
		a.owners[id] = token
	}

	return token, nil, true
}

// release frees the lights this acquisition holds. Lights now held by a
// different acquisition are left alone, so a stale release cannot free
// a light that changed hands.
func (a *lightArbiter) release(lightIDs []string, token uint64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	released := false

	for _, id := range lightIDs {
		if a.owners[id] == token {
			delete(a.owners, id)
			released = true
		}
	}

	if released {
		close(a.changed)
		a.changed = make(chan struct{})
	}
}
