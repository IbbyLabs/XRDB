package imageconfig

import (
	"encoding/json"
	"testing"
)

func TestWatchedBarSettingsParse(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		color string
		scale int
	}{
		{`{}`, "", 0},
		{`{"watchedBarColor":"#E50914","watchedBarScale":150}`, "#E50914", 150},
		{`{"watchedBarColor":"red","watchedBarScale":1}`, "", 25},
		{`{"watchedBarColor":"","watchedBarScale":9999}`, "", 400},
	} {
		cfg := Parse(json.RawMessage(tc.raw))
		if cfg.WatchedBarColor != tc.color || cfg.WatchedBarScale != tc.scale {
			t.Errorf("%s parsed as %q and %d, want %q and %d", tc.raw, cfg.WatchedBarColor, cfg.WatchedBarScale, tc.color, tc.scale)
		}
	}
}
