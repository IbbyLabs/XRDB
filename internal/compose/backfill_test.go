package compose

import (
	"bytes"
	"context"
	"fmt"
	"image/color"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/provider"
)

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func testLogger() (*slog.Logger, *lockedBuffer) {
	buf := &lockedBuffer{}
	return slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})), buf
}

func heldItem(key string) backfillItem {
	return backfillItem{
		key:  key,
		ctx:  context.Background(),
		prov: &provider.StubProvider{ProviderName: "anilist"},
		req:  Request{ContentType: "series", MediaID: key},
	}
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestABackfillTitleIsQueuedOnceWhilePending(t *testing.T) {
	logger, _ := testLogger()
	b := newRatingsBackfill(4, func(context.Context, backfillItem) error { return nil }, logger)

	if got := b.enqueue(heldItem("anilist|series|1")); got != backfillQueued {
		t.Fatalf("first enqueue = %q, want %q", got, backfillQueued)
	}
	if got := b.enqueue(heldItem("anilist|series|1")); got != backfillAlreadyQueue {
		t.Errorf("same title again = %q, want %q", got, backfillAlreadyQueue)
	}
	if got := b.enqueue(heldItem("mal|series|1")); got != backfillQueued {
		t.Errorf("same title on another source = %q, want %q", got, backfillQueued)
	}
	if n := len(b.items); n != 2 {
		t.Errorf("queue holds %d items, want 2", n)
	}

	b.finish("anilist|series|1")
	if got := b.enqueue(heldItem("anilist|series|1")); got != backfillQueued {
		t.Errorf("a finished title = %q, want it queued again", got)
	}
}

func TestAFullBackfillQueueDropsAndCountsRatherThanLoggingEachDrop(t *testing.T) {
	logger, logs := testLogger()
	b := newRatingsBackfill(2, func(context.Context, backfillItem) error { return nil }, logger)

	for i := 0; i < 2; i++ {
		if got := b.enqueue(heldItem(fmt.Sprintf("anilist|series|%d", i))); got != backfillQueued {
			t.Fatalf("enqueue %d = %q", i, got)
		}
	}
	for i := 2; i < 14; i++ {
		if got := b.enqueue(heldItem(fmt.Sprintf("anilist|series|%d", i))); got != backfillDropped {
			t.Fatalf("enqueue %d on a full queue = %q, want %q", i, got, backfillDropped)
		}
	}
	if n := b.dropped.Load(); n != 12 {
		t.Errorf("dropped = %d, want 12", n)
	}
	lines := strings.Count(logs.String(), "The ratings backfill queue is full")
	if lines != 2 {
		t.Errorf("12 drops logged %d lines, want 2 (the first and the tenth)", lines)
	}
	if !strings.Contains(logs.String(), `"dropped_total":10`) {
		t.Errorf("drop log lacks the running total:\n%s", logs.String())
	}
	if _, pending := b.pending["anilist|series|5"]; pending {
		t.Error("a dropped title was left marked pending, so it could never be queued again")
	}
}

func TestTheBackfillWorkerWaitsWhileAPersonIsQueued(t *testing.T) {
	logger, _ := testLogger()
	var personQueued atomic.Bool
	personQueued.Store(true)
	var attempts, fetched atomic.Int64
	run := func(context.Context, backfillItem) error {
		attempts.Add(1)
		if personQueued.Load() {
			return fmt.Errorf("anilist: %w", provider.ErrPacerBacklog)
		}
		fetched.Add(1)
		return nil
	}
	b := newRatingsBackfill(4, run, logger)
	b.retryDelay = func(string) time.Duration { return 10 * time.Millisecond }
	b.start(context.Background())
	defer b.stop()

	b.enqueue(heldItem("anilist|series|1"))
	waitFor(t, "two refused attempts", func() bool { return attempts.Load() >= 2 })
	if fetched.Load() != 0 {
		t.Fatal("the worker fetched while a person was queued")
	}
	personQueued.Store(false)
	waitFor(t, "the fetch", func() bool { return fetched.Load() == 1 })
	waitFor(t, "the title to leave the pending set", func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return len(b.pending) == 0
	})
}

func TestTheBackfillWorkerGivesUpAfterItsAttempts(t *testing.T) {
	logger, _ := testLogger()
	var attempts atomic.Int64
	run := func(context.Context, backfillItem) error {
		attempts.Add(1)
		return provider.ErrPacerBacklog
	}
	b := newRatingsBackfill(4, run, logger)
	b.retryDelay = func(string) time.Duration { return time.Millisecond }
	b.start(context.Background())
	defer b.stop()

	b.enqueue(heldItem("anilist|series|1"))
	waitFor(t, "the worker to give up", func() bool { return b.gaveUp.Load() == 1 })
	if n := attempts.Load(); n != backfillAttempts {
		t.Errorf("attempts = %d, want %d", n, backfillAttempts)
	}
}

func TestTheBackfillWorkerStopsOnShutdown(t *testing.T) {
	logger, _ := testLogger()
	started := make(chan struct{})
	run := func(ctx context.Context, _ backfillItem) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}
	b := newRatingsBackfill(4, run, logger)
	b.start(context.Background())
	b.enqueue(heldItem("anilist|series|1"))
	<-started

	stopped := make(chan struct{})
	go func() {
		b.stop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(backfillStopWait):
		t.Fatal("stop did not return")
	}
	select {
	case <-b.done:
	default:
		t.Fatal("the worker was still running after stop")
	}
	b.enqueue(heldItem("anilist|series|2"))
	var p *Pipeline
	p.StopRatingsBackfill()
}

