package cast

import "testing"

// Closing a connection that never started (Start failed mid-dial, device
// unreachable) must not panic: callers close the application to release
// resources after a failed start, and the original connect error - not a
// nil dereference - is what they need back.
func TestCloseNeverStarted(t *testing.T) {
	c := NewConnection()

	if err := c.Close(); err != nil {
		t.Fatalf("Close() on a never-started connection: %v", err)
	}

	// Idempotent: the channel close runs once.
	if err := c.Close(); err != nil {
		t.Fatalf("second Close(): %v", err)
	}
}
