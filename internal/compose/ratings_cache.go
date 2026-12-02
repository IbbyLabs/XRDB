package compose

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"xrdb_rewrite/internal/atomicfile"

	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/provider"
)

// DefaultRatingsCacheTTL is how long a source's answer for one title stands in
// for another fetch of the same title. A server replaces this at startup with
// XRDB_RATINGS_CACHE_TTL_HOURS, whose own default is 24h, so this value binds
// only a pipeline built without SetRatingsCacheTTL.
const DefaultRatingsCacheTTL = 6 * time.Hour

// PartialRatingsCacheTTL is how long an answer stands when it carries fewer
// sources than the same title carried before. A metered source that has spent
// its allowance drops sources without failing, so the thin answer is cached
// briefly and re-asked rather than held for the full term.
const PartialRatingsCacheTTL = 10 * time.Minute

// AbsentRatingsCacheTTL is how long an answer carrying no ratings stands. Most
// titles genuinely have no score on most sources, and re-asking for an absence
// on every render is what fills the pacing queue. Short because no absence has
// ever been stored, so there is nothing to argue a longer term from, and an
// absence that later becomes a rating is the case that costs a reader a badge.
const AbsentRatingsCacheTTL = 30 * time.Minute

// absentHoldLadder is the term for an absence by how many absences in a row the
// source has given for the title, the first taking AbsentRatingsCacheTTL.
var absentHoldLadder = []time.Duration{AbsentRatingsCacheTTL, 6 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour}

// absentHoldCap bounds the ladder for every source not in absentHoldUncapped.
const absentHoldCap = 24 * time.Hour

// absentHoldUncapped are sources that climb the whole ladder. Measured to 16
// Oct 2026, none of wikidata's absences later turned into a rating.
var absentHoldUncapped = map[string]bool{"wikidata": true}

// absentStreakMemory is how long a streak outlives its last absence: the
// longest hold plus a day to ask again.
const absentStreakMemory = 8 * 24 * time.Hour

// absentStreakMax bounds the streak records kept beside the entries.
const absentStreakMax = 200_000

// absentStreak is a title's run of absences from one source. It is kept apart
// from the entries so eviction and restarts do not reset it.
type absentStreak struct {
	N  int       `json:"n"`
	At time.Time `json:"at"`
}

// roomForStreakLocked reports whether a new streak record fits, first dropping
// records past absentStreakMemory when the map is full.
func (c *ratingsCache) roomForStreakLocked() bool {
	if len(c.streaks) < absentStreakMax {
		return true
	}
	if time.Since(c.streakSweptAt) < time.Minute {
		return false
	}
	c.streakSweptAt = time.Now()
	for k, rec := range c.streaks {
		if time.Since(rec.At) >= absentStreakMemory {
			delete(c.streaks, k)
		}
	}
	return len(c.streaks) < absentStreakMax
}

// typelessRatingSources answer by IMDb id alone, so their answers are keyed
// without the content type.
var typelessRatingSources = map[string]bool{"wikidata": true}

// ratingsKey is the cache and health key for one source's answer about a title.
func ratingsKey(source, contentType, id string) string {
	if typelessRatingSources[source] {
		contentType = ""
	}
	return provider.GoodKey(source, contentType, id)
}

// absentHold is the term for the streak-th consecutive absence, counting from 0.
func absentHold(source string, streak int) time.Duration {
	if streak < 0 {
		streak = 0
	}
	if streak >= len(absentHoldLadder) {
		streak = len(absentHoldLadder) - 1
	}
	hold := absentHoldLadder[streak]
	if !absentHoldUncapped[source] && hold > absentHoldCap {
		hold = absentHoldCap
	}
	return hold
}

// ratingsAnswerFreshness is how recently a source must have produced ratings for
// a content type before an absence from it is believed. It bounds the damage of
// a scrape breaking: absences are trusted for at most this long past the
// source's last real answer, whatever term they were stored for.
//
// It must outlast the gap between fetched rated answers; a cache hit never counts as one.
func ratingsAnswerFreshness(source string) time.Duration {
	if d, ok := ratingsAnswerFreshnessBySource[source]; ok {
		return d
	}
	return 15 * time.Minute
}

var ratingsAnswerFreshnessBySource = map[string]time.Duration{"wikidata": 6 * time.Hour}

func keySource(key string) string {
	source, _, _ := provider.SplitGoodKey(key)
	return source
}

