package board

import (
	"context"
	"errors"
	"log"
	"sync"
)

const videoEncoderFailureThreshold = 2

var (
	// ErrVideoUnavailable reports that video clips cannot be produced (no
	// ffmpeg, or the encoder failed too often); the caller falls back to
	// the frames pipeline.
	ErrVideoUnavailable = errors.New("board video unavailable")

	// ErrVideoEncoding reports that the requested clip is still encoding;
	// the caller falls back to the frames pipeline for this cycle.
	ErrVideoEncoding = errors.New("board video is encoding")
)

// videoEncodeClaim is a cache key already claimed in the video store's
// single-flight set (see StartPreviewVideoRender): the render pipeline
// encodes against the claimed key and reports through the claim's
// completion callback instead of claiming the key itself. release hands
// the key back when no encode ran.
type videoEncodeClaim struct {
	key     string
	done    func(success bool)
	release func()
}

// releaseClaim hands a claim back without encoding: no encode ran, so
// the failure count must not move.
func releaseClaim(claim *videoEncodeClaim) {
	if claim != nil {
		claim.release()
	}
}

// videoStore caches encoded clips and single-flights encodes per cache key,
// with a single global encode lock because the target hardware runs one
// encode at a time.
type videoStore struct {
	encoder StoryboardEncoder

	mu          sync.Mutex
	encoding    map[string]bool
	failures    int
	unavailable bool

	// prewarmGate serialises background prewarm encodes: on the Pi,
	// concurrent encodes contend for CPU, stretch each other out past
	// their slot boundaries, and fail together against the failure
	// threshold. Foreground (cast) encodes are unaffected.
	prewarmGate chan struct{}

	// probeFailedOnce logs the missing-ffmpeg case once instead of on
	// every prewarm tick.
	probeFailedOnce sync.Once
}

func newVideoStore() *videoStore {
	return &videoStore{
		encoding:    map[string]bool{},
		prewarmGate: make(chan struct{}, 1),
	}
}

func (v *videoStore) encoderInstance() (StoryboardEncoder, error) {
	if v.encoder == nil {
		v.encoder = newStoryboardEncoder()
	}

	if v.encoder == nil || v.unavailable {
		return nil, ErrVideoUnavailable
	}

	return v.encoder, nil
}

// claimedEncoder resolves the encode's completion callback: a claim
// whose key matches the clip being encoded is consumed, so the encode
// reports through the callback that reserved the slot. A claim for a
// different key — the calendar's inputs changed while the encode waited
// for the gate — is released and the resolved key claimed fresh.
func (v *videoStore) claimedEncoder(claim *videoEncodeClaim, key string) (func(success bool), error) {
	if claim != nil && claim.key == key {
		return claim.done, nil
	}

	if claim != nil {
		claim.release()
	}

	return v.beginEncode(key)
}

// releaseEncode hands a claimed key back without encoding. Unlike
// beginEncode's success callback, the consecutive-failure count does
// not move: only real encode outcomes count toward the failure
// threshold.
func (v *videoStore) releaseEncode(key string) {
	v.mu.Lock()
	defer v.mu.Unlock()

	delete(v.encoding, key)
}

func (v *videoStore) beginEncode(key string) (func(success bool), error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.unavailable {
		return nil, ErrVideoUnavailable
	}

	if v.encoding[key] {
		return nil, ErrVideoEncoding
	}

	v.encoding[key] = true

	return func(success bool) {
		v.mu.Lock()
		defer v.mu.Unlock()

		delete(v.encoding, key)

		if !success {
			v.failures++
			if v.failures >= videoEncoderFailureThreshold {
				v.unavailable = true
				log.Printf(
					"Calendar: board video disabled after %d encode failures; "+
						"falling back to frames keyframes",
					v.failures,
				)
			}

			return
		}

		// The threshold counts consecutive failures: a healthy encode
		// clears it so one transient failure does not arm a much later
		// disable.
		v.failures = 0
	}, nil
}

// encodeState reports the store's encode state for a key: inFlight is
// true while the key is claimed in the single-flight set, and the
// failure state (consecutive failures, and the disabled latch) explains
// why a clip that is neither cached nor encoding will not appear.
func (v *videoStore) encodeState(key string) (inFlight bool, failures int, unavailable bool) {
	v.mu.Lock()
	defer v.mu.Unlock()

	return v.encoding[key], v.failures, v.unavailable
}

// acquirePrewarmSlot blocks until this background encode may run or the
// context ends.
func (v *videoStore) acquirePrewarmSlot(ctx context.Context) error {
	select {
	case v.prewarmGate <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (v *videoStore) releasePrewarmSlot() {
	<-v.prewarmGate
}
