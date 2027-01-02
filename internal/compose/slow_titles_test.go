package compose

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/provider"
)

func newClockedSlowTitles() (*slowTitles, *time.Time) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	s := newSlowTitles()
	s.now = func() time.Time { return now }
	return s, &now
}

func TestASlowTitleIsRedrawnAFewTimesThenKeptAsNormal(t *testing.T) {
	s, now := newClockedSlowTitles()
	for i, want := range slowTitleKeeps {
		keep, try := s.note(slowKey{title: "omdb|movie|tt1"})
		if keep != want || try != i+1 {
			t.Fatalf("try %d: keep = %s, try = %d, want %s, %d", i+1, keep, try, want, i+1)
		}
		*now = now.Add(want)
	}
	if keep, try := s.note(slowKey{title: "omdb|movie|tt1"}); keep != 0 || try != 0 {
		t.Errorf("after the last try keep = %s, try = %d, want the normal lifetime", keep, try)
	}
	*now = now.Add(slowTitleMemory)
	if keep, _ := s.note(slowKey{title: "omdb|movie|tt1"}); keep != slowTitleKeeps[0] {
		t.Errorf("a day later keep = %s, want %s", keep, slowTitleKeeps[0])
	}
}

func TestRendersOfOneSlowTitleShareATry(t *testing.T) {
	s, now := newClockedSlowTitles()
	s.note(slowKey{title: "k"})
	*now = now.Add(2 * time.Minute)
	if keep, try := s.note(slowKey{title: "k"}); keep != 3*time.Minute || try != 0 {
		t.Errorf("second render: keep = %s, try = %d, want 3m0s, 0", keep, try)
	}
	*now = now.Add(2*time.Minute + 59*time.Second)
	if keep, _ := s.note(slowKey{title: "k"}); keep != slowTitleMinKeep {
		t.Errorf("render at the end of a try: keep = %s, want %s", keep, slowTitleMinKeep)
	}
}

func TestAnAnswerForgetsTheTries(t *testing.T) {
	s, now := newClockedSlowTitles()
	s.note(slowKey{title: "k"})
	*now = now.Add(time.Hour)
	s.answered(slowKey{title: "k"})
	if keep, try := s.note(slowKey{title: "k"}); keep != slowTitleKeeps[0] || try != 1 {
		t.Errorf("keep = %s, try = %d, want a fresh first try", keep, try)
	}
}

func TestTooManySlowTitlesKeepTheNormalLifetime(t *testing.T) {
	s, now := newClockedSlowTitles()
	for i := range slowTitleMax {
		s.note(slowKey{title: fmt.Sprint(i)})
	}
	if keep, _ := s.note(slowKey{title: "one more"}); keep != 0 {
		t.Errorf("keep = %s, want the normal lifetime once the list is full", keep)
	}
	*now = now.Add(slowTitleMemory)
	if keep, _ := s.note(slowKey{title: "one more"}); keep != slowTitleKeeps[0] {
		t.Errorf("keep = %s, want room again after a day", keep)
	}
}

func TestALeavingReaderIsNoAnswerOnlyForTheOthersWaiting(t *testing.T) {
	if !gaveNoAnswer(context.Background(), context.Canceled) {
		t.Error("a render still wanted took another reader leaving as an answer")
	}
	left, cancel := context.WithCancel(context.Background())
	cancel()
	if gaveNoAnswer(left, context.Canceled) {
		t.Error("a render nobody is waiting for counted as a slow title")
	}
	if !gaveNoAnswer(context.Background(), errors.Join(errRatingsStageDeadline, context.Canceled)) {
		t.Error("our own stage limit did not count as no answer")
	}
}

// slowSource hangs for people and answers a background fetch.
type slowSource struct {
	name       string
	background atomic.Int64
	fixed      atomic.Bool
}

func (s *slowSource) Name() string                         { return s.name }
func (s *slowSource) RatingSources() []string              { return []string{s.name} }
func (s *slowSource) CheckAnswering(context.Context) error { return nil }
func (s *slowSource) Fetch(ctx context.Context, _, _ string) (*provider.MediaMeta, error) {
	if provider.IsBackground(ctx) {
		s.background.Add(1)
	} else if !s.fixed.Load() {
		return nil, fmt.Errorf("%s: http get: %w", s.name, context.DeadlineExceeded)
	}
	return &provider.MediaMeta{Ratings: []provider.Rating{{Source: s.name, Value: 8.1}}}, nil
}

