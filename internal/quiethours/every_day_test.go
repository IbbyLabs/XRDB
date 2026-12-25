package quiethours

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// synctest starts at 2000-01-01 00:00 UTC.
func TestADailyJobRunsEveryDay(t *testing.T) {
	for _, c := range []struct {
		name        string
		every, boot time.Duration
		run         time.Duration
		start       bool
	}{
		{"dataset 24h, boot 04:00", 24 * time.Hour, 4 * time.Hour, 10 * time.Minute, false},
		{"dataset 24h, boot 05:10", 24 * time.Hour, 5*time.Hour + 10*time.Minute, 10 * time.Minute, false},
		{"dataset 24h, boot 12:00", 24 * time.Hour, 12 * time.Hour, 10 * time.Minute, false},
		{"warm 24h, boot 12:00, 10m run", 24 * time.Hour, 12 * time.Hour, 10 * time.Minute, true},
		{"warm 24h, boot 12:00, 3h run", 24 * time.Hour, 12 * time.Hour, 3 * time.Hour, true},
		{"warm 24h, 2h30 run", 24 * time.Hour, 12 * time.Hour, 150 * time.Minute, true},
		{"warm 24h, boot in window 04:55", 24 * time.Hour, 4*time.Hour + 55*time.Minute, 20 * time.Minute, true},
		{"warm 6h, boot 12:00", 6 * time.Hour, 12 * time.Hour, 10 * time.Minute, true},
	} {
		synctest.Test(t, func(t *testing.T) {
			w, _ := Parse("03:00-05:00")
			time.Sleep(c.boot)
			ctx, cancel := context.WithTimeout(context.Background(), 10*24*time.Hour)
			defer cancel()
			var runs []string
			g := Gate{Window: w, Now: func() time.Time { return time.Now().UTC() }}
			g.Every(ctx, c.every, c.start, "x", func() {
				runs = append(runs, time.Now().UTC().Format("02 15:04"))
				time.Sleep(c.run)
			})
			if len(runs) < 9 {
				t.Errorf("%s: only %d runs in 10 days", c.name, len(runs))
			}
		})
	}
}
