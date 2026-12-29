package compose

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/provider"
)

const (
	// backfillAttempts bounds how often one title is retried while people are
	// queued for the same source.
	backfillAttempts = 5
	// backfillMinRetryDelay floors the wait between attempts on a source paced
	// faster than a second.
	backfillMinRetryDelay = time.Second
	// backfillStopWait bounds how long shutdown waits for the worker.
	backfillStopWait = 2 * time.Second
)

// Enqueue outcomes, as they appear in the "backfill" field of a hold-out line.
const (
	backfillQueued       = "queued"
	backfillAlreadyQueue = "already_queued"
	backfillDropped      = "dropped_queue_full"
	backfillOwnerKeyed   = "skipped_owner_key"
	backfillNotPerson    = "skipped_not_interactive"
	backfillOff          = "off"
	backfillDayFull      = "skipped_daily_limit"
)

type backfillItem struct {
	key string
	// ctx carries the held render's values, never its cancellation.
	ctx     context.Context
	prov    provider.Provider
	req     Request
	artwork *provider.MediaMeta
	// due is the earliest the fetch may start.
	due time.Time
}

// ratingsBackfill fetches titles a render was held out of by a pacing queue, so
// the re-render finds them in the ratings cache. One worker, run as a
// background caller the pacer serves only while nobody else is queued.
type ratingsBackfill struct {
	mu      sync.Mutex
	pending map[string]struct{}
	items   chan backfillItem
	size    int

	run        func(context.Context, backfillItem) error
	retryDelay func(source string) time.Duration
	logger     *slog.Logger

	// why names what queued the titles, for the logs.
	why string
	// delay holds every title back this long. It is the same for all of them, so
	// the queue stays in due order.
	delay   time.Duration
	workers int
	// perDay caps the titles taken in a UTC day, zero for no cap.
	perDay int
	day    string
	taken  int

	dropped atomic.Int64
	fetched atomic.Int64
	gaveUp  atomic.Int64

	cancel context.CancelFunc
	done   chan struct{}
}

func newRatingsBackfill(size int, run func(context.Context, backfillItem) error, logger *slog.Logger) *ratingsBackfill {
	return &ratingsBackfill{
		pending:    map[string]struct{}{},
		items:      make(chan backfillItem, size),
		size:       size,
		run:        run,
		retryDelay: backfillRetryDelay,
		logger:     logger,
		why:        "pacing_queue",
		workers:    1,
	}
}

func backfillRetryDelay(source string) time.Duration {
	d := 2 * provider.PacedInterval(source)
	if d < backfillMinRetryDelay {
		return backfillMinRetryDelay
	}
	return d
}

func (b *ratingsBackfill) log() *slog.Logger {
	if b.logger == nil {
		return slog.Default()
	}
	return b.logger
}

// enqueue adds a title unless it is already pending or the queue is full.
func (b *ratingsBackfill) enqueue(it backfillItem) string {
	if b == nil {
		return backfillOff
	}
	b.mu.Lock()
	if _, ok := b.pending[it.key]; ok {
		b.mu.Unlock()
		return backfillAlreadyQueue
	}
	if !b.dayHasRoomLocked() {
		b.mu.Unlock()
		return backfillDayFull
	}
	it.due = time.Now().Add(b.delay)
	select {
	case b.items <- it:
		b.pending[it.key] = struct{}{}
		b.taken++
		b.mu.Unlock()
		return backfillQueued
	default:
	}
	b.mu.Unlock()
	n := b.dropped.Add(1)
	if n == 1 || isPowerOfTenCount(n) {
		b.log().WarnContext(it.ctx, "The ratings backfill queue is full, so a held title was not queued",
			"source", it.prov.Name(), "media_id", it.req.MediaID,
			"queue_size", b.size, "dropped_total", n)
	}
	return backfillDropped
}

// dayHasRoomLocked starts a new count when the UTC day turns and reports whether
// the day's cap leaves room. Called with b.mu held.
func (b *ratingsBackfill) dayHasRoomLocked() bool {
	if today := time.Now().UTC().Format(time.DateOnly); b.day != today {
		b.day, b.taken = today, 0
	}
	return b.perDay <= 0 || b.taken < b.perDay
}

func (b *ratingsBackfill) finish(key string) {
	b.mu.Lock()
	delete(b.pending, key)
	b.mu.Unlock()
}

func (b *ratingsBackfill) start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	b.cancel = cancel
	b.done = make(chan struct{})
	var wg sync.WaitGroup
	for range b.workers {
		wg.Go(func() { b.work(ctx) })
	}
	go func() {
		wg.Wait()
		close(b.done)
	}()
}

// stop ends the worker and waits briefly for it. Titles still queued are
// dropped.
func (b *ratingsBackfill) stop() {
	if b == nil || b.cancel == nil {
		return
	}
	b.cancel()
	select {
	case <-b.done:
	case <-time.After(backfillStopWait):
		b.log().Warn("The ratings backfill worker did not stop in time", "waited", backfillStopWait.String())
	}
}

func (b *ratingsBackfill) work(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case it := <-b.items:
			if !sleepUntil(ctx, it.due) {
				return
			}
			b.process(ctx, it)
			b.finish(it.key)
		}
	}
}

