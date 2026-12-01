package server

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

func sharedLimiter(t *testing.T, capacity, percent int) *concurrencyLimiter {
	t.Helper()
	l := newConcurrencyLimiter(capacity)
	l.setBulkShare(percent, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	if l.share == nil {
		t.Fatalf("no share set for %d%% of %d", percent, capacity)
	}
	return l
}

func TestBulkShareSizing(t *testing.T) {
	cases := []struct {
		capacity int64
		percent  int
		want     int64
		off      bool
	}{
		{256, 25, 64, false},
		{32, 25, 8, false},
		{2, 25, 1, false},
		{256, 100, 0, true},
		{256, 0, 0, true},
		{0, 25, 0, true},
	}
	for _, c := range cases {
		s := newBulkShare(c.capacity, c.percent, nil)
		if c.off {
			if s != nil {
				t.Errorf("%d%% of %d: want no share, got %d", c.percent, c.capacity, s.share)
			}
			continue
		}
		if s == nil || s.share != c.want {
			t.Errorf("%d%% of %d: want %d", c.percent, c.capacity, c.want)
		}
	}
}

// A key alone on the box is still held at its share, and another key is not.
func TestALoneBulkKeyIsHeldAtItsShare(t *testing.T) {
	l := sharedLimiter(t, 16, 25) // share 4
	ctx := context.Background()
	for i := range 4 {
		if !l.acquireBulkFor(ctx, time.Second, 1, "profile:a") {
			t.Fatalf("render %d within a's share was refused", i+1)
		}
	}
	start := time.Now()
	if l.acquireBulkFor(ctx, 300*time.Millisecond, 1, "profile:a") {
		t.Fatal("a lone key was admitted past its share with 12 units free")
	}
	if e := time.Since(start); e < 250*time.Millisecond {
		t.Fatalf("a was turned away after %v, before the bulk bound", e)
	}
	if held, _ := l.share.snapshot("profile:a"); held != 4 {
		t.Fatalf("a holds %d, want its share of 4", held)
	}
	if l.share.heldEvents.Load() == 0 {
		t.Fatal("a was never reported held")
	}
	begin := time.Now()
	if !l.acquireBulkFor(ctx, time.Second, 1, "profile:b") {
		t.Fatal("another key was refused while a was held")
	}
	if time.Since(begin) > 30*time.Millisecond {
		t.Fatalf("another key waited %v", time.Since(begin))
	}
}

// A key with nothing in flight gets one render through even when that render
// costs more than the share.
func TestAKeyWithNothingInFlightAlwaysGetsOneRender(t *testing.T) {
	l := sharedLimiter(t, 8, 25) // share 2
	ctx := context.Background()
	if !l.acquireBulkFor(ctx, time.Second, 6, "profile:a") {
		t.Fatal("a render heavier than the share was shut out")
	}
	if l.acquireBulkFor(ctx, 200*time.Millisecond, 1, "profile:a") {
		t.Fatal("a second render was admitted past the share")
	}
	l.releaseFor("profile:a", 6)
	if !l.acquireBulkFor(ctx, time.Second, 1, "profile:a") {
		t.Fatal("a was refused after its render finished")
	}
}

// A render past its share waits for one of its own key's renders to finish
// rather than being turned away.
func TestAKeyPastItsShareWaitsForItsOwnSlot(t *testing.T) {
	l := sharedLimiter(t, 8, 25) // share 2
	ctx := context.Background()
	for range 2 {
		if !l.acquireBulkFor(ctx, time.Second, 1, "profile:a") {
			t.Fatal("could not fill a's share")
		}
	}
	aDone := make(chan bool, 1)
	go func() { aDone <- l.acquireBulkFor(ctx, 3*time.Second, 1, "profile:a") }()
	select {
	case <-aDone:
		t.Fatal("a's render stopped waiting before any of its slots freed")
	case <-time.After(300 * time.Millisecond):
	}
	if _, w := l.share.snapshot("profile:a"); w != 1 {
		t.Fatalf("a has %d waiters, want 1", w)
	}
	l.releaseFor("profile:a", 1)
	select {
	case ok := <-aDone:
		if !ok {
			t.Fatal("a was turned away instead of taking its own freed slot")
		}
	case <-time.After(time.Second):
		t.Fatal("a never took its own freed slot")
	}
}

// A keyed sweep still stands aside for a queued interactive caller.
func TestAKeyedBulkCallerStandsAsideForInteractive(t *testing.T) {
	l := sharedLimiter(t, 3, 50)
	if !l.acquire(context.Background(), 2) {
		t.Fatal("could not take two units")
	}
	go l.acquireWithin(context.Background(), 3*time.Second, 2)
	time.Sleep(100 * time.Millisecond)
	if l.acquireBulkFor(context.Background(), 400*time.Millisecond, 1, "profile:a") {
		t.Fatal("a keyed sweep took the free unit while an interactive caller was queued")
	}
}

// Cancelled waiters leave no waiter, no in-flight weight and no held budget.
func TestCancelledBulkWaitersLeaveNothingBehind(t *testing.T) {
	l := sharedLimiter(t, 8, 25)
	ctx := context.Background()
	for range 2 {
		if !l.acquireBulkFor(ctx, time.Second, 1, "profile:a") {
			t.Fatal("could not fill a's share")
		}
	}
	if !l.acquire(ctx, 6) {
		t.Fatal("could not fill the budget")
	}
	waitCtx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	results := make(chan bool, 40)
	for i := range 40 {
		key := "profile:a"
		if i%2 == 1 {
			key = "ip:203.0.113." + string(rune('1'+i%5))
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- l.acquireBulkFor(waitCtx, 0, 1, key)
		}()
	}
	time.Sleep(150 * time.Millisecond)
	cancel()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("waiters did not return after their context was cancelled")
	}
	close(results)
	for ok := range results {
		if ok {
			t.Fatal("a waiter was admitted with the budget full")
		}
	}
	for range 2 {
		l.releaseFor("profile:a", 1)
	}
	l.release(6)
	l.share.mu.Lock()
	leftover := len(l.share.waiting) + len(l.share.inFlight) + len(l.share.renders)
	l.share.mu.Unlock()
	if leftover != 0 {
		t.Fatalf("share state left behind: %d", leftover)
	}
	if held, _ := l.occupancy(); held != 0 {
		t.Fatalf("budget still holds %d", held)
	}
	if !l.sem.TryAcquire(8) {
		t.Fatal("the full budget is not free again")
	}
}