// ratingsRefreshAheadFrac is how much of an entry's term is spent in its refresh
// window. Inside it a render is served the remembered answer and a fetch runs
// behind it, so the next render does not wait on the source. A fraction rather
// than a duration because the term is configurable.
const ratingsRefreshAheadFrac = 0.1

// ratingsRefreshTimeout bounds a refresh nobody is waiting on.
const ratingsRefreshTimeout = 30 * time.Second

// ratingsCacheMax bounds the number of remembered answers. An answer is one
// source for one title, so the title coverage is this divided by the number of
// sources a config asks for: 3.63 on 2026-08-27, counted over the 73,988 answers
// then resident, giving room for about 110,000 titles at 400,000.
//
// FR-210's per-source terms project about 218,000 resident from the 178,667 live
// on 2026-11-28, and at most 337,000 if no title is asked for twice within its
// new term. The bound is 600,000, which puts that worst case at 56% of it. An
// entry measured 1,079 bytes of heap, so a full cache is about 650 MB.
//
// Recount before relying on it. The figure moves with which sources configs ask
// for, and the ratio is what turns this bound into a title count.
const ratingsCacheMax = 600_000

// ratingsCache remembers what a source said about a title.
//
// A render is cached under its whole config, but ratings depend only on the
// title, so the same title under two configs used to cost two fetches of the
// same data. Several of these sources meter by the request and one of them
// meters by the day, which makes the duplicate fetch the expensive kind of
// waste. Concurrent misses for one key share a single fetch, so a catalogue
// opening on twenty copies of a title still asks once.
type ratingsCache struct {
	ttl time.Duration
	// path is where the remembered answers are kept across restarts. The render
	// cache is already two-tier; this one was memory-only, so every restart threw
	// away a quarter of a day of metered lookups and paid for them again. Empty
	// disables persistence.
	path string

	logger *slog.Logger

	// answering reports whether a source has produced ratings for a content type
	// within the given window. Nil means absences are never remembered, which is
	// the behaviour before this existed.
	answering func(source, contentType string, within time.Duration) bool

	mu       sync.Mutex
	entries  map[string]ratingsEntry
	inflight map[string]*ratingsCall
	streaks  map[string]absentStreak
	// streakSweptAt is when full-map streak expiry last ran.
	streakSweptAt time.Time
	// absences counts what happened to empty answers per source since the last report.
	absences map[string]*absenceCounts
	// usage counts lookups and evictions since the last report.
	usage ratingsCacheUsage
}

// ratingsCacheUsage is the cache's lookups and evictions over a reporting window.
type ratingsCacheUsage struct {
	// Hits are lookups answered from a live entry.
	Hits int
	// Misses are lookups that fetched or joined a fetch.
	Misses int
	// EvictedExpired and EvictedLive are entries dropped at the cap.
	EvictedExpired int
	EvictedLive    int
}

// RatingsCacheReport is the cache's state and its usage since the previous report.
type RatingsCacheReport struct {
	Entries int
	Cap     int
	ratingsCacheUsage
}

// HitRate is the share of lookups answered from memory, zero with no lookups.
func (r RatingsCacheReport) HitRate() float64 {
	if n := r.Hits + r.Misses; n > 0 {
		return float64(r.Hits) / float64(n)
	}
	return 0
}

// takeUsage returns the usage since the last call and starts a new window.
func (c *ratingsCache) takeUsage() RatingsCacheReport {
	if c == nil {
		return RatingsCacheReport{Cap: ratingsCacheMax}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := RatingsCacheReport{Entries: len(c.entries), Cap: ratingsCacheMax, ratingsCacheUsage: c.usage}
	c.usage = ratingsCacheUsage{}
	return out
}

// absenceCounts is one source's empty answers over a reporting window.
type absenceCounts struct {
	// Remembered is an empty answer stored as an absence.
	Remembered int
	// Declined is an empty answer not stored: the source had produced no rating recently.
	Declined int
	// Served is a render answered from a remembered absence.
	Served int
	// Distrusted is a live absence refetched because the source had produced no rating recently.
	Distrusted int
	// Unheld is a fetch for a key whose streak says it should still be held but has no live entry.
	Unheld int
	// Refreshed is a refresh-ahead fetch behind an absence near its expiry.
	Refreshed int
}

func (c *ratingsCache) countAbsenceLocked(key string, bump func(*absenceCounts)) {
	source, _, _ := provider.SplitGoodKey(key)
	if c.absences == nil {
		c.absences = make(map[string]*absenceCounts)
	}
	n := c.absences[source]
	if n == nil {
		n = &absenceCounts{}
		c.absences[source] = n
	}
	bump(n)
}

// takeAbsenceCounts returns the counts since the last call and starts a new window.
func (c *ratingsCache) takeAbsenceCounts() map[string]absenceCounts {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]absenceCounts, len(c.absences))
	for source, n := range c.absences {
		out[source] = *n
	}
	c.absences = nil
	return out
}

