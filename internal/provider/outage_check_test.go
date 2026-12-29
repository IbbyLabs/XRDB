package provider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// checkedHealth is a tracker whose omdb check gives answer, counting its calls.
func checkedHealth(answer func() error) (*HealthTracker, *breakerClock, *atomic.Int64) {
	h, clk := newClockedHealth()
	calls := &atomic.Int64{}
	h.SetOutageCheck("omdb", func(context.Context) error {
		calls.Add(1)
		return answer()
	})
	return h, clk, calls
}

// failFor sends n timeouts spread past the breaker's span.
func failFor(h *HealthTracker, clk *breakerClock, source string, n int, class CallerClass) {
	for range n {
		h.Failure(source, timedOut(), class)
		clk.advance(failureBreakerSpan / time.Duration(failureBreakerThreshold-1))
	}
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(2 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func (h *HealthTracker) streakOf(source string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.stateLocked(source).consecutiveFail
}

func (h *HealthTracker) checking(source string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.checks[source].running
}

func TestSlowTitlesDoNotPauseASourceThatAnswersItsCheck(t *testing.T) {
	h, clk, calls := checkedHealth(func() error { return nil })
	failFor(h, clk, "omdb", failureBreakerThreshold, CallerBulk)
	eventually(t, "the check to clear the streak", func() bool { return h.streakOf("omdb") == 0 })
	if h.CoolingOff("omdb", CallerBulk) || h.CoolingOff("omdb", CallerInteractive) {
		t.Error("slow titles paused a source that answered its check")
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("checks = %d, want 1", n)
	}
}

func TestAnOutagePausesTheSourceOnceItsCheckFailsToo(t *testing.T) {
	h, clk, _ := checkedHealth(func() error { return timedOut() })
	failFor(h, clk, "omdb", failureBreakerThreshold, CallerBulk)
	eventually(t, "the failed check to pause the source", func() bool { return h.CoolingOff("omdb", CallerBulk) })
	if h.CoolingOff("omdb", CallerInteractive) {
		t.Error("a sweep's failures held the source off a person")
	}
	if got := h.CooldownReason("omdb", CallerBulk); got != CooldownFailureBreaker {
		t.Errorf("reason = %q, want %q", got, CooldownFailureBreaker)
	}
}

func TestATitleMissingFromTheCheckStillCountsAsAnAnswer(t *testing.T) {
	h, clk, _ := checkedHealth(func() error { return ErrAnsweredNotFound })
	failFor(h, clk, "omdb", failureBreakerThreshold, CallerBulk)
	eventually(t, "the check to clear the streak", func() bool { return h.streakOf("omdb") == 0 })
	if h.CoolingOff("omdb", CallerBulk) {
		t.Error("a not-found answer to the check paused the source")
	}
}

// The check's title can be served upstream while every other title hangs.
func TestASourceAnsweringOnlyItsCheckIsStillPaused(t *testing.T) {
	h, clk, _ := checkedHealth(func() error { return nil })
	for i := range outageUnansweredMax - 1 {
		clk.advance(time.Second)
		h.Failure("omdb", timedOut(), CallerBulk)
		eventually(t, "any check to finish", func() bool { return !h.checking("omdb") })
		if h.CoolingOff("omdb", CallerBulk) {
			t.Fatalf("paused after %d failures, want %d", i+1, outageUnansweredMax)
		}
	}
	if !h.Failure("omdb", timedOut(), CallerBulk) || !h.CoolingOff("omdb", CallerBulk) {
		t.Errorf("failure %d in a row did not pause the source", outageUnansweredMax)
	}
}

func TestOnlyOneCheckRunsAtATimeAndAPersonsFailureWidensThePause(t *testing.T) {
	release := make(chan struct{})
	h, clk, calls := checkedHealth(func() error { <-release; return errors.New("down") })
	failFor(h, clk, "omdb", failureBreakerThreshold+3, CallerBulk)
	h.Failure("omdb", timedOut(), CallerInteractive)
	close(release)
	eventually(t, "the pause", func() bool { return h.CoolingOff("omdb", CallerInteractive) })
	if n := calls.Load(); n != 1 {
		t.Errorf("checks = %d, want 1", n)
	}
}

func TestAnAnswerDuringTheCheckOutranksIt(t *testing.T) {
	release := make(chan struct{})
	h, clk, _ := checkedHealth(func() error { <-release; return errors.New("down") })
	failFor(h, clk, "omdb", failureBreakerThreshold, CallerBulk)
	h.Success("omdb", GoodKey("omdb", "movie", "tt1"), &MediaMeta{Ratings: []Rating{{Source: "imdb", Value: 8}}})
	close(release)
	eventually(t, "the check to finish", func() bool { return !h.checking("omdb") })
	if h.CoolingOff("omdb", CallerBulk) {
		t.Error("the source was paused after it had answered")
	}
}

func TestAPanickingCheckCountsAsFailed(t *testing.T) {
	h, clk, _ := checkedHealth(func() error { panic("boom") })
	failFor(h, clk, "omdb", failureBreakerThreshold, CallerBulk)
	eventually(t, "the pause", func() bool { return h.CoolingOff("omdb", CallerBulk) })
}

func TestASourceSayingItHasNoSuchTitleEndsTheStreak(t *testing.T) {
	h, clk := newClockedHealth()
	failFor(h, clk, "trakt", failureBreakerThreshold-1, CallerInteractive)
	h.Failure("trakt", HTTPFault("trakt", http.StatusNotFound), CallerInteractive)
	clk.advance(failureBreakerSpan)
	if h.Failure("trakt", timedOut(), CallerInteractive) {
		t.Error("a streak broken by an answer still paused the source")
	}
}

func TestAMissInALocalTableLeavesTheStreakAlone(t *testing.T) {
	h, clk := newClockedHealth()
	failFor(h, clk, "simkl", failureBreakerThreshold-1, CallerInteractive)
	h.Failure("simkl", errNotFound, CallerInteractive)
	clk.advance(failureBreakerSpan)
	if !h.Failure("simkl", timedOut(), CallerInteractive) {
		t.Error("a miss that never reached the source hid an outage")
	}
}

func TestFailuresLandingDuringAPauseDoNotLengthenIt(t *testing.T) {
	h, clk := newClockedHealth()
	failFor(h, clk, "mdblist", failureBreakerThreshold, CallerInteractive)
	want := h.sources["mdblist"].cooldownUntil[CallerInteractive]
	if want.IsZero() {
		t.Fatal("setup: the source was not paused")
	}
	for range 4 {
		h.Failure("mdblist", timedOut(), CallerInteractive)
	}
	if got := h.sources["mdblist"].cooldownUntil[CallerInteractive]; !got.Equal(want) {
		t.Errorf("late failures moved the end of the pause by %s", got.Sub(want))
	}
	if n := h.sources["mdblist"].breakerTrips; n != 1 {
		t.Errorf("trips = %d, want 1", n)
	}
}

func TestOMDbIsCheckedWithAWellKnownTitle(t *testing.T) {
	var asked atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Store(r.URL.Query().Get("i"))
		_, _ = w.Write([]byte(`{"Response":"True","Ratings":[{"Source":"Internet Movie Database","Value":"9.3/10"}]}`))
	}))
	defer srv.Close()
	o := NewOMDB("k")
	o.baseURL = srv.URL
	var c OutageChecker = o
	if err := c.CheckAnswering(context.Background()); err != nil {
		t.Fatalf("CheckAnswering: %v", err)
	}
	if got := asked.Load(); got != omdbCheckTitle {
		t.Errorf("asked for %v, want %s", got, omdbCheckTitle)
	}
}

