package compose

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"xrdb_rewrite/internal/provider"
)

const emptyBadgeMsg = "A rating badge is left empty"

// coolOff puts imdb into a rate-limit cooldown for interactive callers.
func coolOff(t *testing.T, health *provider.HealthTracker) {
	t.Helper()
	for range 6 {
		health.Failure("imdb", &provider.RateLimitError{
			Source: "imdb", RetryAfter: time.Minute, Status: 429,
		}, provider.CallerInteractive)
	}
	if !health.CoolingOff("imdb", provider.CallerInteractive) {
		t.Fatal("setup: imdb was never held out")
	}
}

func heldOutEmptyCount(health *provider.HealthTracker) int64 {
	for _, s := range health.Snapshot() {
		if s.Source == "imdb" {
			var n int64
			for _, v := range s.HeldOutEmpty {
				n += v
			}
			return n
		}
	}
	return 0
}

func emptyLines(lines []map[string]any) []map[string]any {
	var out []map[string]any
	for _, l := range lines {
		if l["msg"] == emptyBadgeMsg {
			out = append(out, l)
		}
	}
	return out
}

func TestHeldOutEmptyBadgesAreClassified(t *testing.T) {
	key := provider.GoodKey("imdb", "movie", "tt1")
	rated := &provider.MediaMeta{Ratings: []provider.Rating{{Source: "imdb", Value: 7}}}
	cases := []struct {
		name     string
		seed     func(c *ratingsCache)
		reason   string
		counted  bool
		heldLine bool
	}{
		{"expired absence", func(c *ratingsCache) {
			c.entries[key] = ratingsEntry{Meta: &provider.MediaMeta{}, ExpiresAt: time.Now().Add(-time.Hour), TTL: time.Hour}
		}, emptyNoRating, false, false},
		{"absence streak only", func(c *ratingsCache) {
			c.streaks[key] = absentStreak{N: 1, At: time.Now().Add(-48 * time.Hour)}
		}, emptyNoRating, false, false},
		{"expired rating served stale", func(c *ratingsCache) {
			c.entries[key] = ratingsEntry{Meta: rated, ExpiresAt: time.Now().Add(-time.Hour), TTL: time.Hour}
		}, "", false, false},
		{"rating expired past the stale window", func(c *ratingsCache) {
			c.entries[key] = ratingsEntry{Meta: rated, ExpiresAt: time.Now().Add(-ratingsStaleServeMax - time.Hour), TTL: time.Hour}
		}, emptyHeldOutExpired, true, true},
		{"nothing remembered", func(*ratingsCache) {}, emptyHeldOutNever, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			src := &answersThenRefuses{name: "imdb", ratings: rated.Ratings}
			p, health, cfg := heldOutPipeline(t, &buf, src)
			src.stop()
			coolOff(t, health)
			tc.seed(p.ratings)
			buf.Reset()

			renderTitle(t, p, cfg, "tt1")

			lines := logLinesFrom(t, &buf)
			empty := emptyLines(lines)
			switch {
			case tc.reason == "":
				if len(empty) != 0 {
					t.Errorf("empty-badge lines = %v, want none", empty)
				}
			case len(empty) != 1:
				t.Fatalf("%d empty-badge lines, want 1", len(empty))
			default:
				if got := empty[0]["empty_reason"]; got != tc.reason {
					t.Errorf("empty_reason = %v, want %s", got, tc.reason)
				}
				wantLevel := "INFO"
				if tc.reason == emptyNoRating {
					wantLevel = "DEBUG"
				}
				if empty[0]["source"] != "imdb" || empty[0]["media_id"] != "tt1" || empty[0]["level"] != wantLevel {
					t.Errorf("empty-badge line = %v", empty[0])
				}
			}
			if got := hasMsg(lines, holdOutMsg) != nil; got != tc.heldLine {
				t.Errorf("held-out line present = %v, want %v", got, tc.heldLine)
			}
			if got := heldOutEmptyCount(health) > 0; got != tc.counted {
				t.Errorf("counted as lost = %v, want %v", got, tc.counted)
			}
		})
	}
}

func TestAnsweredAbsenceLogsNoRatingOnce(t *testing.T) {
	var buf bytes.Buffer
	src := &answersThenRefuses{name: "imdb"}
	p, health, cfg := heldOutPipeline(t, &buf, src)

	renderTitle(t, p, cfg, "tt1")

	empty := emptyLines(logLinesFrom(t, &buf))
	if len(empty) != 1 || empty[0]["empty_reason"] != emptyNoRating {
		t.Fatalf("empty-badge lines = %v, want one no_rating", empty)
	}
	if heldOutEmptyCount(health) != 0 {
		t.Error("an answered absence was counted as lost")
	}
}