func isAbsence(meta *provider.MediaMeta) bool { return meta != nil && len(meta.Ratings) == 0 }

// heldByStreakLocked reports whether key's last absence is still inside its hold.
func (c *ratingsCache) heldByStreakLocked(key string) bool {
	rec, ok := c.streaks[key]
	if !ok {
		return false
	}
	source, _, _ := provider.SplitGoodKey(key)
	return time.Since(rec.At) < absentHold(source, rec.N)
}

// storable reports whether an answer is worth remembering. An answer carrying
// ratings always is. An empty one is only worth remembering while the source is
// demonstrably producing ratings for this content type: a broken scrape answers
// empty for everything, and remembering that would pin its outage.
func (c *ratingsCache) storable(key string, meta *provider.MediaMeta) bool {
	if meta == nil {
		return false
	}
	if len(meta.Ratings) > 0 {
		return true
	}
	if c.answering == nil {
		return false
	}
	source, contentType, _ := provider.SplitGoodKey(key)
	return c.answering(source, contentType, ratingsAnswerFreshness(source))
}

// trusted reports whether a live entry may still be served. A remembered
// absence is re-checked against the source's current state, so the exposure
// after a scrape breaks is how long it takes to notice rather than the term the
// entry was written for.
func (c *ratingsCache) trusted(key string, e ratingsEntry) bool {
	if e.Meta == nil || len(e.Meta.Ratings) > 0 {
		return true
	}
	return c.storable(key, e.Meta)
}

func (c *ratingsCache) log() *slog.Logger {
	if c == nil || c.logger == nil {
		return slog.Default()
	}
	return c.logger
}

type ratingsEntry struct {
	Meta      *provider.MediaMeta `json:"meta"`
	ExpiresAt time.Time           `json:"expiresAt"`
	// TTL is the term this entry was stored for. The age rule and the partial
	// rule both move it away from the cache's base, and the refresh-ahead window
	// is a fraction of the entry's own term rather than the base's. Absent on an
	// entry written before this field, which reads as the base.
	TTL time.Duration `json:"ttl,omitempty"`
	// AbsentStreak counts the absences before this one with no rating between.
	AbsentStreak int `json:"absentStreak,omitempty"`
}

type ratingsCall struct {
	done     chan struct{}
	meta     *provider.MediaMeta
	complete bool
	err      error
}

func newRatingsCache(ttl time.Duration, logger *slog.Logger) *ratingsCache {
	if ttl <= 0 {
		ttl = DefaultRatingsCacheTTL
	}
	return &ratingsCache{
		ttl:      ttl,
		logger:   logger,
		entries:  make(map[string]ratingsEntry),
		inflight: make(map[string]*ratingsCall),
		streaks:  make(map[string]absentStreak),
	}
}

