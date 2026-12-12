package quiethours

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"
)

func TestParseAcceptsWindowsIncludingOnesThatWrapMidnight(t *testing.T) {
	for raw, want := range map[string]string{
		"02:00-05:00":     "02:00-05:00",
		"23:00-02:00":     "23:00-02:00",
		" 00:00 - 23:59 ": "00:00-23:59",
	} {
		w, err := Parse(raw)
		if err != nil {
			t.Fatalf("%q: %v", raw, err)
		}
		if !w.IsSet() || w.String() != want {
			t.Errorf("%q parsed as %q, want %q", raw, w.String(), want)
		}
	}
}

func TestParseTreatsEmptyAsUnset(t *testing.T) {
	for _, raw := range []string{"", "   "} {
		w, err := Parse(raw)
		if err != nil || w.IsSet() {
			t.Errorf("%q: set=%v err=%v, want unset and no error", raw, w.IsSet(), err)
		}
		if w.String() != "off" {
			t.Errorf("%q: String = %q, want off", raw, w.String())
		}
	}
}

func TestParseRejectsMalformedWindows(t *testing.T) {
	for _, raw := range []string{
		"02:00", "2:00-05:00", "02:00-5:00", "24:00-05:00", "02:60-05:00",
		"02:00-02:00", "ab:cd-05:00", "+1:00-05:00", "02:00-05:00-06:00", "0200-0500",
	} {
		w, err := Parse(raw)
		if err == nil {
			t.Errorf("%q was accepted", raw)
		}
		if w.IsSet() {
			t.Errorf("%q left a set window", raw)
		}
	}
}

func at(t *testing.T, loc *time.Location, s string) time.Time {
	t.Helper()
	v, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestContainsHandlesPlainAndWrappedWindows(t *testing.T) {
	plain, _ := Parse("02:00-05:00")
	wrapped, _ := Parse("23:00-02:00")
	cases := []struct {
		w    Window
		when string
		want bool
	}{
		{plain, "2026-12-12 01:59", false},
		{plain, "2026-12-12 02:00", true},
		{plain, "2026-12-12 04:59", true},
		{plain, "2026-12-12 05:00", false},
		{wrapped, "2026-12-12 22:59", false},
		{wrapped, "2026-12-12 23:00", true},
		{wrapped, "2026-12-13 01:59", true},
		{wrapped, "2026-12-13 02:00", false},
		{Window{}, "2026-12-12 12:00", true},
	}
	for _, c := range cases {
		if got := c.w.Contains(at(t, time.UTC, c.when)); got != c.want {
			t.Errorf("%s at %s: Contains = %v, want %v", c.w, c.when, got, c.want)
		}
	}
}

func TestNextStartIncludingWrapAroundAndDaylightSaving(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Skipf("no Europe/London zone: %v", err)
	}
	plain, _ := Parse("02:00-05:00")
	wrapped, _ := Parse("23:00-02:00")
	cases := []struct {
		name string
		w    Window
		from string
		want string
	}{
		{"later today", plain, "2026-12-12 01:00", "2026-12-12 02:00"},
		{"exactly at start", plain, "2026-12-12 02:00", "2026-12-12 02:00"},
		{"tomorrow after the end", plain, "2026-12-12 06:00", "2026-12-13 02:00"},
		{"wrapped later today", wrapped, "2026-12-12 12:00", "2026-12-12 23:00"},
		{"wrapped after its end", wrapped, "2026-12-13 02:30", "2026-12-13 23:00"},
		{"year end", wrapped, "2026-12-31 23:30", "2027-01-01 23:00"},
		// Clocks go forward at 01:00 GMT on 29 March 2026 and back at 02:00 BST on 25 October.
		{"over spring forward", plain, "2026-03-28 12:00", "2026-03-29 02:00"},
		{"over fall back", plain, "2026-10-24 12:00", "2026-10-25 02:00"},
	}
	for _, c := range cases {
		from := at(t, london, c.from)
		want := at(t, london, c.want)
		got := c.w.NextStart(from)
		if !got.Equal(want) {
			t.Errorf("%s: NextStart(%s) = %s, want %s", c.name, from, got, want)
		}
		if got.Hour() != want.Hour() || got.Minute() != want.Minute() {
			t.Errorf("%s: wall clock %s, want %s", c.name, got.Format("15:04"), want.Format("15:04"))
		}
	}
	// 12:00 GMT to 02:00 BST the next day is 13 hours, not 14.
	got := plain.NextStart(at(t, london, "2026-03-28 12:00")).Sub(at(t, london, "2026-03-28 12:00"))
	if got != 13*time.Hour {
		t.Errorf("wait over spring forward = %s, want 13h", got)
	}
}

// fakeClock records the waits a Gate asks for and releases them by hand.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	waits  []time.Duration
	timers []chan time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	c.waits = append(c.waits, d)
	c.timers = append(c.timers, ch)
	return ch
}

