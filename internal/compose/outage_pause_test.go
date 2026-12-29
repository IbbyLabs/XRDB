package compose

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/provider"
)

// downSource answers nothing, its check included, and counts who asked.
type downSource struct {
	mu     sync.Mutex
	titles map[string]bool
	checks int
}

func (s *downSource) Name() string            { return "omdb" }
func (s *downSource) RatingSources() []string { return []string{"imdb", "rt", "metacritic"} }

func (s *downSource) CheckAnswering(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checks++
	return context.DeadlineExceeded
}

func (s *downSource) Fetch(ctx context.Context, _, id string) (*provider.MediaMeta, error) {
	s.mu.Lock()
	s.titles[id] = true
	s.mu.Unlock()
	<-ctx.Done()
	return nil, ctx.Err()
}

func (s *downSource) asked() (titles, checks int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.titles), s.checks
}

// Every title is new to the source and each waits out the stage bound, which is
// what a person sees when OMDb is down.
func TestASourceThatIsProperlyDownIsPausedAfterFiveTitles(t *testing.T) {
	for _, class := range []provider.CallerClass{provider.CallerInteractive, provider.CallerBulk} {
		t.Run(class.String(), func(t *testing.T) {
			src := &downSource{titles: map[string]bool{}}
			p, _ := slowPipeline(t, src)
			var mu sync.Mutex
			now := time.Now()
			p.health.SetClock(func() time.Time { mu.Lock(); defer mu.Unlock(); return now })

			cfg := imageconfig.Default()
			cfg.ArtworkSource = imageconfig.ArtworkTMDB
			cfg.Ratings = []string{"imdb"}
			render := func(i int) {
				t.Helper()
				ctx, cancel := withRatingsStage(provider.WithCallerClass(context.Background(), class), 10*time.Millisecond)
				defer cancel()
				ctx, _ = withFaultRetry(ctx)
				req := Request{MediaType: "poster", ContentType: "movie", MediaID: fmt.Sprintf("tt%07d", i), Config: cfg}
				p.collectRatingsWithProviders(ctx, req, &provider.MediaMeta{Title: "T"})
			}
			for i := range 5 {
				if p.health.CoolingOff("omdb", class) {
					t.Fatalf("paused after only %d titles", i)
				}
				render(i)
				// A real one takes 6 to 10 seconds to give up.
				mu.Lock()
				now = now.Add(6 * time.Second)
				mu.Unlock()
			}
			waitFor(t, "the pause", func() bool { return p.health.CoolingOff("omdb", class) })
			for i := 5; i < 50; i++ {
				render(i)
			}
			if titles, checks := src.asked(); titles != 5 || checks != 1 {
				t.Errorf("asked for %d titles and checked %d times, want 5 and 1", titles, checks)
			}
		})
	}
}
