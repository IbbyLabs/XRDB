package server

import (
	"testing"
	"time"

	"xrdb_rewrite/internal/compose"
)

func degradedStore(capTTL time.Duration, seed map[string]time.Duration) *ttlStore {
	s := newTTLStore(seed)
	s.setDegradedTTL(capTTL)
	return s
}

// Renders are cached for days. A source held out on rate-limit grounds would
// otherwise freeze its missing badge into a catalogue for that whole window.
func TestDegradedRenderTakesTheShortTTL(t *testing.T) {
	result := &compose.Result{RatingProviders: []string{"tmdb"}, Degraded: true}
	ttls := degradedStore(20*time.Minute, map[string]time.Duration{"tmdb": 72 * time.Hour})

	if got := effectiveTTL(result, ttls, "poster"); got != 20*time.Minute {
		t.Errorf("effectiveTTL = %v, want 20m", got)
	}
}

// The default TTL is the cache's own, reached by returning zero. A degraded
// render has to name a duration instead, or it inherits the long one.
func TestDegradedRenderWithNoProviderTTLStillCapped(t *testing.T) {
	result := &compose.Result{RatingProviders: []string{"tmdb"}, Degraded: true}
	ttls := degradedStore(20*time.Minute, nil)

	if got := effectiveTTL(result, ttls, "poster"); got != 20*time.Minute {
		t.Errorf("effectiveTTL = %v, want 20m", got)
	}
}

func TestWholeRenderKeepsItsNormalTTL(t *testing.T) {
	result := &compose.Result{RatingProviders: []string{"tmdb"}}
	ttls := degradedStore(20*time.Minute, map[string]time.Duration{"tmdb": 72 * time.Hour})

	if got := effectiveTTL(result, ttls, "poster"); got != 72*time.Hour {
		t.Errorf("effectiveTTL = %v, want 72h", got)
	}
}

// A provider TTL below the cap is already short enough.
func TestDegradedRenderKeepsAShorterProviderTTL(t *testing.T) {
	result := &compose.Result{RatingProviders: []string{"mdblist"}, Degraded: true}
	ttls := degradedStore(20*time.Minute, map[string]time.Duration{"mdblist": 5 * time.Minute})

	if got := effectiveTTL(result, ttls, "poster"); got != 5*time.Minute {
		t.Errorf("effectiveTTL = %v, want 5m", got)
	}
}

// Zero turns the cap off, leaving degraded renders on the normal TTL.
func TestDegradedCapOfZeroChangesNothing(t *testing.T) {
	result := &compose.Result{RatingProviders: []string{"tmdb"}, Degraded: true}
	ttls := degradedStore(0, map[string]time.Duration{"tmdb": 72 * time.Hour})

	if got := effectiveTTL(result, ttls, "poster"); got != 72*time.Hour {
		t.Errorf("effectiveTTL = %v, want 72h", got)
	}
}

// A render that drew an expired rating while its source was held out redraws
// once the hold lifts.
func TestStaleRatingsRenderTakesTheDegradedTTL(t *testing.T) {
	result := &compose.Result{RatingProviders: []string{"wikidata"}, StaleRatings: true}
	ttls := degradedStore(20*time.Minute, map[string]time.Duration{"wikidata": 72 * time.Hour})

	if got := effectiveTTL(result, ttls, "poster"); got != 20*time.Minute {
		t.Errorf("effectiveTTL = %v, want 20m", got)
	}
	if got := renderTTL(result, ttls, "poster", 72*time.Hour); got != 20*time.Minute {
		t.Errorf("renderTTL = %v, want 20m", got)
	}
}

func TestFaultedRenderLastsUntilTheSourceIsBack(t *testing.T) {
	ttls := degradedStore(20*time.Minute, map[string]time.Duration{"tmdb": 72 * time.Hour})
	cases := []struct {
		name   string
		result *compose.Result
		want   time.Duration
	}{
		{"retry inside the cap", &compose.Result{RatingProviders: []string{"tmdb"}, Degraded: true, FaultRetryIn: 2 * time.Minute}, 2 * time.Minute},
		{"retry beyond the cap", &compose.Result{RatingProviders: []string{"tmdb"}, Degraded: true, FaultRetryIn: time.Hour}, 20 * time.Minute},
		{"no retry known", &compose.Result{RatingProviders: []string{"tmdb"}, Degraded: true}, 20 * time.Minute},
		{"held by us", &compose.Result{RatingProviders: []string{"tmdb"}, Degraded: true, DegradedByUs: true, FaultRetryIn: 2 * time.Minute}, ttls.heldOutTTL()},
	}
	for _, tc := range cases {
		want := tc.want
		if want == 0 {
			want = 72 * time.Hour
		}
		if got := effectiveTTL(tc.result, ttls, "poster"); got != want {
			t.Errorf("%s: effectiveTTL = %v, want %v", tc.name, got, want)
		}
	}
}

func TestFaultRetryLeavesADisabledCapOff(t *testing.T) {
	result := &compose.Result{RatingProviders: []string{"tmdb"}, Degraded: true, FaultRetryIn: 2 * time.Minute}
	ttls := degradedStore(0, map[string]time.Duration{"tmdb": 72 * time.Hour})
	if got := effectiveTTL(result, ttls, "poster"); got != 72*time.Hour {
		t.Errorf("effectiveTTL = %v, want 72h", got)
	}
}