// sleepUntil waits for due and reports false if ctx ended first.
func sleepUntil(ctx context.Context, due time.Time) bool {
	timer := time.NewTimer(time.Until(due))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// process fetches one title, retrying while the pacer refuses it for callers
// already queued.
func (b *ratingsBackfill) process(ctx context.Context, it backfillItem) {
	source := it.prov.Name()
	for attempt := 1; ; attempt++ {
		err := b.run(ctx, it)
		if err == nil {
			n := b.fetched.Add(1)
			if n == 1 || isPowerOfTenCount(n) {
				b.log().InfoContext(it.ctx, "Fetched a held title's rating in the background",
					"triggered_by", logging.RequestID(it.ctx), "source", source, "why", b.why,
					"media_id", it.req.MediaID, "attempts", attempt, "fetched_total", n)
			}
			return
		}
		if ctx.Err() != nil {
			return
		}
		if !errors.Is(err, provider.ErrPacerBacklog) || attempt >= backfillAttempts {
			n := b.gaveUp.Add(1)
			b.log().DebugContext(it.ctx, "A held title's background fetch did not answer",
				"triggered_by", logging.RequestID(it.ctx), "source", source, "why", b.why,
				"media_id", it.req.MediaID, "attempts", attempt,
				"gate", provider.HoldOutGate(err), "error", err, "gave_up_total", n)
			return
		}
		timer := time.NewTimer(b.retryDelay(source))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

// StartRatingsBackfill starts the workers that fetch titles held out by a pacing
// queue, and those that ask again for titles a source gave no answer for. size
// bounds each queue; 0 or less leaves both off.
func (p *Pipeline) StartRatingsBackfill(ctx context.Context, size int, logger *slog.Logger) {
	if p == nil {
		return
	}
	if size <= 0 {
		logger.Info("The ratings backfill is off", "reason", "XRDB_RATINGS_BACKFILL_QUEUE is 0")
		return
	}
	b := newRatingsBackfill(size, p.runBackfill, logger)
	b.start(ctx)
	p.backfill = b
	logger.Info("The ratings backfill is ready",
		"queue_size", size, "workers", 1, "attempts", backfillAttempts,
		"caller_class", provider.CallerBulk.String(), "triggered_by_gate", provider.GatePacerBacklog,
		"owner_keyed", "skipped")

	r := newRatingsBackfill(size, p.runBackfill, logger)
	r.why, r.delay, r.workers, r.perDay = "slow_title", slowTitleReaskDelay, slowTitleReaskers, slowTitleReasksPerDay
	r.start(ctx)
	p.reask = r
	logger.Info("Titles a source gave no answer for will be asked for again",
		"queue_size", size, "workers", r.workers, "after_ms", r.delay.Milliseconds(), "per_day", r.perDay)
}

// StopRatingsBackfill stops the background fetches.
func (p *Pipeline) StopRatingsBackfill() {
	if p == nil {
		return
	}
	p.backfill.stop()
	p.reask.stop()
}

// queueBackfill asks for a held title to be fetched in the background. Only a
// person's render queues one, and an owner-keyed render does not, because the
// ratings cache does not separate answers by whose key fetched them.
func (p *Pipeline) queueBackfill(ctx context.Context, prov provider.Provider, req Request, artwork *provider.MediaMeta) string {
	if p.backfill == nil || p.ratings == nil {
		return backfillOff
	}
	if provider.HasOwnerKey(ctx, prov.Name()) {
		return backfillOwnerKeyed
	}
	if provider.CallerClassFrom(ctx) != provider.CallerInteractive {
		return backfillNotPerson
	}
	return p.backfill.enqueue(newBackfillItem(ctx, prov, req, artwork))
}

func newBackfillItem(ctx context.Context, prov provider.Provider, req Request, artwork *provider.MediaMeta) backfillItem {
	var art *provider.MediaMeta
	if artwork != nil {
		copied := *artwork
		art = &copied
	}
	return backfillItem{
		key:     ratingsKey(prov.Name(), req.ContentType, ratingsCacheID(ctx, prov, req.MediaID)),
		ctx:     backfillContext(ctx),
		prov:    prov,
		req:     req,
		artwork: art,
	}
}

// backfillContext keeps a render's values and drops its cancellation and the
// per-render state a later fetch must not write to.
func backfillContext(ctx context.Context) context.Context {
	ctx = context.WithoutCancel(ctx)
	ctx = context.WithValue(ctx, ratingsStageKey{}, (*ratingsStage)(nil))
	ctx = context.WithValue(ctx, faultRetryKey{}, (*faultRetry)(nil))
	ctx = context.WithValue(ctx, staleRatingsKey{}, &atomic.Bool{})
	ctx = context.WithValue(ctx, fetchProbeKey{}, new(bool))
	return provider.WithBackground(ctx)
}

// runBackfill fetches one title through the render's own path, which stores
// the answer in the ratings cache.
func (p *Pipeline) runBackfill(ctx context.Context, it backfillItem) error {
	fctx, cancel := context.WithTimeout(it.ctx, ratingsRefreshTimeout)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	_, _, err := p.fetchRatingsResilient(fctx, it.prov, it.req, it.artwork)
	return err
}

// isPowerOfTenCount reports whether n is 10, 100, 1000 and so on.
func isPowerOfTenCount(n int64) bool {
	if n < 10 {
		return false
	}
	for n%10 == 0 {
		n /= 10
	}
	return n == 1
}