func TestARatedAnswerLogsNoEmptyBadge(t *testing.T) {
	var buf bytes.Buffer
	src := &answersThenRefuses{name: "imdb", ratings: []provider.Rating{{Source: "imdb", Value: 8}}}
	p, _, cfg := heldOutPipeline(t, &buf, src)

	renderTitle(t, p, cfg, "tt1")

	if empty := emptyLines(logLinesFrom(t, &buf)); len(empty) != 0 {
		t.Fatalf("a rated answer logged an empty badge: %v", empty)
	}
}

func TestFailedFetchReasons(t *testing.T) {
	p := &Pipeline{ratings: newRatingsCache(time.Hour, nil)}
	prov := &answersThenRefuses{name: "imdb"}
	req := Request{ContentType: "movie", MediaID: "tt1"}
	cases := []struct {
		err  error
		want string
	}{
		{errors.New("boom"), emptyError},
		{&provider.RateLimitError{Source: "imdb", Status: 429}, emptyError},
		{fmt.Errorf("imdb: %w", context.DeadlineExceeded), emptyTimeout},
		{errRatingsStageDeadline, emptyTimeout},
		{fmt.Errorf("imdb: %w", provider.ErrPacerBacklog), emptyHeldOutNever},
		{provider.HTTPFault("imdb", 404), emptyNoRating},
		{provider.HTTPFault("imdb", 500), emptyError},
		{fmt.Errorf("imdb: no api key configured: %w", provider.ErrNotConfigured), emptyNotConfigured},
		{fmt.Errorf("tmdb: %w", provider.ErrEpisodeNotFound), emptyNoRating},
	}
	for _, tc := range cases {
		if got := p.emptyBadgeReason(context.Background(), prov, req, nil, tc.err); got != tc.want {
			t.Errorf("%v: reason = %q, want %q", tc.err, got, tc.want)
		}
	}
}

func TestMediUXErrorReasons(t *testing.T) {
	p := &Pipeline{ratings: newRatingsCache(time.Hour, nil)}
	req := Request{ContentType: "movie", MediaID: "tt1"}
	cases := []struct {
		name  string
		token string
		id    string
		want  string
	}{
		{"no token", "", "603", emptyNotConfigured},
		{"not a TMDB id", "token", "tt1", emptyNoRating},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prov := provider.NewMediUX(tc.token)
			_, err := prov.Fetch(context.Background(), "movie", tc.id)
			if err == nil {
				t.Fatal("setup: MediUX answered")
			}
			if got := p.emptyBadgeReason(context.Background(), prov, req, nil, err); got != tc.want {
				t.Errorf("%v: reason = %q, want %q", err, got, tc.want)
			}
		})
	}
}

func TestEmptyBadgeLineCarriesARedactedErrorOnlyForFaults(t *testing.T) {
	cases := []struct {
		name      string
		reason    string
		err       error
		wantError bool
	}{
		{"fault", emptyError, errors.New(`imdb: Get "https://api.example.com/v1?apikey=s3cret": dial tcp: refused`), true},
		{"not found", emptyNoRating, provider.HTTPFault("imdb", 404), false},
		{"not configured", emptyNotConfigured, fmt.Errorf("imdb: %w", provider.ErrNotConfigured), false},
		{"timeout", emptyTimeout, context.DeadlineExceeded, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			p := &Pipeline{logger: slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))}

			p.logEmptyBadge(context.Background(), "imdb", "tt1", tc.reason, tc.err)

			empty := emptyLines(logLinesFrom(t, &buf))
			if len(empty) != 1 {
				t.Fatalf("%d empty-badge lines, want 1", len(empty))
			}
			got, ok := empty[0]["error"].(string)
			if ok != tc.wantError {
				t.Fatalf("error attribute present = %v, want %v", ok, tc.wantError)
			}
			if ok && (strings.Contains(got, "s3cret") || strings.Contains(got, "apikey") || got == "") {
				t.Errorf("error attribute = %q, want a redacted summary", got)
			}
		})
	}
}

func TestEmptyBadgeForNoRatingIsDebugAndFaultsStayAtInfo(t *testing.T) {
	cases := []struct {
		reason string
		err    error
		want   int
	}{
		{emptyNoRating, provider.HTTPFault("imdb", 404), 0},
		{emptyError, errors.New("imdb: dial tcp: refused"), 1},
		{emptyTimeout, context.DeadlineExceeded, 1},
	}
	for _, tc := range cases {
		t.Run(tc.reason, func(t *testing.T) {
			var buf bytes.Buffer
			p := &Pipeline{logger: slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))}

			p.logEmptyBadge(context.Background(), "imdb", "tt1", tc.reason, tc.err)

			if got := len(emptyLines(logLinesFrom(t, &buf))); got != tc.want {
				t.Fatalf("%d empty-badge lines at info, want %d", got, tc.want)
			}
		})
	}
}