func slowPipeline(t *testing.T, src provider.Provider) (*Pipeline, *lockedBuffer) {
	t.Helper()
	reg := provider.NewRegistry()
	reg.Register(&provider.StubProvider{ProviderName: "tmdb",
		Meta: &provider.MediaMeta{Title: "T", PosterURL: "http://tmdb/poster.jpg"}})
	reg.Register(src)
	logger, logs := testLogger()
	p := New(reg)
	p.logger = logger
	p.fetcher = &stubImageFetcher{data: makeTestPNG(600, 900, color.NRGBA{20, 20, 20, 255})}
	p.SetHealthTracker(provider.NewHealthTracker(10, time.Hour))
	p.SetRatingsCacheTTL(time.Hour)
	return p, logs
}

func renderSlow(t *testing.T, p *Pipeline, ctx context.Context) *Result {
	t.Helper()
	cfg := imageconfig.Default()
	cfg.ArtworkSource = imageconfig.ArtworkTMDB
	cfg.Ratings = []string{"imdb"}
	res, err := p.Render(ctx, Request{MediaType: "poster", ContentType: "movie", MediaID: "tt1", Config: cfg})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	return res
}

func TestARenderMissingASlowTitlesBadgeIsKeptBrieflyAndAskedForAgain(t *testing.T) {
	src := &slowSource{name: "imdb"}
	p, logs := slowPipeline(t, src)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.reask = newRatingsBackfill(4, p.runBackfill, p.logger)
	p.reask.why, p.reask.delay = "slow_title", 20*time.Millisecond
	p.reask.start(ctx)
	defer p.reask.stop()

	person := provider.WithCallerClass(context.Background(), provider.CallerInteractive)
	res := renderSlow(t, p, person)
	if res.FreshFor <= 0 || res.FreshFor > slowTitleKeeps[0] {
		t.Errorf("FreshFor = %s, want up to %s", res.FreshFor, slowTitleKeeps[0])
	}
	if res.Degraded {
		t.Error("the render is marked degraded, so it would not be stored at all")
	}
	waitFor(t, "the title to be asked for again", func() bool {
		_, _, ok := p.ratings.peek(ratingsKey("imdb", "movie", "tt1"))
		return ok
	})
	if res := renderSlow(t, p, person); res.FreshFor != 0 || len(res.RatingProviders) == 0 {
		t.Errorf("next render: FreshFor = %s, providers = %v, want the badge and the normal lifetime", res.FreshFor, res.RatingProviders)
	}
	if n := src.background.Load(); n != 1 {
		t.Errorf("background fetches = %d, want 1", n)
	}
	if got := logs.String(); !strings.Contains(got, `"reask":"queued"`) || !strings.Contains(got, `"why":"slow_title"`) {
		t.Errorf("the logs do not name the second ask:\n%s", got)
	}
}

func TestAnyTimedOutSourceShortensTheKeepButOnlyACheckedOneIsAskedAgain(t *testing.T) {
	p, _ := slowPipeline(t, &provider.StubProvider{ProviderName: "imdb", Err: context.DeadlineExceeded})
	p.reask = newRatingsBackfill(4, p.runBackfill, p.logger)
	if res := renderSlow(t, p, context.Background()); res.FreshFor <= 0 {
		t.Error("a timed-out badge left the render on its normal lifetime")
	}
	if n := len(p.reask.items); n != 0 {
		t.Errorf("queued %d titles for a source with no check, want 0", n)
	}
}

func TestAnOwnerKeyedRenderIsKeptBrieflyAndNeverAskedAgain(t *testing.T) {
	p, logs := slowPipeline(t, &slowSource{name: "omdb"})
	p.reask = newRatingsBackfill(4, p.runBackfill, p.logger)
	req := Request{ContentType: "movie", MediaID: "tt1"}
	src := p.providers.Get("omdb")
	for _, key := range []string{"one", "two"} {
		ctx, faults := withFaultRetry(provider.WithKeys(context.Background(), map[string]string{"omdb": key}))
		p.noteSlowTitle(ctx, src, req, nil)
		if got := faults.capFreshFor(0); got != slowTitleKeeps[0] {
			t.Errorf("owner %s: keep = %s, want their own first try of %s", key, got, slowTitleKeeps[0])
		}
	}
	if n := len(p.reask.items); n != 0 {
		t.Errorf("queued %d titles from owners' own keys, want 0", n)
	}
	p.noteSlowTitle(context.Background(), src, req, nil)
	if n := len(p.reask.items); n != 1 {
		t.Errorf("queued %d titles on the server's key, want 1", n)
	}
	if strings.Contains(logs.String(), `"one"`) {
		t.Error("an owner's key reached the logs")
	}
}