// peek returns a live remembered answer for key without fetching one.
//
// The hold-out path needs this: it cannot call do, because do fetches on a miss
// and the source it would fetch from is the one being held out. It also does not
// refresh ahead, for the same reason.
//
// The trusted guard comes across unchanged, so a remembered empty is believed
// only while the source is demonstrably answering for that kind of title. During
// an outage it is not, which is the case this is reached in, so an absence is
// declined and only a real answer is served.
func (c *ratingsCache) peek(key string) (*provider.MediaMeta, time.Duration, bool) {
	if c == nil {
		return nil, 0, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || !time.Now().Before(e.ExpiresAt) || !c.trusted(key, e) {
		return nil, 0, false
	}
	if isAbsence(e.Meta) {
		c.countAbsenceLocked(key, func(n *absenceCounts) { n.Served++ })
	}
	term := e.TTL
	if term <= 0 {
		term = c.ttl
	}
	return e.Meta, time.Since(e.ExpiresAt.Add(-term)), true
}

// ratingsStaleServeMax is how long past its term a remembered rating may still
// be served while its source is held out.
const ratingsStaleServeMax = 30 * 24 * time.Hour

// staleServable reports whether e is an expired rating still inside
// ratingsStaleServeMax. Absences are never served stale.
func staleServable(e ratingsEntry, now time.Time) bool {
	return e.Meta != nil && len(e.Meta.Ratings) > 0 &&
		!now.Before(e.ExpiresAt) && now.Sub(e.ExpiresAt) < ratingsStaleServeMax
}

// peekStale returns an expired remembered rating for a hold-out that found no
// live one: its age since it was stored, and how long ago it expired.
func (c *ratingsCache) peekStale(key string) (*provider.MediaMeta, time.Duration, time.Duration, bool) {
	if c == nil {
		return nil, 0, 0, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	now := time.Now()
	if !ok || !staleServable(e, now) || !c.trusted(key, e) {
		return nil, 0, 0, false
	}
	term := e.TTL
	if term <= 0 {
		term = c.ttl
	}
	return e.Meta, now.Sub(e.ExpiresAt.Add(-term)), now.Sub(e.ExpiresAt), true
}

// do returns the remembered answer for key, or runs fetch to produce one.
// Only successful answers carrying ratings are remembered: a failure is the
// case the health tracker's fallback exists for, and caching an empty answer
// would hold a source's outage past its end.
//
// fetch reports whether the answer is complete. An incomplete one is still
// remembered, because re-asking on every render is what exhausts the allowance
// in the first place, but it takes the shorter term.
func (c *ratingsCache) do(ctx context.Context, key string, age titleAge, fetch ratingsFetch) (*provider.MediaMeta, error) {
	if c == nil {
		meta, _, err := fetch(ctx)
		return meta, err
	}

	c.mu.Lock()
	e, ok := c.entries[key]
	live := ok && time.Now().Before(e.ExpiresAt)
	if live && c.trusted(key, e) {
		c.usage.Hits++
		if isAbsence(e.Meta) {
			c.countAbsenceLocked(key, func(n *absenceCounts) { n.Served++ })
		}
		c.refreshAheadLocked(ctx, key, e, age, fetch)
		c.mu.Unlock()
		return e.Meta, nil
	}
	c.usage.Misses++
	if _, joining := c.inflight[key]; !joining {
		switch {
		case live && isAbsence(e.Meta):
			c.countAbsenceLocked(key, func(n *absenceCounts) { n.Distrusted++ })
		case !live && c.heldByStreakLocked(key):
			c.countAbsenceLocked(key, func(n *absenceCounts) { n.Unheld++ })
		}
	}
	if call, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		c.log().DebugContext(ctx, "Joined a ratings fetch already in flight", "key", key)
		select {
		case <-call.done:
			return call.meta, call.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	call := &ratingsCall{done: make(chan struct{})}
	c.inflight[key] = call
	c.mu.Unlock()

	call.meta, call.complete, call.err = safeFetch(ctx, fetch)

	c.mu.Lock()
	delete(c.inflight, key)
	if call.err == nil && c.storable(key, call.meta) {
		c.storeLocked(key, call.meta, call.complete, age)
		if call.meta != nil && len(call.meta.Ratings) == 0 {
			c.countAbsenceLocked(key, func(n *absenceCounts) { n.Remembered++ })
			c.log().DebugContext(ctx, "Remembered an empty ratings answer", "key", key)
		}
	} else if call.err == nil && call.meta != nil && len(call.meta.Ratings) == 0 {
		c.countAbsenceLocked(key, func(n *absenceCounts) { n.Declined++ })
		c.log().DebugContext(ctx, "Did not remember an empty ratings answer: the source has not answered with ratings for this content type recently",
			"key", key, "freshness", ratingsAnswerFreshness(keySource(key)))
	}
	c.mu.Unlock()

	close(call.done)
	return call.meta, call.err
}

// ratingsFetch asks a source for a title. It takes a context because a refresh
// runs after the request that triggered it has gone, and cannot use that
// request's.
type ratingsFetch func(context.Context) (*provider.MediaMeta, bool, error)

// refreshAheadLocked starts a fetch behind a still-valid entry that is close to
// expiring. Called with c.mu held.
//
// The refresh takes the caller's context values and not its cancellation: the
// render that triggered it returns immediately, and a refresh on that context
// would be cancelled before it reached the source.
func (c *ratingsCache) refreshAheadLocked(ctx context.Context, key string, e ratingsEntry, age titleAge, fetch ratingsFetch) {
	term := e.TTL
	if term <= 0 {
		term = c.ttl
	}
	window := time.Duration(float64(term) * ratingsRefreshAheadFrac)
	if window <= 0 || time.Until(e.ExpiresAt) > window {
		return
	}
	if _, running := c.inflight[key]; running {
		return
	}
	if isAbsence(e.Meta) {
		c.countAbsenceLocked(key, func(n *absenceCounts) { n.Refreshed++ })
	}
	call := &ratingsCall{done: make(chan struct{})}
	c.inflight[key] = call
	go c.runRefresh(ctx, key, age, call, fetch)
}

func (c *ratingsCache) runRefresh(ctx context.Context, key string, age titleAge, call *ratingsCall, fetch ratingsFetch) {
	defer close(call.done)
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), ratingsRefreshTimeout)
	defer cancel()

	call.meta, call.complete, call.err = safeFetch(rctx, fetch)
	// A refresh runs off the render path, so its refusal reaches no hold-out
	// line and no counter. Unlogged it is spend and contention with no trace.
	if call.err != nil {
		source, contentType, id := provider.SplitGoodKey(key)
		c.log().WarnContext(rctx, "A ratings refresh did not answer; the remembered answer still stands",
			"triggered_by", logging.RequestID(rctx), "source", source,
			"content_type", contentType, "media_id", id,
			"gate", provider.HoldOutGate(call.err),
			"outcome", outcomeRefreshHeldOut,
			"caller_class", provider.CallerClassFrom(rctx).String(),
			"error", call.err)
	}

	c.mu.Lock()
	delete(c.inflight, key)
	if call.err == nil && c.storable(key, call.meta) {
		c.storeLocked(key, call.meta, call.complete, age)
		if call.meta != nil && len(call.meta.Ratings) == 0 {
			c.countAbsenceLocked(key, func(n *absenceCounts) { n.Remembered++ })
			c.log().DebugContext(ctx, "Remembered an empty ratings answer", "key", key)
		}
	} else if call.err == nil && call.meta != nil && len(call.meta.Ratings) == 0 {
		c.countAbsenceLocked(key, func(n *absenceCounts) { n.Declined++ })
		c.log().DebugContext(ctx, "Did not remember an empty ratings answer: the source has not answered with ratings for this content type recently",
			"key", key, "freshness", ratingsAnswerFreshness(keySource(key)))
	}
	c.mu.Unlock()
}

// ageTier is the term multiplier for a title at least olderThanYears old.
type ageTier struct {
	olderThanYears int
	multiplier     int
}

// ratingsAgeTTLTiers scale the term by how long ago a title came out, oldest
// first. A score moves most in the months after release and barely at all years
// later, so the answer that changes least is kept longest and the most
// expensive part of a render is paid for less often.
//
// Eviction takes the entries closest to expiry, which are the 1x tier, so cap
// pressure falls on the newest titles.
var ratingsAgeTTLTiers = []ageTier{
	{olderThanYears: 10, multiplier: 8},
	{olderThanYears: 3, multiplier: 6},
	{olderThanYears: 1, multiplier: 4},
}

// sourceAgeTTLTiers replace ratingsAgeTTLTiers for the sources whose scores
// were measured to move less (FR-210: 30 days of score movement to
// 2026-11-28). Multipliers read as days at the default 24h base.
var sourceAgeTTLTiers = map[string][]ageTier{
	"omdb":       {{olderThanYears: 3, multiplier: 30}, {olderThanYears: 1, multiplier: 14}, {olderThanYears: 0, multiplier: 3}},
	"mal":        {{olderThanYears: 1, multiplier: 14}, {olderThanYears: 0, multiplier: 2}},
	"kitsu":      {{olderThanYears: 1, multiplier: 14}, {olderThanYears: 0, multiplier: 2}},
	"anilist":    {{olderThanYears: 1, multiplier: 14}},
	"filmweb":    {{olderThanYears: 6, multiplier: 21}, {olderThanYears: 3, multiplier: 14}, {olderThanYears: 1, multiplier: 7}},
	"imdb_local": {{olderThanYears: 6, multiplier: 21}, {olderThanYears: 3, multiplier: 14}, {olderThanYears: 1, multiplier: 7}},
}

// ratingsReleaseWindow is how long after release a source's answer takes the
// base term whatever its tiers say. Known only by year, a title from the
// current year counts as inside it.
var ratingsReleaseWindow = map[string]time.Duration{
	"omdb": 30 * 24 * time.Hour,
}

// settledRatingsTTL is the term for a present answer from a source whose scores
// are critic aggregates fixed once reviews are in. Wikidata supplies only Rotten
// Tomatoes and Metacritic. Absences take absentHold.
var settledRatingsTTL = map[string]time.Duration{
	"wikidata": 25 * 24 * time.Hour,
}

// titleAge is what the store decision knows about when a title came out. The
// date is preferred and the year is the fallback, because most sources report
// only a year.
type titleAge struct {
	year int
	date string
	// current counts a series still airing as this year's, with date its latest
	// episode.
	current bool
}

// airingWindow is how recent a series' latest episode must be for it to count
// as still airing.
const airingWindow = 60 * 24 * time.Hour

// ratingsTitleAge is the age a rating term is decided on, from the render's
// metadata. A series with an episode inside airingWindow or one scheduled is
// this year's, dated from its latest episode.
func ratingsTitleAge(artwork *provider.MediaMeta, now time.Time) titleAge {
	if artwork == nil {
		return titleAge{}
	}
	last, hasLast := parseReleaseDate(artwork.LastAirDate)
	if (hasLast && now.Sub(last) < airingWindow) || artwork.NextEpisode {
		age := titleAge{year: now.Year(), current: true}
		if hasLast {
			age.date = last.Format("2006-01-02")
		}
		return age
	}
	return titleAge{year: artwork.Year, date: artwork.ReleaseDate}
}

// ageScaledTTL returns source's term for an answer about a title released on
// date, in YYYY-MM-DD form, falling back to year when there is no date. Year
// zero takes the base term, as does a release in the future.
//
// A whole-year age moves a December release into the next tier on 1 January,
// thirteen days after it came out, which is when a score is still moving.
func ageScaledTTL(base time.Duration, source string, age titleAge) time.Duration {
	tiers := ratingsAgeTTLTiers
	if own, ok := sourceAgeTTLTiers[source]; ok {
		tiers = own
	}
	if window, ok := ratingsReleaseWindow[source]; ok && insideReleaseWindow(age, window) {
		return base
	}
	if age.current {
		return termFor(base, 0, tiers)
	}
	if years, ok := yearsSince(age.date); ok {
		return termFor(base, years, tiers)
	}
	if age.year <= 0 {
		return base
	}
	return termFor(base, time.Now().Year()-age.year, tiers)
}

// insideReleaseWindow reports whether a title came out less than window ago.
func insideReleaseWindow(age titleAge, window time.Duration) bool {
	if released, ok := parseReleaseDate(age.date); ok {
		return time.Since(released) < window
	}
	return age.year > 0 && age.year >= time.Now().Year()
}

func parseReleaseDate(date string) (time.Time, bool) {
	if len(date) < 10 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", date[:10])
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// yearsSince is whole years elapsed since date. Not ok when the date is absent
// or unparseable, so the caller falls back to the year.
func yearsSince(date string) (int, bool) {
	t, ok := parseReleaseDate(date)
	if !ok {
		return 0, false
	}
	now := time.Now()
	age := now.Year() - t.Year()
	if now.YearDay() < t.YearDay() {
		age--
	}
	return age, true
}

func termFor(base time.Duration, age int, tiers []ageTier) time.Duration {
	for _, tier := range tiers {
		if age >= tier.olderThanYears {
			return base * time.Duration(tier.multiplier)
		}
	}
	return base
}

// storeLocked remembers an answer. Called with c.mu held.
//
// The age comes from the artwork metadata; the rating answer it is backfilled
// from usually carries no year. Measured on production 2026-09-04: of the
// 72,628 entries recording a term, 81.3% took a scaled one.
func (c *ratingsCache) storeLocked(key string, meta *provider.MediaMeta, complete bool, age titleAge) {
	if len(c.entries) >= ratingsCacheMax {
		c.evictLocked()
	}
	if age.year <= 0 && meta != nil {
		age.year = meta.Year
	}
	if age.date == "" && meta != nil {
		age.date = meta.ReleaseDate
	}
	// The age rule decides how long a full answer is worth keeping; the partial
	// rule decides that a thin one is not. The thin case wins, so an answer
	// missing a source because an allowance ran out is re-asked in minutes
	// rather than pinned for days by the title being old.
	source, _, _ := provider.SplitGoodKey(key)
	ttl := ageScaledTTL(c.ttl, source, age)
	if settled, ok := settledRatingsTTL[source]; ok && settled > ttl {
		ttl = settled
	}
	if !complete && PartialRatingsCacheTTL < ttl {
		ttl = PartialRatingsCacheTTL
	}
	// An absence carries no sources, so the partial rule cannot see it and the
	// age rule would give the newest titles the longest term. Absences skew
	// towards new titles, so both are wrong for it.
	streak := 0
	if meta == nil || len(meta.Ratings) == 0 {
		if rec, ok := c.streaks[key]; ok && time.Since(rec.At) < absentStreakMemory {
			streak = rec.N + 1
		}
		if _, known := c.streaks[key]; known || c.roomForStreakLocked() {
			c.streaks[key] = absentStreak{N: streak, At: time.Now()}
		}
		ttl = absentHold(source, streak)
	} else {
		delete(c.streaks, key)
	}
	if prev, ok := c.entries[key]; ok && prev.Meta != nil && meta != nil && len(meta.Ratings) > 0 {
		if len(prev.Meta.Ratings) == 0 {
			// The term for an absence has to come from somewhere, and nothing has
			// ever stored one. This line is that measurement.
			_, contentType, id := provider.SplitGoodKey(key)
			c.log().Info("A remembered absence turned into a rating",
				"source", source, "content_type", contentType, "media_id", id,
				"absent_for_ms", time.Since(prev.ExpiresAt.Add(-prev.TTL)).Milliseconds(),
				"term_ms", prev.TTL.Milliseconds(),
				"absent_streak", prev.AbsentStreak)
		} else {
			// FR-210. How far the score moved over a known interval, which is
			// what the age multipliers should be derived from and what nothing
			// has ever recorded.
			sampleScoreMovement(key, prev, meta, age)
		}
	}
	c.entries[key] = ratingsEntry{Meta: meta, ExpiresAt: time.Now().Add(ttl), TTL: ttl, AbsentStreak: streak}
}

// Len reports how many answers are held, for the admin surface.
func (c *ratingsCache) Len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// evictLocked makes room at the cap. Expired entries that cannot be served stale
// go first; if that is not enough, the entries closest to expiry go next, which
// takes stale ones before live ones. Dropping the whole map instead meant
// crossing the cap refetched every title still in use, in one burst, against
// sources that meter by the request.
func (c *ratingsCache) evictLocked() {
	now := time.Now()
	before := len(c.entries)
	for k, e := range c.entries {
		if now.After(e.ExpiresAt) && !staleServable(e, now) {
			delete(c.entries, k)
		}
	}
	expired := before - len(c.entries)
	c.usage.EvictedExpired += expired
	if len(c.entries) < ratingsCacheMax {
		c.log().Info("The ratings cache reached its cap and dropped expired answers",
			"cap", ratingsCacheMax, "dropped_expired", expired, "entries", len(c.entries))
		return
	}
	type aged struct {
		key string
		at  time.Time
	}
	all := make([]aged, 0, len(c.entries))
	for k, e := range c.entries {
		all = append(all, aged{k, e.ExpiresAt})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].at.Before(all[j].at) })
	// Absences low on the hold ladder are nearest expiry and evicted first.
	//
	// A tenth at a time, so the cap is not hit again on the very next write.
	drop := len(all)/10 + 1
	stale := 0
	for i := 0; i < drop; i++ {
		if now.After(all[i].at) {
			stale++
		}
		delete(c.entries, all[i].key)
	}
	live := drop - stale
	c.usage.EvictedExpired += stale
	c.usage.EvictedLive += live
	c.log().Warn("The ratings cache reached its cap and dropped the answers closest to expiry",
		"cap", ratingsCacheMax, "dropped_expired", expired, "dropped_stale", stale,
		"dropped_live", live, "entries", len(c.entries))
}