// pacedSource refuses a person with a pacer backlog and answers a background
// fetch, which is what a source with a full queue looks like to each.
type pacedSource struct {
	name       string
	background atomic.Int64
	refused    atomic.Int64
}

func (s *pacedSource) Name() string            { return s.name }
func (s *pacedSource) RatingSources() []string { return []string{s.name} }
func (s *pacedSource) Fetch(ctx context.Context, _, _ string) (*provider.MediaMeta, error) {
	if !provider.IsBackground(ctx) {
		s.refused.Add(1)
		return nil, fmt.Errorf("%s: %w", s.name, provider.ErrPacerBacklog)
	}
	s.background.Add(1)
	return &provider.MediaMeta{Ratings: []provider.Rating{{Source: s.name, Value: 8.1}}}, nil
}

func TestAPacerBacklogHoldIsFetchedIntoTheRatingsCache(t *testing.T) {
	art := &provider.StubProvider{
		ProviderName: "tmdb",
		Meta:         &provider.MediaMeta{Title: "T", PosterURL: "http://tmdb/poster.jpg"},
	}
	src := &pacedSource{name: "imdb"}
	reg := provider.NewRegistry()
	reg.Register(art)
	reg.Register(src)

	logger, logs := testLogger()
	p := &Pipeline{providers: reg, logger: logger,
		fetcher: &stubImageFetcher{data: makeTestPNG(600, 900, color.NRGBA{20, 20, 20, 255})}}
	p.SetHealthTracker(provider.NewHealthTracker(10, time.Hour))
	p.SetRatingsCacheTTL(time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.StartRatingsBackfill(ctx, 8, logger)
	defer p.StopRatingsBackfill()

	cfg := imageconfig.Default()
	cfg.ArtworkSource = imageconfig.ArtworkTMDB
	cfg.Ratings = []string{"imdb"}
	rctx := provider.WithCallerClass(context.Background(), provider.CallerInteractive)
	if _, err := p.Render(rctx, Request{MediaType: "poster", ContentType: "movie", MediaID: "tt1", Config: cfg}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if src.refused.Load() == 0 {
		t.Fatal("the render was not held out, so nothing tested the hook")
	}

	key := ratingsKey("imdb", "movie", "tt1")
	waitFor(t, "the background fetch to fill the ratings cache", func() bool {
		_, _, ok := p.ratings.peek(key)
		return ok
	})
	if n := src.background.Load(); n != 1 {
		t.Errorf("background fetches = %d, want 1", n)
	}
	if !strings.Contains(logs.String(), `"backfill":"queued"`) {
		t.Errorf("the hold-out line does not say the title was queued:\n%s", logs.String())
	}
	if !strings.Contains(logs.String(), "The ratings backfill is ready") {
		t.Error("the backfill did not log its config at startup")
	}
}

func TestOwnerKeyedAndSweepHoldsAreNotBackfilled(t *testing.T) {
	logger, _ := testLogger()
	p := &Pipeline{logger: logger}
	p.SetRatingsCacheTTL(time.Hour)
	p.backfill = newRatingsBackfill(4, func(context.Context, backfillItem) error { return nil }, logger)
	prov := &provider.StubProvider{ProviderName: "trakt"}
	req := Request{ContentType: "movie", MediaID: "tt1"}

	person := provider.WithCallerClass(context.Background(), provider.CallerInteractive)
	owner := provider.WithKeys(person, map[string]string{"trakt": "owner-key"})
	if got := p.queueBackfill(owner, prov, req, nil); got != backfillOwnerKeyed {
		t.Errorf("owner-keyed hold = %q, want %q", got, backfillOwnerKeyed)
	}
	sweep := provider.WithCallerClass(context.Background(), provider.CallerBulk)
	if got := p.queueBackfill(sweep, prov, req, nil); got != backfillNotPerson {
		t.Errorf("sweep hold = %q, want %q", got, backfillNotPerson)
	}
	if got := p.queueBackfill(person, prov, req, nil); got != backfillQueued {
		t.Errorf("person's hold = %q, want %q", got, backfillQueued)
	}

	off := &Pipeline{logger: logger}
	off.SetRatingsCacheTTL(time.Hour)
	if got := off.queueBackfill(person, prov, req, nil); got != backfillOff {
		t.Errorf("hold with the backfill off = %q, want %q", got, backfillOff)
	}
}

func TestABackfillContextDropsTheRendersCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(provider.WithCallerClass(context.Background(), provider.CallerInteractive))
	ctx, stale := withStaleRatings(ctx)
	cancel()
	bctx := backfillContext(ctx)
	if bctx.Err() != nil {
		t.Error("the backfill context carried the render's cancellation")
	}
	if !provider.IsBackground(bctx) {
		t.Error("the backfill context is not a background caller")
	}
	if ratingsStageFrom(bctx) != nil || faultRetryFrom(bctx) != nil {
		t.Error("the backfill context still points at the render's stage state")
	}
	markStaleRatings(bctx)
	if stale.Load() {
		t.Error("a background fetch marked the finished render as served stale")
	}
}