// twoBadges supplies imdb and rt under one name, or fails with err.
type twoBadges struct {
	name string
	err  error
}

func (s *twoBadges) Name() string            { return s.name }
func (s *twoBadges) RatingSources() []string { return []string{"imdb", "rt"} }
func (s *twoBadges) Fetch(context.Context, string, string) (*provider.MediaMeta, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &provider.MediaMeta{Ratings: []provider.Rating{{Source: "imdb", Value: 8.1}, {Source: "rt", Value: 90}}}, nil
}

func TestAPictureWithEveryBadgeKeepsTheNormalLifetime(t *testing.T) {
	p, _ := slowPipeline(t, &twoBadges{name: "omdb", err: context.DeadlineExceeded})
	p.providers.Register(&twoBadges{name: "mdblist"})
	if res := renderSlow(t, p, context.Background()); res.FreshFor != 0 {
		t.Errorf("FreshFor = %s though another source supplied the badge, want the normal lifetime", res.FreshFor)
	}
}

func TestAReaskFindingATitleStillSlowSaysNothingAboutTheSource(t *testing.T) {
	src := &twoBadges{name: "omdb", err: context.DeadlineExceeded}
	p, _ := slowPipeline(t, src)
	checked := &checkedSource{twoBadges: src}
	req := Request{ContentType: "movie", MediaID: "tt1"}
	for range 30 {
		_, _, _ = p.fetchRatingsResilient(provider.WithBackground(context.Background()), checked, req, nil)
	}
	for _, s := range p.health.Snapshot() {
		if s.Source == "omdb" && s.Failures != 0 {
			t.Errorf("re-asks recorded %d failures, want 0", s.Failures)
		}
	}
	_, _, _ = p.fetchRatingsResilient(context.Background(), checked, req, nil)
	if n := p.health.Snapshot()[0].Failures; n != 1 {
		t.Errorf("a person's timeout recorded %d failures, want 1", n)
	}
}

type checkedSource struct{ *twoBadges }

func (checkedSource) CheckAnswering(context.Context) error { return nil }