// ratingsCacheFile is the name the snapshot takes inside the cache directory.
const ratingsCacheFile = "ratings-cache.json"

// ratingsCacheShape versions the stored MediaMeta shape itself. Bump it only
// when a field a render reads is added or removed, because every remembered
// answer is discarded when it moves.
// (2: added Awards and Stinger. 3: awards win/nominate parser fix.
// 4: MDBList TMDB and Metacritic user scale fix.
// 5: MDBList metacriticuser source key was being dropped.)
//
// Per-source reading changes live in ratingsSourceShape below, not here. A file
// written before that existed carries no source versions, so it reads as 0 and
// only the sources that have since moved are dropped.
const ratingsCacheShape = 5

// ratingsSourceShape versions how one source's answer is read. A parser fix
// touches one source, so bumping its number discards that source's entries and
// leaves every other source's alone. Before this, fixing MDBList's Metacritic
// spelling threw away IMDb, Trakt and Cinemeta too, and each full repopulation
// is paid for against the source that meters by the day.
//
// A source absent from this map is version 0 and is never invalidated here.
var ratingsSourceShape = map[string]int{
	// 1: TMDB and Metacritic user read on the wrong scale, and the
	// metacriticuser key was dropped entirely.
	// 2: batched answers carried Letterboxd out of 10 and were doubled.
	"mdblist": 2,
	// 1: the display string was not kept, so the badge drew N/A; and the
	// Rotten Tomatoes average of rated reviews was taken where the tomatometer
	// belongs. A remembered answer carries both faults.
	"wikidata": 1,
}

