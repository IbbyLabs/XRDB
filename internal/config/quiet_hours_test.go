package config

import "testing"

func TestQuietHoursAreReadFromTheEnvironment(t *testing.T) {
	for _, tc := range []struct {
		raw      string
		want     string
		rejected bool
	}{
		{"", "off", false},
		{"02:00-05:00", "02:00-05:00", false},
		{"23:00-02:00", "23:00-02:00", false},
		{"2am-5am", "off", true},
		{"02:00-02:00", "off", true},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			t.Setenv("XRDB_QUIET_HOURS", tc.raw)
			cfg := Load()
			if got := cfg.QuietHours.String(); got != tc.want {
				t.Errorf("XRDB_QUIET_HOURS=%q gave %q, want %q", tc.raw, got, tc.want)
			}
			if (cfg.QuietHoursErr != nil) != tc.rejected {
				t.Errorf("XRDB_QUIET_HOURS=%q: error %v, want rejected=%v", tc.raw, cfg.QuietHoursErr, tc.rejected)
			}
			if tc.rejected && cfg.QuietHoursRaw != tc.raw {
				t.Errorf("the rejected value is kept as %q, want %q", cfg.QuietHoursRaw, tc.raw)
			}
		})
	}
}