func (c *fakeClock) fire() {
	c.mu.Lock()
	ch := c.timers[len(c.timers)-1]
	c.mu.Unlock()
	ch <- time.Time{}
}

func (c *fakeClock) pending() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.timers)
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestADueJobOutsideTheWindowWaitsForTheWindowStart(t *testing.T) {
	w, _ := Parse("02:00-05:00")
	clock := &fakeClock{now: at(t, time.UTC, "2026-12-12 12:00")}
	tick := make(chan time.Time, 1)
	g := Gate{Window: w, Logger: quiet(), Now: clock.Now, After: clock.After,
		NewTicker: func(time.Duration) (<-chan time.Time, func()) { return tick, func() {} }}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	runs := 0
	done := make(chan struct{})
	go func() {
		defer close(done)
		g.Every(ctx, time.Hour, false, "test job", func() { mu.Lock(); runs++; mu.Unlock() })
	}()
	count := func() int { mu.Lock(); defer mu.Unlock(); return runs }

	tick <- time.Time{}
	waitFor(t, "the hold", func() bool { return clock.pending() == 1 })
	if clock.waits[0] != 14*time.Hour {
		t.Errorf("held for %s, want 14h until 02:00", clock.waits[0])
	}
	time.Sleep(20 * time.Millisecond)
	if count() != 0 {
		t.Fatal("the job ran outside the window")
	}
	// A second tick during the hold must not start a second run after it.
	tick <- time.Time{}
	clock.fire()
	waitFor(t, "the run at window start", func() bool { return count() == 1 })
	time.Sleep(20 * time.Millisecond)
	if count() != 1 {
		t.Errorf("runs = %d after one held tick, want 1", count())
	}

	// Inside the window a tick runs straight away.
	clock.mu.Lock()
	clock.now = at(t, time.UTC, "2026-12-13 03:00")
	clock.mu.Unlock()
	tick <- time.Time{}
	waitFor(t, "the run inside the window", func() bool { return count() == 2 })
	if clock.pending() != 1 {
		t.Error("a tick inside the window was held")
	}
	cancel()
	<-done
}

func TestAStartRunOutsideTheWindowIsHeldNotSkipped(t *testing.T) {
	w, _ := Parse("23:00-02:00")
	clock := &fakeClock{now: at(t, time.UTC, "2026-12-12 22:30")}
	tickerMade := make(chan struct{})
	g := Gate{Window: w, Logger: quiet(), Now: clock.Now, After: clock.After,
		NewTicker: func(time.Duration) (<-chan time.Time, func()) {
			close(tickerMade)
			return make(chan time.Time), func() {}
		}}
	ctx, cancel := context.WithCancel(context.Background())
	ran := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		g.Every(ctx, time.Hour, true, "test job", func() { close(ran) })
	}()
	waitFor(t, "the hold", func() bool { return clock.pending() == 1 })
	if clock.waits[0] != 30*time.Minute {
		t.Errorf("held for %s, want 30m", clock.waits[0])
	}
	select {
	case <-ran:
		t.Fatal("the start run went ahead outside the window")
	case <-time.After(20 * time.Millisecond):
	}
	clock.fire()
	<-ran
	<-tickerMade
	cancel()
	<-done
}

func TestAnUnsetWindowKeepsTheUsualTiming(t *testing.T) {
	clock := &fakeClock{now: at(t, time.UTC, "2026-12-12 12:00")}
	tick := make(chan time.Time)
	var order []string
	var mu sync.Mutex
	note := func(s string) { mu.Lock(); order = append(order, s); mu.Unlock() }
	g := Gate{Logger: quiet(), Now: clock.Now, After: clock.After,
		NewTicker: func(d time.Duration) (<-chan time.Time, func()) {
			if d != 6*time.Hour {
				t.Errorf("ticker interval %s, want 6h", d)
			}
			note("ticker")
			return tick, func() {}
		}}
	ctx, cancel := context.WithCancel(context.Background())
	runs := make(chan struct{}, 4)
	done := make(chan struct{})
	go func() {
		defer close(done)
		g.Every(ctx, 6*time.Hour, true, "test job", func() { note("run"); runs <- struct{}{} })
	}()
	<-runs
	tick <- time.Time{}
	<-runs
	tick <- time.Time{}
	<-runs
	cancel()
	<-done
	if clock.pending() != 0 {
		t.Errorf("an unset window asked the clock to wait %d times", clock.pending())
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"run", "ticker", "run", "run"}
	if len(order) != len(want) {
		t.Fatalf("order %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order %v, want %v", order, want)
		}
	}
}

func TestWaitGivesUpWhenTheContextEnds(t *testing.T) {
	w, _ := Parse("02:00-05:00")
	clock := &fakeClock{now: at(t, time.UTC, "2026-12-12 12:00")}
	g := Gate{Window: w, Logger: quiet(), Now: clock.Now, After: clock.After}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if waited, ok := g.Wait(ctx, "test job"); !waited || ok {
		t.Errorf("Wait = (%v, %v), want (true, false)", waited, ok)
	}
}