// The stage bound fires before OMDb's own timeout on a person's render.
func TestStageCutsPauseACheckedSourceInAnOutageAndNoOther(t *testing.T) {
	h, clk, _ := checkedHealth(func() error { return timedOut() })
	for range failureBreakerThreshold {
		h.NoteStageCut("omdb", CallerInteractive)
		h.NoteStageCut("wikidata", CallerInteractive)
		clk.advance(failureBreakerSpan / time.Duration(failureBreakerThreshold-1))
	}
	eventually(t, "the pause", func() bool { return h.CoolingOff("omdb", CallerInteractive) })
	if h.CoolingOff("wikidata", CallerInteractive) || h.streakOf("wikidata") != 0 {
		t.Error("our own bound counted against a source with no check")
	}
}

func TestACheckThatEndsDuringAPauseChangesNothing(t *testing.T) {
	for name, answer := range map[string]error{"failed": errors.New("down"), "passed": nil} {
		t.Run(name, func(t *testing.T) {
			release := make(chan struct{})
			h, clk, _ := checkedHealth(func() error { <-release; return answer })
			failFor(h, clk, "omdb", outageUnansweredMax, CallerBulk)
			h.mu.Lock()
			want := h.sources["omdb"].cooldownUntil[CallerBulk]
			h.mu.Unlock()
			if want.IsZero() {
				t.Fatal("setup: the source was not paused")
			}
			close(release)
			eventually(t, "the check to finish", func() bool { return !h.checking("omdb") })
			h.mu.Lock()
			defer h.mu.Unlock()
			if st := h.sources["omdb"]; !st.cooldownUntil[CallerBulk].Equal(want) || st.breakerTrips != 1 {
				t.Errorf("pause moved by %s, trips = %d, want no change and 1", st.cooldownUntil[CallerBulk].Sub(want), st.breakerTrips)
			}
		})
	}
}