// ratingsSnapshot is the on-disk form: the shape version, the per-source
// versions the entries were written under, and the entries.
type ratingsSnapshot struct {
	Shape        int                     `json:"shape"`
	SourceShapes map[string]int          `json:"sourceShapes,omitempty"`
	Entries      map[string]ratingsEntry `json:"entries"`
	Streaks      map[string]absentStreak `json:"streaks,omitempty"`
}

// sourceOfRatingsKey reads the source back off a cache key, which
// provider.GoodKey builds as "source|mediaType|id".
func sourceOfRatingsKey(key string) string {
	if i := strings.IndexByte(key, '|'); i > 0 {
		return key[:i]
	}
	return ""
}

// load reads a previous snapshot, discarding anything expired past serving. A
// missing or unreadable file is not an error: the cache simply starts empty.
func (c *ratingsCache) load(logger *slog.Logger) {
	if c == nil || c.path == "" {
		return
	}
	if logger == nil {
		logger = c.log()
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	var snap ratingsSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		logger.Warn("Could not read the remembered ratings; starting empty",
			"path", c.path, "error", err)
		return
	}
	if snap.Shape != ratingsCacheShape {
		// A different shape means the entries were fetched by code that read a
		// different MediaMeta; discard them rather than serve titles with a new
		// field silently empty.
		logger.Info("Discarded remembered ratings from an older shape",
			"stored_shape", snap.Shape, "current_shape", ratingsCacheShape)
		return
	}
	now := time.Now()
	stale := 0
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, e := range snap.Entries {
		if e.Meta == nil || (!now.Before(e.ExpiresAt) && !staleServable(e, now)) {
			continue
		}
		// Only the sources whose reading changed are dropped; the rest of the
		// file is still good and re-fetching it costs a metered lookup.
		src := sourceOfRatingsKey(k)
		if snap.SourceShapes[src] != ratingsSourceShape[src] {
			stale++
			continue
		}
		c.entries[k] = e
	}
	for k, rec := range snap.Streaks {
		if now.Sub(rec.At) < absentStreakMemory {
			c.streaks[k] = rec
		}
	}
	logger.Info("Restored remembered ratings from disk",
		"kept", len(c.entries), "stored", len(snap.Entries), "dropped_stale_source", stale,
		"absent_streaks", len(c.streaks))
}

