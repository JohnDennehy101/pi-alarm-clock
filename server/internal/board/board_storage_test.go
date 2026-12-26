package board

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestPruneOldBoardClips verifies that stale board video clips are
// pruned from the boards directory.
func TestPruneOldBoardClips(t *testing.T) {
	boardsRoot := t.TempDir()
	videoDir := filepath.Join(boardsRoot, "videos")

	if err := os.MkdirAll(videoDir, 0o755); err != nil {
		t.Fatalf("video dir: %v", err)
	}

	stale := filepath.Join(videoDir, "2026-12-13-070000-calendar.reveal-old.mp4")
	fresh := filepath.Join(videoDir, "2026-12-14-070000-calendar.reveal-new.mp4")

	for _, path := range []string{stale, fresh} {
		if err := os.WriteFile(path, []byte("clip"), 0o644); err != nil {
			t.Fatalf("writing clip: %v", err)
		}
	}

	old := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatalf("aging clip: %v", err)
	}

	pruneOldBoardClips(boardsRoot)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("stale clip survived pruning")
	}

	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("fresh clip pruned: %v", err)
	}
}
