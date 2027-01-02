package compose

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/provider"
)

// slowTitleKeeps is how long a render missing a badge is kept each time in a row
// its source gave no answer for the title. Past the last it keeps the normal
// lifetime. The first outlasts slowTitleReaskDelay.
var slowTitleKeeps = []time.Duration{5 * time.Minute, 20 * time.Minute, time.Hour}

const (
	// slowTitleMemory is how long a title's tries are remembered.
	slowTitleMemory = 24 * time.Hour
	// slowTitleMax bounds the titles redrawn early in a day, and so the extra
	// renders. Further ones keep the normal lifetime.
	slowTitleMax = 2000
	// slowTitleOwnedMax bounds the titles drawn with people's own keys, apart
	// from the shared ones, and slowTitleOwnerMax each key's part of it.
	slowTitleOwnedMax = 2000
	slowTitleOwnerMax = 100
	// slowTitleMinKeep floors the remainder a second render of a title is given.
	slowTitleMinKeep = time.Minute

	// slowTitleReaskDelay is how long after no answer a title is asked again.
	slowTitleReaskDelay = 3 * time.Minute
	slowTitleReaskers   = 2
	// slowTitleReasksPerDay caps the extra requests, across every source.
	slowTitleReasksPerDay = 200
)

// slowKey names a title on a source. owner is the tag of a person's own key, ""
// on the server's.
type slowKey struct {
	owner string
	title string
}

type slowTitle struct {
	tries int
	first time.Time
	until time.Time
}

// slowTitles remembers which titles a source gave no answer for, so a render
// missing one badge is redrawn soon a few times and then left alone.
type slowTitles struct {
	mu      sync.Mutex
	entries map[slowKey]*slowTitle
	// held counts the entries of each owner.
	held map[string]int
	now  func() time.Time
	// saidFull is when each limit was last reported reached.
	saidFull map[string]time.Time
}

func newSlowTitles() *slowTitles {
	return &slowTitles{entries: map[slowKey]*slowTitle{}, held: map[string]int{}, now: time.Now, saidFull: map[string]time.Time{}}
}

// note records no answer for key. keep is how long the render may be kept, zero
// for the normal lifetime, and try is the attempt this began, zero for a render
// inside one already begun.
func (s *slowTitles) note(key slowKey) (keep time.Duration, try int) {
	if s == nil {
		return 0, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	e := s.entries[key]
	if e != nil && now.Sub(e.first) >= slowTitleMemory {
		s.removeLocked(key)
		e = nil
	}
	if e == nil {
		if whose, _ := s.fullLocked(key.owner); whose != "" {
			s.sweepLocked(now)
		}
		if whose, limit := s.fullLocked(key.owner); whose != "" {
			if now.Sub(s.saidFull[whose]) >= slowTitleMemory {
				s.saidFull[whose] = now
				slog.Default().Warn("Too many slow titles today, so further pictures missing a badge keep their normal lifetime",
					"cause", "slow_title", "whose", whose, "limit", limit)
			}
			return 0, 0
		}
		e = &slowTitle{first: now}
		s.entries[key] = e
		s.held[key.owner]++
	}
	if left := e.until.Sub(now); left > 0 {
		return max(left, slowTitleMinKeep), 0
	}
	if e.tries >= len(slowTitleKeeps) {
		return 0, 0
	}
	keep = slowTitleKeeps[e.tries]
	e.tries++
	e.until = now.Add(keep)
	return keep, e.tries
}

// answered forgets key once its source answers for it.
func (s *slowTitles) answered(key slowKey) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.removeLocked(key)
	s.mu.Unlock()
}

func (s *slowTitles) removeLocked(key slowKey) {
	if s.entries[key] == nil {
		return
	}
	delete(s.entries, key)
	if s.held[key.owner]--; s.held[key.owner] == 0 {
		delete(s.held, key.owner)
	}
}

// fullLocked names the limit that leaves no room for another title of owner's,
// or "" when there is room.
func (s *slowTitles) fullLocked(owner string) (whose string, limit int) {
	switch shared := s.held[""]; {
	case owner == "" && shared >= slowTitleMax:
		return "shared", slowTitleMax
	case owner != "" && s.held[owner] >= slowTitleOwnerMax:
		return "one_owner", slowTitleOwnerMax
	case owner != "" && len(s.entries)-shared >= slowTitleOwnedMax:
		return "all_owners", slowTitleOwnedMax
	}
	return "", 0
}

func (s *slowTitles) sweepLocked(now time.Time) {
	for k, e := range s.entries {
		if now.Sub(e.first) >= slowTitleMemory {
			s.removeLocked(k)
		}
	}
}

// gaveNoAnswer reports whether err left this render without an answer about the
// title. A cancelled fetch counts when the reader who left was not this one's.
func gaveNoAnswer(ctx context.Context, err error) bool {
	if err == nil || errors.Is(err, provider.ErrRateLimited) {
		return false
	}
	if isRatingsTimeout(err) {
		return true
	}
	if errors.Is(err, context.Canceled) {
		return renderContext(ctx).Err() == nil
	}
	return provider.GaveNoAnswer(err)
}

// leftABadgeMissing reports whether prov supplies a wanted badge that nothing
// else on the render did. noAwards is a wanted awards badge still without one.
func leftABadgeMissing(prov provider.Provider, wanted, seen map[string]bool, noAwards bool) bool {
	if noAwards && providesAwards(prov) {
		return true
	}
	s, ok := prov.(provider.RatingSourcer)
	if !ok {
		return true
	}
	for _, src := range s.RatingSources() {
		if wanted[strings.ToLower(src)] && !seen[src] {
			return true
		}
	}
	return false
}

// noteSlowTitle shortens how long this render is kept and, on a source with an
// outage check, asks for the title once more in the background.
func (p *Pipeline) noteSlowTitle(ctx context.Context, prov provider.Provider, req Request, artwork *provider.MediaMeta) {
	keep, try := p.slow.note(slowTitleKey(ctx, prov, req))
	faultRetryFrom(ctx).noteSlow(keep)
	if try == 0 {
		return
	}
	p.log().InfoContext(ctx, "A source gave no answer for a title, so its picture is kept only briefly",
		"id", logging.RequestID(ctx), "source", prov.Name(), "cause", "slow_title",
		"media_id", req.MediaID, "try", try, "kept_for_ms", keep.Milliseconds(),
		"reask", p.queueReask(ctx, prov, req, artwork))
}

// slowTitleKey keeps each owner's own key apart from the others and the shared one.
func slowTitleKey(ctx context.Context, prov provider.Provider, req Request) slowKey {
	return slowKey{
		owner: provider.OwnerKeyTag(ctx, prov.Name()),
		title: ratingsKey(prov.Name(), req.ContentType, ratingsCacheID(ctx, prov, req.MediaID)),
	}
}

// isReask reports whether err is a background fetch finding a title still slow.
// Those were picked for being slow, so they say nothing about the source.
func isReask(ctx context.Context, prov provider.Provider, err error) bool {
	_, checked := prov.(provider.OutageChecker)
	return checked && provider.IsBackground(ctx) && gaveNoAnswer(ctx, err)
}

func (p *Pipeline) queueReask(ctx context.Context, prov provider.Provider, req Request, artwork *provider.MediaMeta) string {
	if _, ok := prov.(provider.OutageChecker); !ok || p.reask == nil || p.ratings == nil {
		return backfillOff
	}
	if provider.HasOwnerKey(ctx, prov.Name()) {
		return backfillOwnerKeyed
	}
	return p.reask.enqueue(newBackfillItem(ctx, prov, req, artwork))
}