// Save writes the unexpired answers, and the expired ones a hold-out may still
// serve, so a restart does not refetch them. It is called on a timer and at
// shutdown, and writes through a temporary file so a kill mid-write cannot
// leave a corrupt snapshot behind.
func (c *ratingsCache) Save() error {
	if c == nil || c.path == "" {
		return nil
	}
	now := time.Now()
	c.mu.Lock()
	live := make(map[string]ratingsEntry, len(c.entries))
	for k, e := range c.entries {
		if !now.Before(e.ExpiresAt) && !staleServable(e, now) {
			continue
		}
		// An absence is kept too: trusted re-checks the source before it is served.
		if e.Meta == nil {
			continue
		}
		live[k] = e
	}
	streaks := make(map[string]absentStreak, len(c.streaks))
	for k, rec := range c.streaks {
		if now.Sub(rec.At) >= absentStreakMemory {
			delete(c.streaks, k)
			continue
		}
		streaks[k] = rec
	}
	c.mu.Unlock()

	data, err := json.Marshal(ratingsSnapshot{
		Shape: ratingsCacheShape, SourceShapes: ratingsSourceShape, Entries: live, Streaks: streaks,
	})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	return atomicfile.WriteFile(c.path, data, 0o644)
}

// SetRatingsCachePath points the ratings cache at a file and loads whatever is
// already there.
func (p *Pipeline) SetRatingsCachePath(dir string, logger *slog.Logger) {
	if p.ratings == nil || dir == "" {
		return
	}
	if logger == nil {
		logger = slog.Default()
	}
	p.ratings.path = filepath.Join(dir, ratingsCacheFile)
	p.ratings.load(logger)
}

// SaveRatingsCache writes the remembered answers to disk.
func (p *Pipeline) SaveRatingsCache() error { return p.ratings.Save() }
