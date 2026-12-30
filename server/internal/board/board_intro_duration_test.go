package board

import (
	"strings"
	"testing"
	"time"
)

func durPtr(v time.Duration) *time.Duration { return &v }

// resolveCastDurationOK resolves one cast timeline with an intro
// duration override, failing the test on error.
func resolveCastDurationOK(
	t *testing.T,
	catalog *TimelineCatalog,
	order, intro string,
	duration *time.Duration,
) *Timeline {
	t.Helper()

	timeline, err := catalog.ResolveForCast(order, intro, duration)
	if err != nil {
		t.Fatalf("ResolveForCast(%q, %q, %v): %v", order, intro, duration, err)
	}

	return timeline
}

// TestResolveForCastIntroDuration pins the per-alarm intro duration
// override: when set, the resolved intro steps are scaled so the intro
// totals the chosen duration; when unset, the resolved views' default
// durations apply.
func TestResolveForCastIntroDuration(t *testing.T) {
	catalog := DefaultTimelineCatalog()

	// A single-view intro plays exactly the chosen duration, and
	// IntroTotal reflects the override.
	timeline := resolveCastDurationOK(t, catalog, "bus-focus", "weather", durPtr(45*time.Second))

	if len(timeline.Intro) != 1 || timeline.Intro[0].Duration != 45*time.Second {
		t.Fatalf("intro = %+v, want one 45s step", timeline.Intro)
	}

	if timeline.IntroTotal() != 45*time.Second {
		t.Fatalf("IntroTotal = %s, want 45s", timeline.IntroTotal())
	}

	// A multi-view intro shares the duration proportionally: 60s+120s
	// default durations rescaled to 60s total become 20s+40s.
	timeline = resolveCastDurationOK(t, catalog, "", "weather:60s,bus.map:120s", durPtr(60*time.Second))

	if len(timeline.Intro) != 2 ||
		timeline.Intro[0].Duration != 20*time.Second ||
		timeline.Intro[1].Duration != 40*time.Second {
		t.Fatalf("intro = %+v, want [20s 40s]", timeline.Intro)
	}

	if timeline.IntroTotal() != 60*time.Second {
		t.Fatalf("IntroTotal = %s, want 60s", timeline.IntroTotal())
	}

	// Unset keeps the resolved views' default durations.
	timeline = resolveCastDurationOK(t, catalog, "", "weather:60s,bus.map:120s", nil)

	if timeline.IntroTotal() != 180*time.Second {
		t.Fatalf("IntroTotal(no override) = %s, want 180s", timeline.IntroTotal())
	}

	// The override touches only the intro: the loop resolves the same
	// with and without it.
	withOverride := resolveCastDurationOK(t, catalog, "bus-focus", "weather", durPtr(45*time.Second))
	withoutOverride := resolveCastDurationOK(t, catalog, "bus-focus", "weather", nil)

	if len(withOverride.Steps) != len(withoutOverride.Steps) {
		t.Fatalf("loop steps = %d, want %d", len(withOverride.Steps), len(withoutOverride.Steps))
	}

	for i := range withOverride.Steps {
		if withOverride.Steps[i] != withoutOverride.Steps[i] {
			t.Errorf("loop step %d = %+v, want %+v", i, withOverride.Steps[i], withoutOverride.Steps[i])
		}
	}

	// A duration that cannot produce a legal intro fails, so the cast
	// path can adapt instead of casting a broken timeline. Two views
	// scaled to 8s total leave 4s steps, below the 10s refresh floor.
	_, err := catalog.ResolveForCast("", "weather,bus.map", durPtr(8*time.Second))
	if err == nil {
		t.Fatal("ResolveForCast(too-short intro duration) = nil error")
	}

	if !strings.Contains(err.Error(), "board intro duration") {
		t.Errorf("ResolveForCast(too-short intro duration) = %v, want the intro duration named", err)
	}
}