// The default stage bound is shorter than OMDb's own timeout.
func TestAnOutageSeenOnlyThroughTheStageBoundReachesTheCheck(t *testing.T) {
	src := &checkedSource{twoBadges: &twoBadges{name: "omdb"}}
	p, _ := slowPipeline(t, &hangingSource{checkedSource: src})
	req := Request{ContentType: "movie", MediaID: "tt1"}
	ctx, cancel := withRatingsStage(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, _, err := p.fetchRatingsResilient(ctx, p.providers.Get("omdb"), req, nil); !errors.Is(err, errRatingsStageDeadline) {
		t.Fatalf("err = %v, want the stage bound", err)
	}
	if s := p.health.Snapshot()[0]; s.StageCuts != 1 || s.ConsecutiveFail != 1 {
		t.Errorf("stage cuts = %d, streak = %d, want 1 and 1", s.StageCuts, s.ConsecutiveFail)
	}
}

type hangingSource struct{ *checkedSource }

func (hangingSource) Fetch(ctx context.Context, _, _ string) (*provider.MediaMeta, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestReasksStopAtTheDailyLimit(t *testing.T) {
	logger, _ := testLogger()
	b := newRatingsBackfill(8, func(context.Context, backfillItem) error { return nil }, logger)
	b.perDay = 2
	for i, want := range []string{backfillQueued, backfillQueued, backfillDayFull} {
		if got := b.enqueue(heldItem(fmt.Sprint(i))); got != want {
			t.Errorf("enqueue %d = %q, want %q", i, got, want)
		}
	}
	b.day = "2026-01-01"
	if got := b.enqueue(heldItem("next day")); got != backfillQueued {
		t.Errorf("a new day = %q, want %q", got, backfillQueued)
	}
}

func TestStoppingDoesNotWaitForATitleThatIsNotDue(t *testing.T) {
	logger, _ := testLogger()
	b := newRatingsBackfill(4, func(context.Context, backfillItem) error { return nil }, logger)
	b.delay, b.workers = time.Hour, 2
	b.start(context.Background())
	b.enqueue(heldItem("k"))
	started := time.Now()
	b.stop()
	if took := time.Since(started); took >= backfillStopWait {
		t.Errorf("stop took %s", took)
	}
}

type awardsSource struct{ *twoBadges }

func (awardsSource) RatingSources() []string { return []string{"mdblist"} }
func (awardsSource) ProvidesAwards() bool    { return true }

func TestAMissingAwardsBadgeCountsAsMissing(t *testing.T) {
	for _, awards := range []bool{true, false} {
		src := &awardsSource{twoBadges: &twoBadges{name: "mdblist", err: context.DeadlineExceeded}}
		p, _ := slowPipeline(t, src)
		cfg := imageconfig.Default()
		cfg.ArtworkSource = imageconfig.ArtworkTMDB
		cfg.Ratings = []string{"imdb"}
		cfg.Awards = awards
		res, err := p.Render(context.Background(), Request{MediaType: "poster", ContentType: "movie", MediaID: "tt1", Config: cfg})
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		if got := res.FreshFor > 0; got != awards {
			t.Errorf("awards wanted = %v: FreshFor = %s", awards, res.FreshFor)
		}
	}
}

func TestPeoplesOwnKeysNeverUseUpTheSharedList(t *testing.T) {
	s, now := newClockedSlowTitles()
	room := func(owner, title string) bool {
		keep, _ := s.note(slowKey{owner: owner, title: title})
		return keep != 0
	}
	for i := range slowTitleOwnerMax {
		if !room("one", fmt.Sprint(i)) {
			t.Fatalf("no room for title %d of one person", i)
		}
	}
	if room("one", "one more") {
		t.Error("one person went past their own part")
	}
	if !room("two", "tt1") {
		t.Error("one person's titles left no room for another's")
	}
	s.answered(slowKey{owner: "one", title: "0"})
	if !room("one", "one more") {
		t.Error("an answered title did not give its place back")
	}
	for i := 0; len(s.entries) < slowTitleOwnedMax; i++ {
		room(fmt.Sprint("owner ", i/slowTitleOwnerMax), fmt.Sprint(i))
	}
	if room("newcomer", "tt1") {
		t.Error("people's own keys went past their shared limit")
	}
	for i := range slowTitleMax {
		if !room("", fmt.Sprint(i)) {
			t.Fatalf("people's own keys left no room for shared title %d", i)
		}
	}
	*now = now.Add(slowTitleMemory)
	if !room("newcomer", "tt1") || len(s.held) != 1 {
		t.Errorf("a day later %d owners are still counted, want 1", len(s.held))
	}
}

// deadOwnerEndpoint is a person's own rating address that hangs up on every call.
type deadOwnerEndpoint struct{}

func (deadOwnerEndpoint) Name() string            { return provider.KeyCustomRating }
func (deadOwnerEndpoint) RatingSources() []string { return []string{"custom"} }
func (deadOwnerEndpoint) Fetch(context.Context, string, string) (*provider.MediaMeta, error) {
	return nil, fmt.Errorf("custom rating endpoint a.example: %w", io.EOF)
}

func TestOnePersonsDeadEndpointLeavesOthersPicturesRedrawnSoon(t *testing.T) {
	p, _ := slowPipeline(t, &slowSource{name: "imdb"})
	p.providers.Register(deadOwnerEndpoint{})
	owner := provider.WithKeys(context.Background(), map[string]string{provider.KeyCustomRating: "https://a.example/r?id={imdb}"})
	cfg := imageconfig.Default()
	cfg.Ratings = []string{"custom"}
	for i := range slowTitleMax {
		ctx, _ := withFaultRetry(owner)
		p.collectRatingsWithProviders(ctx, Request{MediaType: "poster", ContentType: "movie", MediaID: fmt.Sprintf("tt%07d", i+100), Config: cfg}, &provider.MediaMeta{Title: "T"})
	}
	if n := len(p.slow.entries); n != slowTitleOwnerMax {
		t.Errorf("one person holds %d titles, want %d", n, slowTitleOwnerMax)
	}
	if res := renderSlow(t, p, provider.WithCallerClass(context.Background(), provider.CallerInteractive)); res.FreshFor == 0 {
		t.Error("another person's slow title kept the normal lifetime")
	}
}