// The held line is written once per key per window, with the key and counts.
func TestTheHeldLineIsRateLimited(t *testing.T) {
	var buf bytes.Buffer
	s := newBulkShare(8, 25, slog.New(slog.NewJSONHandler(&buf, nil)))
	now := time.Unix(0, 0)
	s.now = func() time.Time { return now }
	l := newConcurrencyLimiter(8)
	l.share = s
	l.acquireBulkFor(context.Background(), time.Second, 2, "profile:a")
	for range 50 {
		if s.tryTake(l, "profile:a", 1) {
			t.Fatal("a admitted past its share")
		}
	}
	if got := strings.Count(buf.String(), "Held a bulk caller"); got != 1 {
		t.Fatalf("got %d held lines in one window, want 1", got)
	}
	for _, want := range []string{`"config":"profile:a"`, `"in_flight_weight":2`, `"in_flight_renders":1`, `"share_weight":2`} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("held line lacks %s: %s", want, buf.String())
		}
	}
	now = now.Add(bulkShareLogEvery)
	s.tryTake(l, "profile:a", 1)
	if got := strings.Count(buf.String(), "Held a bulk caller"); got != 2 {
		t.Fatalf("got %d held lines after the window, want 2", got)
	}
}

// An empty key and an unset share both take the unkeyed path.
func TestUnkeyedBulkKeepsTheOldPath(t *testing.T) {
	l := sharedLimiter(t, 4, 25)
	if !l.acquireBulkFor(context.Background(), time.Second, 1, "") {
		t.Fatal("unkeyed bulk refused")
	}
	if held, _ := l.share.snapshot(""); held != 0 {
		t.Fatal("an empty key was counted")
	}
	l.releaseFor("", 1)
	if held, _ := l.occupancy(); held != 0 {
		t.Fatalf("budget holds %d", held)
	}
	plain := newConcurrencyLimiter(4)
	plain.setBulkShare(100, nil)
	if plain.share != nil {
		t.Fatal("100% set a share")
	}
	if !plain.acquireBulkFor(context.Background(), time.Second, 1, "profile:a") {
		t.Fatal("bulk refused with no share")
	}
	plain.releaseFor("profile:a", 1)
	var nilLimiter *concurrencyLimiter
	nilLimiter.setBulkShare(25, nil)
	if !nilLimiter.acquireBulkFor(context.Background(), time.Second, 1, "profile:a") {
		t.Fatal("a nil limiter refused")
	}
	nilLimiter.releaseFor("profile:a", 1)
}
