package config

import "testing"

func TestRatingsBackfillQueueDefaultsAndTakesTheSetting(t *testing.T) {
	if got := ratingsBackfillQueueFromEnv(); got != defaultRatingsBackfillQueue {
		t.Errorf("default = %d, want %d", got, defaultRatingsBackfillQueue)
	}
	for raw, want := range map[string]int{"64": 64, "0": 0, " 12 ": 12, "-1": defaultRatingsBackfillQueue, "lots": defaultRatingsBackfillQueue} {
		t.Setenv("XRDB_RATINGS_BACKFILL_QUEUE", raw)
		if got := ratingsBackfillQueueFromEnv(); got != want {
			t.Errorf("%q gave %d, want %d", raw, got, want)
		}
	}
}