func TestACheckRefusedByOurOwnQueueDecidesNothing(t *testing.T) {
	h, clk, _ := checkedHealth(func() error { return ErrPacerBacklog })
	failFor(h, clk, "omdb", failureBreakerThreshold, CallerBulk)
	eventually(t, "the check to finish", func() bool { return !h.checking("omdb") })
	if h.CoolingOff("omdb", CallerBulk) || h.streakOf("omdb") == 0 {
		t.Error("our own queue refusing the check was read as an answer from the source")
	}
}

func TestWhatCountsAsNoAnswer(t *testing.T) {
	var unreadable any
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"timeout", timedOut(), true},
		{"server error", HTTPFault("omdb", http.StatusBadGateway), true},
		{"rider on a failed batch", errWikidataBatchShared, true},
		{"the source's own upstream", ErrUpstreamUnavailable, true},
		{"a web page where JSON was due", json.Unmarshal([]byte("<html>"), &unreadable), true},
		{"a reply cut short", io.ErrUnexpectedEOF, true},
		{"an empty reply", io.EOF, true},
		{"no such title", ErrAnsweredNotFound, false},
		{"bad request", HTTPFault("omdb", http.StatusBadRequest), false},
		{"rate limit", &RateLimitError{Source: "omdb", Status: 429}, false},
		{"our own queue", ErrPacerBacklog, false},
		{"none", nil, false},
	} {
		if got := GaveNoAnswer(tc.err); got != tc.want {
			t.Errorf("%s: GaveNoAnswer = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestOwnersAreToldApartWithoutTheirKeys(t *testing.T) {
	tag := func(key string) string {
		return OwnerKeyTag(WithKeys(context.Background(), map[string]string{"omdb": key}), "omdb")
	}
	if tag("one") == "" || tag("one") == tag("two") {
		t.Errorf("tags %q and %q do not tell two owners apart", tag("one"), tag("two"))
	}
	if got := OwnerKeyTag(context.Background(), "omdb"); got != "" {
		t.Errorf("tag on the server's key = %q, want none", got)
	}
}
