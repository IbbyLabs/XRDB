package compose

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/provider"
)

const expiredCachedMsg = "A ratings source is held out; serving an expired cached rating"

// expireEntry moves key's entry so it expired ago.
func expireEntry(t *testing.T, c *ratingsCache, key string, ago time.Duration) {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		t.Fatalf("setup: %s is not in the ratings cache", key)
	}
	e.ExpiresAt = time.Now().Add(-ago)
	c.entries[key] = e
}

// staleSetup leaves tt1 only in the ratings cache, expired ago, with the source
// cooling off.
func staleSetup(t *testing.T, buf *bytes.Buffer, ago time.Duration) (*Pipeline, imageconfig.Config) {
	t.Helper()
	src := &answersThenRefuses{name: "imdb", ratings: []provider.Rating{{Source: "imdb", Value: 8.1}}}
	p, health, cfg := heldOutPipeline(t, buf, src)
	renderTitle(t, p, cfg, "tt1")
	renderTitle(t, p, cfg, "tt2")
	key := provider.GoodKey("imdb", "movie", "tt1")
	if _, ok := health.LastGood("imdb", key); ok {
		t.Fatal("setup: tt1 is still in LastGood")
	}
	expireEntry(t, p.ratings, key, ago)
	src.stop()
	for range 6 {
		health.Failure("imdb", &provider.RateLimitError{
			Source: "imdb", RetryAfter: time.Minute, Status: 429,
		}, provider.CallerInteractive)
	}
	if !health.CoolingOff("imdb", provider.CallerInteractive) {
		t.Fatal("setup: imdb was never held out")
	}
	buf.Reset()
	return p, cfg
}

func renderResult(t *testing.T, p *Pipeline, cfg imageconfig.Config, id string) *Result {
	t.Helper()
	res, err := p.Render(context.Background(), Request{
		MediaType: "poster", ContentType: "movie", MediaID: id, Config: cfg,
	})
	if err != nil {
		t.Fatalf("render %s: %v", id, err)
	}
	return res
}

func TestAHeldOutSourceServesAnExpiredRatingInsideTheWindow(t *testing.T) {
	var buf bytes.Buffer
	p, cfg := staleSetup(t, &buf, 3*24*time.Hour)

	res := renderResult(t, p, cfg, "tt1")

	lines := logLinesFrom(t, &buf)
	line := hasMsg(lines, expiredCachedMsg)
	if line == nil {
		t.Fatal("a held-out source did not serve the expired rating in the cache")
	}
	if got := line["outcome"]; got != outcomeStale {
		t.Errorf("outcome = %v, want %q", got, outcomeStale)
	}
	if _, ok := line["age_ms"]; !ok {
		t.Error("the stale line carries no age_ms")
	}
	if hasMsg(lines, holdOutMsg) != nil {
		t.Error("the badge was reported empty although a stale rating was served")
	}
	if empty := emptyLines(lines); len(empty) != 0 {
		t.Errorf("a stale rating logged an empty badge: %v", empty)
	}
	if !res.StaleRatings {
		t.Error("the render does not report that it drew a stale rating")
	}
}

func TestAnExpiredRatingPastTheWindowIsStillHeldOut(t *testing.T) {
	var buf bytes.Buffer
	p, cfg := staleSetup(t, &buf, ratingsStaleServeMax+time.Hour)

	res := renderResult(t, p, cfg, "tt1")

	lines := logLinesFrom(t, &buf)
	if hasMsg(lines, expiredCachedMsg) != nil {
		t.Fatal("a rating past the stale window was served")
	}
	if hasMsg(lines, holdOutMsg) == nil {
		t.Error("the hold-out was not reported")
	}
	if empty := emptyLines(lines); len(empty) != 1 || empty[0]["empty_reason"] != emptyHeldOutExpired {
		t.Errorf("empty-badge lines = %v, want one %s", empty, emptyHeldOutExpired)
	}
	if res.StaleRatings {
		t.Error("the render reports a stale rating it did not draw")
	}
}

func TestAnExpiredAbsenceIsNeverServedStale(t *testing.T) {
	c := newRatingsCache(time.Hour, nil)
	c.answering = func(string, string, time.Duration) bool { return true }
	key := provider.GoodKey("imdb", "movie", "tt1")
	c.entries[key] = ratingsEntry{Meta: &provider.MediaMeta{}, ExpiresAt: time.Now().Add(-time.Hour), TTL: time.Hour}

	if _, _, _, ok := c.peekStale(key); ok {
		t.Fatal("an expired absence was served as a stale answer")
	}
}

func TestAnExpiredRatingStillFetchesWhenTheSourceAnswers(t *testing.T) {
	c := newRatingsCache(time.Hour, nil)
	key := provider.GoodKey("imdb", "movie", "tt1")
	c.entries[key] = ratingsEntry{
		Meta:      &provider.MediaMeta{Ratings: []provider.Rating{{Source: "imdb", Value: 7}}},
		ExpiresAt: time.Now().Add(-time.Hour), TTL: time.Hour,
	}
	calls := 0
	meta, err := c.do(context.Background(), key, titleAge{}, func(context.Context) (*provider.MediaMeta, bool, error) {
		calls++
		return &provider.MediaMeta{Ratings: []provider.Rating{{Source: "imdb", Value: 9}}}, true, nil
	})
	if err != nil || calls != 1 {
		t.Fatalf("calls = %d, err = %v; an expired entry must fetch", calls, err)
	}
	if meta.Ratings[0].Value != 9 {
		t.Errorf("served %v, want the fresh answer", meta.Ratings[0].Value)
	}
}

func TestEvictionAndSnapshotKeepStaleRatings(t *testing.T) {
	now := time.Now()
	rated := &provider.MediaMeta{Ratings: []provider.Rating{{Source: "imdb", Value: 7}}}
	entries := map[string]ratingsEntry{
		"imdb|movie|stale":   {Meta: rated, ExpiresAt: now.Add(-24 * time.Hour), TTL: time.Hour},
		"imdb|movie|old":     {Meta: rated, ExpiresAt: now.Add(-ratingsStaleServeMax - time.Hour), TTL: time.Hour},
		"imdb|movie|absence": {Meta: &provider.MediaMeta{}, ExpiresAt: now.Add(-time.Hour), TTL: time.Hour},
		"imdb|movie|live":    {Meta: rated, ExpiresAt: now.Add(time.Hour), TTL: time.Hour},
	}
	want := []string{"imdb|movie|stale", "imdb|movie|live"}
	gone := []string{"imdb|movie|old", "imdb|movie|absence"}
	check := func(stage string, c *ratingsCache) {
		t.Helper()
		for _, k := range want {
			if _, ok := c.entries[k]; !ok {
				t.Errorf("%s dropped %s", stage, k)
			}
		}
		for _, k := range gone {
			if _, ok := c.entries[k]; ok {
				t.Errorf("%s kept %s", stage, k)
			}
		}
	}

	c := newRatingsCache(time.Hour, nil)
	for k, e := range entries {
		c.entries[k] = e
	}
	c.evictLocked()
	check("eviction", c)

	path := filepath.Join(t.TempDir(), ratingsCacheFile)
	c = newRatingsCache(time.Hour, nil)
	c.path = path
	for k, e := range entries {
		c.entries[k] = e
	}
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	restored := newRatingsCache(time.Hour, nil)
	restored.path = path
	restored.load(nil)
	check("the snapshot", restored)
}
