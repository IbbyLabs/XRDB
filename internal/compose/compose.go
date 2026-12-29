// Package compose implements the image composition pipeline.
// It fetches a source image, resizes it to canonical dimensions, and overlays
// rating badges according to the render config.
package compose

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // register JPEG decoding
	"io"
	"log/slog"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "golang.org/x/image/webp" // register WebP decoding (metahub serves WebP)

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/provider"
	"xrdb_rewrite/internal/provider/animemap"
	"xrdb_rewrite/internal/render"
)

// Request is the input to the composition pipeline.
type Request struct {
	MediaType string // artwork surface: poster|backdrop|thumbnail|logo
	// ContentType is the title kind ("movie"|"series"), distinct from the
	// artwork surface. It is what rating providers need to query the right
	// endpoint. May be empty when the caller doesn't know it, in which case
	// providers self-resolve (try movie, fall back to series).
	ContentType string
	MediaID     string // media identifier (IMDB tt-ID or TMDB numeric ID)
	Config      imageconfig.Config
	// WatchedPercent is the owner's progress through this title, 1-100, drawn
	// as a bar when Config.WatchedProgress is on. Zero draws nothing. Only the
	// render handler sets it, and only for the profile owner's own requests.
	WatchedPercent int
	// ArtworkURL is an image the profile owner chose for this title and
	// surface. It replaces the selected artwork when it can be fetched.
	ArtworkURL string
	// ArtworkTextless says the chosen poster carries no title text.
	ArtworkTextless bool
	// artworkFrom names the provider whose artwork was actually used, set once
	// the artwork is fetched. The ratings pass skips that provider because it has
	// already answered; the configured source is not it when the source could not
	// serve this id and the fallback took over.
	artworkFrom string
	// seriesID is the title the episode belongs to, set on the ratings request
	// when MediaID names an episode. Series-level sources are asked about this
	// instead.
	seriesID string
	// episode is the series and numbers when the request named an episode as
	// series:season:episode, for sources that answer per episode that way.
	episode *episodeRef
	// malID and malEpisode are the MAL entry and the episode inside it that the
	// request named by anime id, captured before the id is rewritten to IMDb or
	// TMDB numbering. Zero when it did not.
	malID, malEpisode int
	// episodeName is the episode's TMDB title, for checking a mapped MAL episode.
	episodeName string
	// animeEntry is the anime id the request named, as "kitsu:48649", kept when
	// the id is rewritten to its series. Empty for an episode.
	animeEntry string
	// seasonPoster is the Kitsu id whose cover draws the poster of a later
	// season, which would otherwise share its series' poster.
	seasonPoster string
}

type episodeRef struct {
	series         string
	season, number int
}

// Result holds the composed image bytes and metadata.
type Result struct {
	ImageBytes  []byte
	ContentType string
	CacheKey    string
	// RatingProviders names the rating sources that answered. The render TTL is
	// the minimum across these; the artwork source is not one of them.
	RatingProviders []string
	// Placeholder is true when ImageBytes is a fallback placeholder rather than
	// real artwork — the caller must not cache it (a transient failure would
	// otherwise be frozen for the whole TTL) and should signal that downstream.
	Placeholder bool
	// PlaceholderIsOurs is true when the placeholder came from this pipeline
	// giving up rather than from no source having artwork. Remembering it would
	// keep answering with our own impatience after the reason for it is gone.
	PlaceholderIsOurs bool
	// ArtworkURL is the source image this render drew, or the one it tried and
	// could not fetch. Empty on a cache hit, which draws nothing.
	ArtworkURL string
	// Degraded is true when the render is missing something it wanted through a
	// transient failure: a rating source that answered with an error and left its
	// badge off, or a title logo overlay whose fetch failed. The render is real
	// and worth caching, but only briefly: the full TTL would hold the missing
	// piece long after the cause recovers.
	Degraded bool
	// DegradedByUs is true when everything the render lost was held back by one
	// of our own gates — a quota reserve, a pacing queue — rather than by a
	// source refusing or failing. The render is complete apart from a piece we
	// chose not to ask for, so it is worth storing; a render that lost a source
	// to a failure is not.
	DegradedByUs bool
	// DegradedByQueue is true when one of those gates was a request queue rather
	// than the daily reserve. A queue clears in seconds and the reserve stands
	// for hours, so the two are worth caching for different lengths of time.
	DegradedByQueue bool
	// FaultRetryIn is when every source that failed this render is expected to
	// answer again, or zero when any of them gave no such time.
	FaultRetryIn time.Duration
	// FreshFor caps how long the render may be kept, zero for no cap. Set on an
	// episode drawn before it airs, and on a render missing a badge because its
	// source gave no answer for the title.
	FreshFor time.Duration
	// StaleRatings is true when a held-out source was drawn from an expired
	// remembered rating. The server caps it at the degraded render TTL.
	StaleRatings bool
}

// Pipeline orchestrates metadata fetch + image composition.
type Pipeline struct {
	providers *provider.Registry
	// warnedRatingSources remembers which unrecognised source names have been
	// reported, so a config in constant use reports each name once rather than
	// once per render.
	warnedRatingSources sync.Map
	// ratingSourceNames caches the set the warning above is checked against.
	ratingSourceNames atomic.Value
	fetcher           imageFetcher
	logger            *slog.Logger
	// backfill fetches titles held out by a pacing queue. Nil leaves it off.
	backfill *ratingsBackfill
	// reask asks again for titles a source gave no answer for. Nil leaves it off.
	reask *ratingsBackfill
	// slow remembers those titles. Nil keeps every render its normal lifetime.
	slow *slowTitles
	// marks holds the custom rating marks profiles supply. Optional: nil
	// draws the bundled marks only.
	marks *customMarkStore
	// anime resolves whether a title is a known anime, so the genre badge can
	// tell anime apart from animation generally. Optional: nil disables it.
	anime animeResolver
	// health remembers the last good result per source so a degraded source
	// falls back instead of vanishing. Optional: nil disables the fallback.
	health *provider.HealthTracker
	// trending reports whether a title is trending. Optional: nil draws no badge.
	trending trendingResolver
	// trendingRank gives today's trending place. Optional: nil draws no tab.
	trendingRank rankResolver
	// ratings remembers what each source said about a title, so the same title
	// under a different config is not fetched twice. Optional: nil disables it.
	ratings *ratingsCache
	// queueWait is how long the render queue in front of this pipeline is
	// willing to wait for a slot. Zero leaves the artwork stage bounded by the
	// fetch budget alone.
	queueWait time.Duration
	// queueWaitBulk is the same for a sweep, which waits rather than sheds.
	queueWaitBulk time.Duration
	// quality reports which release qualities a title has, so a quality badge
	// can stand for something. Optional: nil draws the picked badges as-is.
	quality qualityDetector
	// badPosters remembers a source's preferred poster file that lost to its own
	// alternate, so the comparison costs one extra fetch per title rather than
	// one per render.
	badPosters badPosters
	// choices holds the artwork picker's merged lists.
	choices choicesCache
	// streamBreak stops asking a stream addon that has stopped answering.
	streamBreak  streamBreaker
	qualityCache *qualityCache
	// streamWarm bounds how many titles are being looked up in the background
	// at once. A catalogue of distinct unseen titles would otherwise open one
	// upstream request per poster.
	streamWarm chan struct{}
	// streamBudgetD bounds the render's wait; streamWarmTimeoutD bounds the
	// lookup once the render has stopped waiting. Zero on either takes the
	// package default.
	streamBudgetD      time.Duration
	streamWarmTimeoutD time.Duration
}

// trendingResolver is satisfied by *provider.TrendingIndex.
type trendingResolver interface {
	IsTrending(ctx context.Context, kind string, ids ...string) bool
}

// SetTrendingResolver attaches the trending index.
func (p *Pipeline) SetTrendingResolver(t trendingResolver) { p.trending = t }

// rankResolver is satisfied by *provider.TrendingRankIndex.
type rankResolver interface {
	Rank(ctx context.Context, kind string, ids ...string) (int, bool)
}

// SetTrendingRankResolver attaches today's trending ranks.
func (p *Pipeline) SetTrendingRankResolver(r rankResolver) { p.trendingRank = r }

// trendingRankOf returns the title's place in today's trending list.
func (p *Pipeline) trendingRankOf(ctx context.Context, req Request, meta *provider.MediaMeta) (int, bool) {
	if p.trendingRank == nil {
		return 0, false
	}
	ids := []string{req.MediaID}
	if meta != nil {
		ids = append(ids, meta.TMDBID)
	}
	return p.trendingRank.Rank(ctx, p.tmdbKind(ctx, req), ids...)
}

// tmdbKind is the TMDB list kind of the requested title, "movie" or "tv".
func (p *Pipeline) tmdbKind(ctx context.Context, req Request) string {
	if provider.IsSeriesContentType(p.resolveContentKind(ctx, req)) {
		return "tv"
	}
	return "movie"
}

// isTrending reports whether the title is in the trending list.
func (p *Pipeline) isTrending(ctx context.Context, req Request, meta *provider.MediaMeta) bool {
	if p.trending == nil {
		return false
	}
	ids := []string{req.MediaID}
	if meta != nil {
		// The index holds TMDB ids, so a tt request reaches it only through the
		// TMDB id the metadata fetch already resolved.
		ids = append(ids, meta.TMDBID, meta.IMDbID)
	}
	return p.trending.IsTrending(ctx, p.tmdbKind(ctx, req), ids...)
}

// animeResolver reports whether a media ID belongs to a known anime. Satisfied
// by *animemap.Mapper, which answers from an in-memory index with no network
// call on the render path.
type animeResolver interface {
	Resolve(ctx context.Context, mediaType, id string) (animemap.IDs, bool)
}

// SetAnimeResolver attaches the anime ID mapper.
func (p *Pipeline) SetAnimeResolver(r animeResolver) { p.anime = r }

// animeTargetResolver maps an anime-service id back to IMDb/TMDB. Optional:
// a resolver that does not implement it leaves anime ids untranslated.
type animeTargetResolver interface {
	ResolveTarget(ctx context.Context, id string) (animemap.Target, bool)
}

// animeSeasonResolver maps an anime catalogue id that names a season onto the
// TMDB season holding its episodes. Optional: a mapper without it leaves an id
// carrying one alone.
type animeSeasonResolver interface {
	SeasonForAnimeID(animeID, seriesKey string) (animemap.SeasonMapping, animemap.SeasonRefusal)
	KnowsTMDBSeason(seriesKey string, season int) bool
}

// animeSeriesNamer answers whether a number, read as an anime id, names the
// series in hand. Separate interface so a resolver that predates it still
// satisfies the first, matching animeKitsuResolver below.
type animeSeriesNamer interface {
	NamesSeries(animeID, seriesKey string) bool
	SoleSeasonlessSeries(animeID, seriesKey string) bool
}

// animeAiredSeasonResolver maps an aired season of a series onto the TMDB season
// holding its episodes. Separate interface for the same reason as the others.
type animeAiredSeasonResolver interface {
	SeasonFor(seriesKey string, aired int) (animemap.SeasonMapping, animemap.SeasonRefusal)
}

// episodeLocator places an episode TMDB numbers on from the previous season.
// Separate interface for the same reason as the others, and satisfied by the
// TMDB provider.
type episodeLocator interface {
	LocateEpisode(ctx context.Context, seriesID string, season, episode int) (int, int, bool)
}

// animeLaterSeason answers whether an anime id names a TV season aired after
// another of its series, and that entry's Kitsu id.
type animeLaterSeason interface {
	LaterSeasonKitsu(animeID string) (int, bool)
}

// animeEntryScoped is a rating source that can be asked about one anime entry
// rather than the series it belongs to.
type animeEntryScoped interface {
	EntryID(animeID string) (string, bool)
}

// seriesSeasonCounter answers how many seasons a series has. Separate interface
// for the same reason as the others, and satisfied by the TMDB provider.
type seriesSeasonCounter interface {
	SeasonCount(ctx context.Context, seriesID string) (int, bool)
}

// onlySeasonCounter reads how many episodes a one-season series files under it.
type onlySeasonCounter interface {
	OnlySeasonEpisodes(ctx context.Context, seriesID string) (int, bool)
}

// imdbEpisodeIndex finds an episode by IMDb's own season and episode numbering.
type imdbEpisodeIndex interface {
	IMDbEpisode(series string, season, episode int) (id string, absolute int, perSeason []int, ok bool)
}

// animeStatedSeasonResolver reads a TMDB season an anime id names outright.
// Separate interface for the same reason as the two above.
type animeStatedSeasonResolver interface {
	SoleClaimOfStatedSeason(animeID, seriesKey string) (int, bool)
}

// animeKitsuResolver answers for the titles animeTargetResolver cannot: a row
// with a Kitsu id and no mainstream one. Separate interface so a resolver that
// predates it still satisfies the first.
type animeKitsuResolver interface {
	ResolveKitsu(ctx context.Context, id string) (int, bool)
}

// showQualityBadges reports whether the quality row is drawn. The hidden switch
// suppresses the row without touching the selection, so switching it back on
// does not mean picking every badge again.
func showQualityBadges(cfg imageconfig.Config) bool {
	return len(cfg.Badges) > 0 && !cfg.QualityBadgesHidden
}

// resolveAnimeID rewrites a MAL, AniList or Kitsu id into the IMDb or TMDB id
// the artwork and rating sources are keyed on. Catalogues sourced from those
// services hand out ids nothing else in the pipeline understands. A trailing
// season and episode is carried across so episode thumbnails still resolve.
func (p *Pipeline) resolveAnimeID(ctx context.Context, req Request) Request {
	resolver, ok := p.anime.(animeTargetResolver)
	if !ok || resolver == nil {
		return req
	}
	// A leading content-type token comes off first. The tail split below counts
	// colons from the start, so "series:mal:21" would otherwise read its own
	// number as a season and episode.
	rawID := stripContentKindPrefix(req.MediaID)
	service, num, ok := animemap.ParseAnimeID(rawID)
	if !ok {
		return req
	}
	head := service + ":" + strconv.Itoa(num)
	// Anything after the service and number is a season and episode. Split on
	// the raw id rather than the rebuilt head, which differs for aliases.
	tail := ""
	if parts := strings.SplitN(rawID, ":", 3); len(parts) == 3 {
		tail = ":" + parts[2]
	}
	req.malID, req.malEpisode = p.malEntryOf(service, num, head, tail)
	target, ok := resolver.ResolveTarget(ctx, head)
	if !ok {
		// A season that has aired recently often carries a Kitsu id weeks before
		// TMDB or IMDb list it. Passing the untranslated anime id on leaves every
		// artwork and rating source with something none of them can read, so the
		// render returns nothing at all; Kitsu can draw it.
		if kitsuResolver, canKitsu := resolver.(animeKitsuResolver); canKitsu {
			if kitsu, found := kitsuResolver.ResolveKitsu(ctx, head); found {
				req.MediaID = withEpisodeTail("kitsu:"+strconv.Itoa(kitsu), tail)
				p.log().DebugContext(ctx, "No mainstream id is mapped for this anime id; using its Kitsu sibling",
					"id", logging.RequestID(ctx), "media_id", req.MediaID)
				return req
			}
		}
		p.log().DebugContext(ctx, "No mainstream id is mapped for this anime id",
			"id", logging.RequestID(ctx), "media_id", req.MediaID)
		return req
	}
	if tail == "" {
		req.animeEntry = head
		if req.MediaType == "poster" {
			if later, ok := p.anime.(animeLaterSeason); ok {
				if kitsu, found := later.LaterSeasonKitsu(head); found {
					req.seasonPoster = "kitsu:" + strconv.Itoa(kitsu)
				}
			}
		}
	}
	switch {
	case target.IMDb != "":
		req.MediaID = p.seasonedEpisodeTail(ctx, target.IMDb, tail, head)
	case target.TMDB != 0:
		kind := "series"
		if target.TMDBType == "movie" {
			kind = "movie"
		}
		req.MediaID = withEpisodeTail("tmdb:"+kind+":"+strconv.Itoa(target.TMDB), tail)
	default:
		return req
	}
	p.log().DebugContext(ctx, "Resolved an anime id to its mainstream id",
		"id", logging.RequestID(ctx), "from", head, "to", req.MediaID)
	return req
}

// animeMALResolver finds the MAL id of an anime-service id. Optional for the same
// reason as the resolvers above.
type animeMALResolver interface {
	MALIDFor(animeID string) (int, bool)
}

// malEntryOf reads the MAL entry and episode an anime id names. A bare episode
// number counts from the entry's own first episode; any other tail names a
// season and episode in TMDB numbering, which says nothing about the entry.
func (p *Pipeline) malEntryOf(service string, num int, head, tail string) (malID, episode int) {
	episode, err := strconv.Atoi(strings.TrimPrefix(tail, ":"))
	if err != nil || episode < 1 {
		return 0, 0
	}
	if service == "mal" {
		return num, episode
	}
	resolver, ok := p.anime.(animeMALResolver)
	if !ok || resolver == nil {
		return 0, 0
	}
	malID, ok = resolver.MALIDFor(head)
	if !ok {
		return 0, 0
	}
	return malID, episode
}

// seasonedEpisodeTail turns a bare absolute episode number into a season and
// episode, using the anime id as the season it names. An anime catalogue gives
// each season its own id, so "kitsu:11209" is a season and ":1" counts from its
// first episode rather than from the series'.
//
// Falls back to withEpisodeTail's behaviour when nothing resolves, which drops
// the tail rather than asking a source for a season that does not exist.
func (p *Pipeline) seasonedEpisodeTail(ctx context.Context, base, tail, animeID string) string {
	if tail == "" || base == "" {
		return withEpisodeTail(base, tail)
	}
	episode, err := strconv.Atoi(strings.TrimPrefix(tail, ":"))
	if err != nil || episode < 1 {
		return withEpisodeTail(base, tail)
	}
	resolver, ok := p.anime.(animeSeasonResolver)
	if !ok || resolver == nil {
		return withEpisodeTail(base, tail)
	}
	mapping, refusal := resolver.SeasonForAnimeID(animeID, base)
	if refusal != animemap.SeasonResolved || !mapping.Resolved() {
		p.log().DebugContext(ctx, "An anime season id did not convert, so the episode is dropped",
			"id", logging.RequestID(ctx), "anime_id", animeID, "series", base,
			"refusal", string(refusal))
		return withEpisodeTail(base, tail)
	}
	return base + ":" + strconv.Itoa(mapping.TMDBSeason) + ":" + strconv.Itoa(episode+mapping.EpisodeDelta)
}

// withEpisodeTail appends an episode tail to a resolved id, keeping it only when
// it forms a season and episode. An anime tail can be a bare absolute episode
// number, which names no season.
func withEpisodeTail(base, tail string) string {
	if tail == "" {
		return base
	}
	if _, _, _, ok := parseEpisodeID(base + tail); ok {
		return base + tail
	}
	return base
}

// needsAnimeFlag reports whether anything this config draws reads IsAnime.
// Resolving it costs a mapper lookup, so a config that never reads it must not
// pay for it. Mirrors the draw calls that take the flag.
func needsAnimeFlag(cfg imageconfig.Config) bool {
	if cfg.Genre || cfg.AggregateBar {
		return true
	}
	// The anime rating and artwork overrides are only reachable once the kind is
	// known.
	if len(cfg.RatingsAnime) > 0 || cfg.ArtworkSourceAnime != "" {
		return true
	}
	switch cfg.RatingPresentation {
	case "minimal", "dual", "dual-minimal", "average", "scorebar":
		return true
	}
	return false
}

// fillContentRating takes an age rating from a rating source for a title the
// artwork source had no certification for. It fills a gap, never replaces one.
func fillContentRating(artwork *provider.MediaMeta, rating string) {
	if rating != "" && artwork.ContentRating == "" {
		artwork.ContentRating = rating
	}
}

// statedContentKind is the kind the caller named, from the type field or from
// the id's own prefix. It never looks anything up: the placeholder draws what
// the caller said, and a caller that said nothing gets the default rather than
// a lookup nobody asked for.
//
// req.ContentType is empty unless a per-type override made the render resolve
// it, so a "series:mal:64844" request reached the genre placeholder as no kind
// at all and drew MOVIE.
func statedContentKind(req Request) string {
	if req.ContentType != "" {
		return req.ContentType
	}
	return contentKindFromID(req.MediaID)
}

// resolveContentKind answers whether the title is a movie or a series when the
// request did not say. A per-type override is meaningless without it, and the
// common artwork URLs carry no ?type=. Only configs that set an override pay
// for the lookup.
func (p *Pipeline) resolveContentKind(ctx context.Context, req Request) string {
	if req.ContentType != "" {
		return req.ContentType
	}
	// An id carrying a season and an episode is a series by construction. Read
	// through the same parser the episode path uses, so a shape one of them
	// accepts cannot be a shape the other does not.
	if _, _, _, ok := parseEpisodeID(req.MediaID); ok {
		return "series"
	}
	if kind := contentKindFromID(req.MediaID); kind != "" {
		return kind
	}
	if p.providers == nil {
		return ""
	}
	tmdb := p.providers.Get("tmdb")
	if tmdb == nil || !providerReady(tmdb) {
		return ""
	}
	// A bare "tmdb:1726" names no kind, and find-by-external-id cannot answer
	// for it: a TMDB id is not external to TMDB. The record settles it instead,
	// since it exists under exactly one of /movie and /tv. Answers are kept, so
	// the probe is paid once per id rather than once per render.
	if rest, ok := strings.CutPrefix(req.MediaID, "tmdb:"); ok && isNumericID(rest) {
		byKind, ok := tmdb.(provider.KindIdentifier)
		if !ok {
			return ""
		}
		kind, err := byKind.KindOfTMDBID(ctx, rest)
		if err != nil {
			p.log().DebugContext(ctx, "Could not resolve the kind of a TMDB id for a per-type override",
				"id", logging.RequestID(ctx), "media_id", req.MediaID, "error", err)
			return ""
		}
		return kind
	}
	ident, ok := tmdb.(provider.TitleIdentifier)
	if !ok {
		return ""
	}
	_, kind, err := ident.IdentifyID(ctx, titleID(req.MediaID), "")
	if err != nil {
		p.log().DebugContext(ctx, "Could not resolve the kind of title for a per-type override",
			"id", logging.RequestID(ctx), "media_id", req.MediaID, "error", err)
		return ""
	}
	return kind
}

// isNumericID reports whether s is a non-empty run of digits.
func isNumericID(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// tmdbNumericID resolves the request to a numeric TMDB id, which MediUX is keyed
// on, and the kind TMDB filed it under when that is known. A tmdb: id or a known
// id already in hand is used directly; a tt-id is resolved through the TMDB
// provider.
func (p *Pipeline) tmdbNumericID(ctx context.Context, req Request, known, knownType string) (string, string, bool) {
	if isNumericID(known) {
		return known, knownType, true
	}
	if rest, ok := strings.CutPrefix(titleID(req.MediaID), "tmdb:"); ok {
		// tmdb:movie:1726 / tmdb:1726 — take the trailing number.
		parts := strings.Split(rest, ":")
		last := parts[len(parts)-1]
		if isNumericID(last) {
			kind := ""
			if len(parts) > 1 {
				kind = parts[0]
			}
			return last, kind, true
		}
	}
	tmdb := p.providers.Get("tmdb")
	if tmdb == nil {
		return "", "", false
	}
	ident, ok := tmdb.(provider.TitleIdentifier)
	if !ok {
		return "", "", false
	}
	id, kind, err := ident.IdentifyID(ctx, titleID(req.MediaID), req.ContentType)
	if err != nil || !isNumericID(id) {
		return "", "", false
	}
	return id, kind, true
}

// titleID is the id that names the *title*, which for an episode is its series.
//
// Anything asking "what work is this" — is it an anime, which Kitsu entry is it,
// which TMDB number is it — wants this rather than req.MediaID. An episode id
// carries a season and an episode on the end, and every lookup keyed on titles
// rejects the whole string, so passing it produces a confident "no" for a title
// the source knows perfectly well.
//
// Read through parseEpisodeID, the same parser the episode path uses, so a shape
// one of them accepts cannot be a shape the other does not.
func titleID(mediaID string) string {
	if series, _, _, ok := parseEpisodeID(mediaID); ok {
		return series
	}
	return mediaID
}

// kitsuID maps the requested title onto the Kitsu id Kitsu answers to. A title
// the anime map does not carry has no Kitsu entry to find.
func (p *Pipeline) kitsuID(ctx context.Context, req Request) (string, bool) {
	if req.seasonPoster != "" {
		return req.seasonPoster, true
	}
	if strings.HasPrefix(req.MediaID, "kitsu:") {
		return req.MediaID, true
	}
	if p.anime == nil {
		return "", false
	}
	ids, ok := p.anime.Resolve(ctx, req.MediaType, titleID(req.MediaID))
	if !ok || ids.Kitsu == 0 {
		return "", false
	}
	return "kitsu:" + strconv.Itoa(ids.Kitsu), true
}

// isAnimeTitle reports whether the requested title is a known anime.
func (p *Pipeline) isAnimeTitle(ctx context.Context, req Request) bool {
	if p.anime == nil || !needsAnimeFlag(req.Config) {
		return false
	}
	_, ok := p.anime.Resolve(ctx, req.MediaType, titleID(req.MediaID))
	return ok
}

// imageFetcher abstracts HTTP image retrieval for testing.
type imageFetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

const maxImageBytes = 20 * 1024 * 1024 // 20 MiB

// httpFetcher is the production imageFetcher.
type httpFetcher struct {
	client *http.Client
	// store keeps fetched images on disk when the operator turned it on.
	store *sourceArtCache
}

func (f *httpFetcher) Fetch(ctx context.Context, url string) ([]byte, error) {
	if f.store == nil {
		return f.fetchRemote(ctx, url)
	}
	return f.store.fetch(ctx, url, func(ctx context.Context) ([]byte, error) {
		return f.fetchRemote(ctx, url)
	})
}

func (f *httpFetcher) fetchRemote(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image fetch: http %d for %s", resp.StatusCode, url)
	}
	lr := &io.LimitedReader{R: resp.Body, N: maxImageBytes + 1}
	var buf bytes.Buffer
	buf.Grow(512 * 1024)
	if _, err = buf.ReadFrom(lr); err != nil {
		return nil, err
	}
	if lr.N == 0 {
		return nil, fmt.Errorf("image fetch: response exceeds %d bytes for %s", maxImageBytes, url)
	}
	return buf.Bytes(), nil
}

// TMDBClient returns the registered TMDB provider, or nil. The media
// search/trending/lookup endpoints are TMDB-backed.
func (p *Pipeline) TMDBClient() *provider.TMDB {
	t, _ := p.providers.Get("tmdb").(*provider.TMDB)
	return t
}

// Provider returns the registered provider by name, or nil. Used to push
// UI-saved credentials into a live provider without a restart.
func (p *Pipeline) Provider(name string) provider.Provider {
	return p.providers.Get(name)
}

// titleRanker is the part of a provider that can place a title in the
// top-rated ranking.
type titleRanker interface {
	RanksTitles() bool
	TopRatedRank(imdbID string) int
}

// applyTopRatedRank sets meta's rank from the live ranking.
//
// It prefers the id a source resolved over the one the request was made with,
// the same way titleFactsFor does: the ranking is tt-keyed and a request may
// address a title by a TMDB number.
func (p *Pipeline) applyTopRatedRank(meta *provider.MediaMeta, requestedID string) {
	if meta == nil {
		return
	}
	r, ok := p.Provider("imdb_local").(titleRanker)
	if !ok || !r.RanksTitles() {
		return
	}
	id := requestedID
	if meta.IMDbID != "" {
		id = meta.IMDbID
	}
	meta.TopRatedRank = r.TopRatedRank(id)
}

// providerReady reports whether a credential-gated provider is currently
// configured. Keyless public providers (which do not implement HasCredentials)
// are always ready. This lets the render path register every keyed provider up
// front and simply skip the ones without a key, so a key saved at runtime
// activates its provider without a restart or re-registration.
func providerReady(p provider.Provider) bool {
	// A provider can be registered and not yet usable. Credentials are one way
	// of being unusable; a local dataset that failed to load is another, and it
	// carries no credentials at all, so asking only about those reports a
	// broken dataset as ready and lets it win a source it cannot answer for.
	if r, ok := p.(interface{ Ready() bool }); ok && !r.Ready() {
		return false
	}
	if hc, ok := p.(interface{ HasCredentials() bool }); ok {
		return hc.HasCredentials()
	}
	return true
}

func providesAwards(p provider.Provider) bool {
	a, ok := p.(interface{ ProvidesAwards() bool })
	return ok && a.ProvidesAwards()
}

// providerWanted reports whether a provider is worth calling for this config.
// A provider that declares its rating sources is skipped when none of them were
// selected, which keeps a source that costs a site lookup from being fetched on
// every render just to be discarded. Providers that declare nothing are always
// called, as they were before.
func providerWanted(p provider.Provider, cfg imageconfig.Config, contentType string) bool {
	sourcer, ok := p.(provider.RatingSourcer)
	if !ok {
		return true
	}
	// The top-rated badge reads a rank that rides along with a provider's
	// ratings, so a ranking source stays in even when its score is not shown.
	if cfg.TopRated {
		if r, ranks := p.(provider.Ranker); ranks && r.RanksTitles() {
			return true
		}
	}
	// The awards badge rides along with a provider that reports awards, so that
	// source stays in even when none of its scores are shown.
	if cfg.Awards {
		if providesAwards(p) {
			return true
		}
	}
	for _, source := range sourcer.RatingSources() {
		for _, want := range imageconfig.RatingsCandidatesForType(cfg, contentType) {
			if source == want {
				return true
			}
		}
	}
	return false
}

// fetchRatings asks a provider for ratings the way that provider can be asked:
// by id for most, by title for the ones with no id-based lookup.
// ratingsCacheID scopes a cached answer to whatever the provider says sets it
// apart, so answers fetched for one profile's endpoint stay with that profile.
func ratingsCacheID(ctx context.Context, prov provider.Provider, id string) string {
	if s, ok := prov.(interface{ RatingsCacheScope(context.Context) string }); ok {
		if scope := s.RatingsCacheScope(ctx); scope != "" {
			return id + "@" + scope
		}
	}
	return id
}

func (p *Pipeline) fetchRatings(ctx context.Context, prov provider.Provider, req Request, artwork *provider.MediaMeta) (*provider.MediaMeta, error) {
	if ep, ok := prov.(provider.EpisodeRatingProvider); ok && req.episode != nil {
		tconst := ""
		if strings.HasPrefix(req.MediaID, "tt") && !strings.Contains(req.MediaID, ":") {
			tconst = req.MediaID
		}
		return ep.FetchEpisodeRating(ctx, req.episode.series, req.episode.season, req.episode.number, tconst)
	}
	byTitle, ok := prov.(provider.TitleRatingProvider)
	if !ok {
		return prov.Fetch(ctx, req.ContentType, req.MediaID)
	}
	return byTitle.FetchByTitle(ctx, req.ContentType, artwork.Title, artwork.OriginalTitle, artwork.Year)
}

// SetHealthTracker attaches the source-health tracker. Optional: without one
// the pipeline behaves as it did before, dropping a failed source silently.
func (p *Pipeline) SetHealthTracker(h *provider.HealthTracker) {
	p.health = h
	if p.providers == nil {
		return
	}
	for _, name := range p.providers.Names() {
		if c, ok := p.providers.Get(name).(provider.OutageChecker); ok {
			h.SetOutageCheck(name, c.CheckAnswering)
		}
	}
}

// SetRatingsCacheTTL replaces the ratings cache with one using the given TTL.
// A TTL of zero or less disables the cache.
func (p *Pipeline) SetRatingsCacheTTL(ttl time.Duration) {
	if ttl <= 0 {
		p.ratings = nil
		return
	}
	p.ratings = newRatingsCache(ttl, p.log())
	p.wireRatingsHealth()
}

// CachedRatings reports how many source answers are held.
func (p *Pipeline) CachedRatings() int { return p.ratings.Len() }

// LogRatingsCacheStart logs the ratings cache's cap and what it holds at startup.
func (p *Pipeline) LogRatingsCacheStart(logger *slog.Logger) {
	if p.ratings == nil {
		logger.Info("The ratings cache is off", "reason", "XRDB_RATINGS_CACHE_TTL_HOURS is 0")
		return
	}
	logger.Info("The ratings cache is ready",
		"cap", ratingsCacheMax, "entries", p.ratings.Len(),
		"base_ttl_hours", p.ratings.ttl.Hours())
}

// ReportRatingsCache logs the ratings cache's size, evictions and hit rate since
// the previous call.
func (p *Pipeline) ReportRatingsCache(logger *slog.Logger) RatingsCacheReport {
	r := p.ratings.takeUsage()
	if p.ratings == nil {
		return r
	}
	logger.Info("Reporting the ratings cache's size, evictions and hit rate",
		"entries", r.Entries, "cap", r.Cap,
		"hits", r.Hits, "misses", r.Misses, "hit_rate", math.Round(r.HitRate()*1000)/1000,
		"evicted_expired", r.EvictedExpired, "evicted_live", r.EvictedLive)
	return r
}

// ReportAbsences logs one line per source on what happened to its empty answers
// since the previous call.
func (p *Pipeline) ReportAbsences(logger *slog.Logger) {
	counts := p.ratings.takeAbsenceCounts()
	sources := make([]string, 0, len(counts))
	for s := range counts {
		sources = append(sources, s)
	}
	sort.Strings(sources)
	for _, s := range sources {
		n := counts[s]
		logger.Info("Reporting what happened to a ratings source's empty answers",
			"source", s, "remembered", n.Remembered, "declined", n.Declined,
			"served", n.Served, "distrusted", n.Distrusted,
			"unheld", n.Unheld, "refreshed", n.Refreshed)
	}
}

// Health returns the attached tracker, or nil.
func (p *Pipeline) Health() *provider.HealthTracker { return p.health }

// fetchRatingsResilient wraps fetchRatings with the last-known-good fallback.
//
// Two failure shapes matter and neither used to leave a trace. A hard error is
// the obvious one. The quieter one is a success carrying no ratings, which is
// what a scraped source produces the day its markup changes; treating that as a
// real answer is what silently erased a badge from every render. Both fall back
// to the previous good answer for the same title when one is remembered.
// answerKeptItsSources reports whether an answer carries at least as many
// ratings as the same title carried last time. A source metered by the day
// stops filling fields rather than failing once its allowance is spent, so a
// thinner answer than before is the shape that outage takes.
func (p *Pipeline) answerKeptItsSources(source, key string, meta *provider.MediaMeta) bool {
	if p.health == nil || meta == nil {
		return true
	}
	prev, ok := p.health.LastGood(source, key)
	if !ok || prev == nil {
		return true
	}
	return len(meta.Ratings) >= len(prev.Ratings)
}

// The bool reports a result served from memory rather than fetched. A render
// carrying one is not evidence the source answered, and counting it as one
// inflates the denominator every hold-out warning is read against.
// recordsAgainstTheSource reports whether a failed fetch says anything about the
// source. It must not be decided from the returned error alone: when the HTTP
// client's own timer fires at the same moment the render context is cancelled,
// Go returns an error that satisfies DeadlineExceeded rather than Canceled, so
// an abandoned render reads as the source timing out. The context is the
// reliable signal.
//
// A timeout with a live context is the source failing and does count.
func recordsAgainstTheSource(ctx context.Context, err error) bool {
	// Our own stage bound is not the source's doing, and it cancels every
	// source still in flight rather than only the slow one.
	if errors.Is(err, errRatingsStageDeadline) {
		return false
	}
	ctx = renderContext(ctx)
	return ctx.Err() == nil && !errors.Is(err, context.Canceled)
}

// fetchProbeKey carries a flag the cached fetch sets when this call reached the
// source, as opposed to waiting on another call or reading the ratings cache.
type fetchProbeKey struct{}

func withFetchProbe(ctx context.Context, fetched *bool) context.Context {
	return context.WithValue(ctx, fetchProbeKey{}, fetched)
}

// staleRatingsKey carries a flag set when a source on this render was served
// from an expired ratings cache entry.
type staleRatingsKey struct{}

func withStaleRatings(ctx context.Context) (context.Context, *atomic.Bool) {
	flag := &atomic.Bool{}
	return context.WithValue(ctx, staleRatingsKey{}, flag), flag
}

func markStaleRatings(ctx context.Context) {
	if flag, ok := ctx.Value(staleRatingsKey{}).(*atomic.Bool); ok {
		flag.Store(true)
	}
}

func (p *Pipeline) fetchRatingsResilient(ctx context.Context, prov provider.Provider, req Request, artwork *provider.MediaMeta) (*provider.MediaMeta, bool, error) {
	// A render carrying the owner's own credential for this source has its own
	// upstream allowance, so the shared key's cooldown does not apply to it. This
	// is the whole point of a per-profile key: it is exactly the render that must
	// still reach the source when the shared key is exhausted.
	ownerKeyed := provider.HasOwnerKey(ctx, prov.Name())
	callerClass := provider.CallerClassFrom(ctx)
	if !ownerKeyed && p.health != nil && p.health.CoolingOff(prov.Name(), callerClass) {
		gate, heldOut := provider.GateCooldown, provider.ErrCoolingOff
		if p.health.CooldownReason(prov.Name(), callerClass) == provider.CooldownFailureBreaker {
			gate, heldOut = provider.GateFailureBreaker, provider.ErrFailureBreaker
		}
		// The source is refusing on rate-limit grounds. Waiting for it to say so
		// again costs the render seconds, so take the remembered value instead.
		key := ratingsKey(prov.Name(), req.ContentType, ratingsCacheID(ctx, prov, req.MediaID))
		if good, age, ok := p.health.LastGoodAge(prov.Name(), key); ok {
			p.log().InfoContext(ctx, "A ratings source is held out; serving a remembered rating",
				"id", logging.RequestID(ctx), "source", prov.Name(),
				"media_id", req.MediaID, "gate", gate,
				"outcome", outcomeRemembered, "age_ms", age.Milliseconds())
			return good, true, nil
		}
		// The ratings cache is the larger of the two memories and the fetch path
		// below is the only thing that reads it, so a hold-out reached this
		// return with an answer sitting unread. Peeked rather than fetched: the
		// source it would fetch from is the one being held out.
		if cached, age, ok := p.ratings.peek(key); ok {
			p.log().InfoContext(ctx, "A ratings source is held out; serving a cached rating",
				"id", logging.RequestID(ctx), "source", prov.Name(),
				"media_id", req.MediaID, "gate", gate,
				"outcome", outcomeCached, "age_ms", age.Milliseconds())
			return cached, true, nil
		}
		if stale, age, expiredFor, ok := p.ratings.peekStale(key); ok {
			markStaleRatings(ctx)
			p.log().InfoContext(ctx, "A ratings source is held out; serving an expired cached rating",
				"id", logging.RequestID(ctx), "source", prov.Name(),
				"media_id", req.MediaID, "gate", gate,
				"outcome", outcomeStale, "age_ms", age.Milliseconds(),
				"expired_for_ms", expiredFor.Milliseconds())
			return stale, true, nil
		}
		return nil, false, fmt.Errorf("%s: %w", prov.Name(), heldOut)
	}
	// A catalogue sweep draws on the same daily allowance a person's render
	// needs, and the source answers nobody once it is spent. Bulk callers are
	// held out of the last of it. This skips the source rather than failing it:
	// a recorded failure cools the source off for every caller, which is the
	// outcome the reserve exists to prevent.
	if !ownerKeyed && provider.TreatedAsBulk(provider.CallerClassFrom(ctx)) && !provider.BulkCallerMayReach(prov.Name()) {
		key := ratingsKey(prov.Name(), req.ContentType, ratingsCacheID(ctx, prov, req.MediaID))
		if p.health != nil {
			if good, age, ok := p.health.LastGoodAge(prov.Name(), key); ok {
				p.log().InfoContext(ctx, "A ratings source is held out; serving a remembered rating",
					"id", logging.RequestID(ctx), "source", prov.Name(),
					"media_id", req.MediaID, "gate", provider.GateBulkAllowance,
					"outcome", outcomeRemembered, "age_ms", age.Milliseconds())
				return good, true, nil
			}
		}
		if cached, age, ok := p.ratings.peek(key); ok {
			p.log().InfoContext(ctx, "A ratings source is held out; serving a cached rating",
				"id", logging.RequestID(ctx), "source", prov.Name(),
				"media_id", req.MediaID, "gate", provider.GateBulkAllowance,
				"outcome", outcomeCached, "age_ms", age.Milliseconds())
			return cached, true, nil
		}
		return nil, false, fmt.Errorf("%s: %w", prov.Name(), provider.ErrBulkAllowanceHeld)
	}
	cacheKey := ratingsKey(prov.Name(), req.ContentType, ratingsCacheID(ctx, prov, req.MediaID))
	// Concurrent renders of one title share a single fetch, so a follower's
	// elapsed time is the leader's whole round trip and costs the source
	// nothing. Timed apart from the fetch: the two are the same number to a
	// caller and only one of them is work.
	fetched, waitStart := false, time.Now()
	// The title's year comes from the artwork metadata: most rating sources
	// report none of their own. Guarded here rather than at the caller, which is
	// not the only way in.
	age := ratingsTitleAge(artwork, time.Now())
	meta, err := p.ratings.do(ctx, cacheKey, age, func(fctx context.Context) (*provider.MediaMeta, bool, error) {
		fetched = true
		m, ferr := p.fetchRatings(fctx, prov, req, artwork)
		// Marked here so every render waiting on this flight sees the same
		// verdict. Derived after do returns, a follower with its own live
		// budget would read the leader's cut as the source timing out.
		return m, p.answerKeptItsSources(prov.Name(), cacheKey, m), markStageCut(fctx, ferr)
	})
	if probe, ok := ctx.Value(fetchProbeKey{}).(*bool); ok {
		*probe = fetched
	}
	if !fetched {
		p.log().DebugContext(ctx, "A ratings source's answer was waited on rather than fetched",
			"id", logging.RequestID(ctx), "source", prov.Name(),
			"media_id", req.MediaID, "waited_ms", time.Since(waitStart).Milliseconds())
	}
	if p.health == nil {
		return meta, false, err
	}
	key := cacheKey

	// Health records what the source did, and a cache hit never reached it. These
	// calls sit after do returns, so without the fetched guard a remembered
	// answer stamps lastSuccess, resets the failure counters and clears a
	// cooldown another caller class earned. Only the recording is guarded; what
	// is served is decided below either way.
	if err == nil && meta != nil && len(meta.Ratings) > 0 {
		// The guard is on the recording only. Putting it on the branch sent a
		// cache hit through to the degraded fallback below, which served the
		// same ratings and reported the source as degraded.
		if !fetched {
			return meta, false, nil
		}
		if ownerKeyed {
			// The owner's key succeeding against its own allowance says nothing
			// about the shared key's health, so it only caches the result and
			// must not clear the shared cooldown.
			p.health.Remember(key, meta)
		} else {
			// Read before the success clears it: the recovery line names the
			// gate it lifted, so one search finds the trip and the clearing.
			priorGate := p.health.LastCooldownReason(prov.Name(), callerClass)
			// The hold-out lines report a rate-limit hold as GateCooldown, so
			// the recovery has to use that word or one search misses the other.
			if priorGate == provider.CooldownRateLimit {
				priorGate = provider.GateCooldown
			}
			if p.health.Success(prov.Name(), key, meta) {
				p.log().WarnContext(ctx, "A ratings source recovered and is answering again",
					"id", logging.RequestID(ctx), "source", prov.Name(),
					"gate", priorGate, "caller_class", callerClass.String())
			}
		}
		return meta, false, nil
	}
	if err != nil && !ownerKeyed && fetched && !isReask(ctx, prov, err) {
		// An owner key failing says nothing about the shared source's health: it
		// is a different credential with its own allowance. Recording it would let
		// one exhausted owner key set the shared cooldown for every other render.
		entered := false
		if errors.Is(err, errRatingsStageDeadline) {
			entered = p.health.NoteStageCut(prov.Name(), callerClass)
		} else if recordsAgainstTheSource(ctx, err) {
			entered = p.health.Failure(prov.Name(), err, callerClass)
		}
		if entered {
			// The transition into cooldown, logged once, is what makes a failing
			// source visible instead of silently dropping its badge from every
			// render. Naming the reason matters as much: reporting a rejected
			// key or a malformed reply as a rate limit sends whoever reads this
			// to the wrong place.
			var rl *provider.RateLimitError
			reason, cause := "is failing", "outage"
			// Searching a mechanism's own name has to find the cause, not only
			// its consequences on every later render.
			gate := provider.GateFailureBreaker
			if errors.As(err, &rl) {
				reason, cause = "is rate-limited", "rate_limit"
				gate = provider.GateCooldown
			}
			// The class alone cannot say whether a person or an unnamed sweep
			// opened the gate: an unrecognised agent classifies as interactive
			// and widens the hold to both classes.
			p.log().WarnContext(ctx, "A ratings source "+reason+" and is held out until it recovers",
				"id", logging.RequestID(ctx), "source", prov.Name(),
				"gate", gate, "cause", cause, "caller_class", callerClass.String(),
				"caller_identified", provider.CallerClassIdentified(ctx),
				"user_agent", provider.CallerAgentFrom(ctx), "error", err)
		}
	}
	if good, age, ok := p.health.LastGoodAge(prov.Name(), key); ok {
		p.log().WarnContext(ctx, "A ratings source is degraded; serving its last known good result",
			"id", logging.RequestID(ctx), "source", prov.Name(),
			"media_id", req.MediaID, "outcome", outcomeRemembered,
			"age_ms", age.Milliseconds(), "error", err)
		return good, true, nil
	}
	if err == nil && meta != nil && len(meta.Ratings) == 0 && !ownerKeyed && fetched {
		// Nothing remembered and nothing returned. Counted so a run of empty
		// answers is visible on the admin view. Skipped for an owner-keyed
		// render, which does not speak for the shared source, and for a served
		// absence, which counts renders rather than anything the source did.
		p.health.Empty(prov.Name())
	}
	return meta, false, err
}

// ratingIDForSources swaps a non-IMDb id for the IMDb id the artwork source
// reported. Rating sources are keyed by IMDb id.
func ratingIDForSources(id string, meta *provider.MediaMeta) string {
	if meta == nil || meta.IMDbID == "" || strings.HasPrefix(id, "tt") {
		return id
	}
	// Episode ids carry season and episode after the title id; keep that tail.
	if _, season, episode, ok := parseEpisodeID(id); ok {
		return fmt.Sprintf("%s:%d:%d", meta.IMDbID, season, episode)
	}
	return meta.IMDbID
}

// errArtStageDeadline marks artwork that failed because this pipeline stopped
// waiting, rather than because no source had any. The two produce the same
// placeholder and must not be remembered the same way: a source with nothing is
// a fact about the title, and our own impatience is not.
var errArtStageDeadline = errors.New("artwork stage deadline")

// artStageCut is our stage cut, naming what was being waited on when it fired.
type artStageCut struct {
	waitingOn  string // the source being asked
	waitingFor string // metadata | image | episode
	waited     time.Duration
	err        error
}

func (c *artStageCut) Error() string   { return errArtStageDeadline.Error() + ": " + c.err.Error() }
func (c *artStageCut) Unwrap() []error { return []error{errArtStageDeadline, c.err} }

// defaultArtFetchTimeout bounds the source-artwork fetch absent an override
// from config. A normal fetch runs around a second; a stalled one otherwise
// holds a render slot idle, deepening the queue for everything behind it.
const defaultArtFetchTimeout = 5 * time.Second

// newArtFetchTransport is tuned for many concurrent renders fetching from a
// small set of art CDNs. The default transport's two idle connections per host
// serialize those renders behind a handful of sockets under load.
func newArtFetchTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = 100
	t.MaxIdleConnsPerHost = 16
	t.MaxConnsPerHost = 32
	t.IdleConnTimeout = 90 * time.Second
	t.ForceAttemptHTTP2 = true
	return t
}

// artworkCarriesTitle reports whether the surface being drawn already has the
// title in the picture, so the logo overlay would print it twice. It asks the
// surface actually chosen: backdrops usually carry no title, some do.
func artworkCarriesTitle(meta *provider.MediaMeta, mediaType string, cfg imageconfig.Config) bool {
	if meta == nil || mediaType == "logo" {
		return false
	}
	surface := selectSurfaceURL(meta, mediaType, cfg)
	if meta.PosterURL != "" && surface == meta.PosterURL {
		return !meta.PosterTextless
	}
	if meta.BackdropURL != "" && surface == meta.BackdropURL {
		return meta.BackdropHasTitle
	}
	return false
}

// New creates a Pipeline with the given provider registry.
func New(reg *provider.Registry) *Pipeline {
	p := &Pipeline{
		providers: reg,
		fetcher: &httpFetcher{client: &http.Client{
			Timeout:   defaultArtFetchTimeout,
			Transport: newArtFetchTransport(),
		}},
		logger:  slog.Default(),
		ratings: newRatingsCache(DefaultRatingsCacheTTL, slog.Default()),
		slow:    newSlowTitles(),
		marks:   newCustomMarkStore(slog.Default(), publicDial),
	}
	p.wireRatingsHealth()
	return p
}

// wireRatingsHealth lets the ratings cache ask whether a source is still
// producing ratings, which is what makes an absence safe to remember. The
// closure reads p.health when called rather than when built, so attaching a
// tracker and replacing the cache may happen in either order.
func (p *Pipeline) wireRatingsHealth() {
	if p.ratings == nil {
		return
	}
	p.ratings.answering = func(source, contentType string, within time.Duration) bool {
		return p.health.AnsweringFor(source, contentType, within)
	}
}

// artStageTimeout is how long the whole source-artwork stage may take, derived
// from the per-fetch budget so raising one raises the other and an operator has
// a single knob rather than two that can contradict each other.
func (p *Pipeline) artStageTimeout() time.Duration {
	return p.artStageTimeoutFor(p.queueWait)
}

func (p *Pipeline) artStageTimeoutFor(queueWait time.Duration) time.Duration {
	stage := 2 * p.artFetchTimeout()
	// A stage that outlives the queue's patience guarantees shedding: the slot
	// is still held by work that has not given up while everyone behind it is
	// already being refused. Three quarters leaves room for the ratings and the
	// compose that follow.
	if queueWait > 0 {
		if bound := queueWait * 3 / 4; bound < stage {
			stage = bound
		}
	}
	return stage
}

// SetRenderQueueWait tells the pipeline how long the queue in front of it waits
// for a slot, so the artwork stage can be held inside that window.
//
// The window wins even when it leaves less than one fetch: a render that cannot
// finish before the callers behind it are refused is not worth the slot it
// holds. That pairing is a misconfiguration rather than a trade-off, so it is
// said out loud instead of being resolved silently.
func (p *Pipeline) SetRenderQueueWait(d time.Duration) {
	if d <= 0 {
		return
	}
	p.queueWait = d
	if stage := p.artStageTimeoutFor(d); stage < p.artFetchTimeout() {
		p.log().Warn("The render queue gives up sooner than one artwork fetch can finish",
			"queue_wait", d, "artwork_stage", stage, "artwork_fetch", p.artFetchTimeout())
	}
}

// artFetchTimeout is the budget for a single artwork request.
func (p *Pipeline) artFetchTimeout() time.Duration {
	if f, ok := p.fetcher.(*httpFetcher); ok && f.client != nil && f.client.Timeout > 0 {
		return f.client.Timeout
	}
	return defaultArtFetchTimeout
}

// SetArtFetchTimeout overrides the source-artwork fetch timeout. No-op when
// the fetcher is a test double or d is not positive.
func (p *Pipeline) SetArtFetchTimeout(d time.Duration) {
	if d <= 0 {
		return
	}
	if f, ok := p.fetcher.(*httpFetcher); ok {
		f.client.Timeout = d
	}
}

// SetSourceArtCache keeps downloaded source images on disk under cacheDir, up to
// maxBytes, for ttl. A maxBytes of zero leaves the cache off. No-op when the
// fetcher is a test double.
func (p *Pipeline) SetSourceArtCache(cacheDir string, maxBytes int64, ttl time.Duration, logger *slog.Logger) {
	f, ok := p.fetcher.(*httpFetcher)
	if !ok || maxBytes <= 0 {
		return
	}
	store, err := newSourceArtCache(cacheDir, maxBytes, ttl, logger)
	if err != nil {
		p.log().Error("Could not enable the source image cache", "dir", cacheDir, "error", err)
		return
	}
	f.store = store
	p.log().Info("The source image cache is on", "dir", store.dir,
		"cap_mb", maxBytes>>20, "ttl", store.ttl)
}

// NewWithFetcher creates a Pipeline with a custom image fetcher (for testing).
func NewWithFetcher(reg *provider.Registry, f imageFetcher) *Pipeline {
	return &Pipeline{providers: reg, fetcher: f, logger: slog.Default()}
}

// log returns the pipeline logger, falling back to the slog default so a
// Pipeline built without one (e.g. a struct literal in a test) never panics.
func (p *Pipeline) log() *slog.Logger {
	if p.logger == nil {
		return slog.Default()
	}
	return p.logger
}

// Render executes the composition pipeline for the given request.
// Falls back to a type-colored placeholder if any step fails.
// What became of a source on this render, as a value rather than a shape. A
// reader that tells a hold-out from a remembered answer by which fields are
// present breaks silently the first time someone adds one of them.
const (
	outcomeHeldOut    = "held_out"
	outcomeRemembered = "remembered"
	// A refresh that failed behind a served cache entry. Nobody lost a badge to
	// it; it names spend and queue contention the render lines cannot show.
	outcomeRefreshHeldOut = "refresh_held_out"
	// Served from the ratings cache while the source was held out. Distinct from
	// remembered, which names the health tracker's smaller store, so the two can
	// be counted apart.
	outcomeCached = "cached"
	// Served from an expired ratings cache entry while the source was held out.
	outcomeStale = "stale"
)

func (p *Pipeline) Render(ctx context.Context, req Request) (*Result, error) {
	timings := newRenderTimings()
	defer func() { timings.log(ctx, p.log(), req) }()

	p.warnUnknownRatingSources(ctx, req.Config)
	req = p.resolveAnimeID(ctx, req)
	timings.mark("anime_id")
	dim := render.DimensionsForSize(req.MediaType, string(req.Config.Size))
	cacheKey := buildCacheKey(req)
	result := &Result{
		CacheKey:    cacheKey,
		ContentType: "image/png",
	}

	badgeCfg := imageconfigBadges{
		badges: req.Config.Badges,
		hidden: req.Config.QualityBadgesHidden,
	}
	// A request that already names an IMDb id needs nothing from the artwork
	// fetch, so the addon is asked alongside it rather than after it. That fetch
	// is serial and, on a title no source has cached, the longest phase of the
	// render. A TMDB id has to wait: resolving it is what the fetch does.
	var resolveQuality qualityResolver
	if strings.HasPrefix(req.MediaID, "tt") {
		resolveQuality = p.startQualityDetect(ctx, badgeCfg, req.ContentType, req.MediaID)
	}

	// Which provider supplies the artwork can depend on the kind of title, and
	// the fetch below is what would otherwise settle that first. When an
	// override is configured the kind is resolved here instead, and the answer
	// is carried forward so the lookup runs once.
	animeKnown := false
	isAnime := false
	// The kind is resolved once and reused: both per-type overrides read it, and
	// a bare /poster/tt... request carries no ?type= for either to work from.
	contentKind := req.ContentType
	if imageconfig.HasPerTypeArtwork(req.Config) || imageconfig.HasPerTypeRatings(req.Config) {
		contentKind = p.resolveContentKind(ctx, req)
		timings.mark("content_kind")
		// Hand the resolved kind down to the rating sources. Without it a series
		// spends a wasted lookup on every source that keys by type.
		if req.ContentType == "" && contentKind != "" {
			req.ContentType = contentKind
		}
	}
	if imageconfig.HasPerTypeArtwork(req.Config) {
		isAnime = p.isAnimeTitle(ctx, req)
		animeKnown = true
		req.Config.ArtworkSource = imageconfig.ArtworkSourceFor(req.Config, contentKind, isAnime)
	}

	sourceBytes, meta, ratingID, artworkFrom, artworkURL, err := p.fetchSourceImageAndMeta(ctx, req)
	result.ArtworkURL = artworkURL
	timings.mark("artwork")

	// The flag is on the title, not on the image, and only search accepts a
	// filter — so any path that fetches by id renders whatever artwork a flagged
	// record carries. Substituted rather than refused: a rendered URL previews
	// itself wherever it is pasted, so it has to fail as an image, and a 404
	// fails invisibly and is retried.
	if meta != nil && meta.Adult {
		p.log().WarnContext(ctx, "The title is flagged adult; serving a placeholder in place of its artwork",
			"id", logging.RequestID(ctx),
			"media_type", req.MediaType, "media_id", req.MediaID,
			"artwork_source", string(req.Config.ArtworkSource))
		result.ImageBytes = render.PlaceholderPNG(req.MediaType)
		result.Placeholder = true
		return result, nil
	}

	if err != nil || len(sourceBytes) == 0 {
		attrs := []any{"id", logging.RequestID(ctx),
			"media_type", req.MediaType, "media_id", req.MediaID,
			"artwork_source", string(req.Config.ArtworkSource),
			"artwork_url", artworkURL, "error", err}
		var cut *artStageCut
		if errors.As(err, &cut) {
			attrs = append(attrs, "waiting_on", cut.waitingOn, "waiting_for", cut.waitingFor, "waited_ms", cut.waited.Milliseconds(),
				"caller_class", provider.CallerClassFrom(ctx).String())
		}
		p.log().WarnContext(ctx, "No source artwork was available; serving a placeholder", attrs...)
		result.ImageBytes = render.PlaceholderPNG(req.MediaType)
		result.Placeholder = true
		result.PlaceholderIsOurs = errors.Is(err, errArtStageDeadline)
		return result, nil
	}

	srcImg, err := decodeImage(sourceBytes)
	timings.mark("decode")
	if err != nil {
		p.log().WarnContext(ctx, "The source artwork could not be decoded; serving a placeholder",
			"id", logging.RequestID(ctx),
			"media_type", req.MediaType, "media_id", req.MediaID,
			"bytes", len(sourceBytes), "error", err)
		result.ImageBytes = render.PlaceholderPNG(req.MediaType)
		result.Placeholder = true
		return result, nil
	}

	// A box larger than the source invents pixels: the artwork gains no detail
	// and the scale costs the same as a real one. Logos are excluded because
	// they letterbox rather than cover-crop, which is not the fit this measures.
	if req.MediaType != "logo" {
		dim = capToSource(dim, srcImg.Bounds(), render.DimensionsForSize(req.MediaType, "normal"))
	}

	// The scale reads only the source and the box, so every media type but logo
	// runs it while the rating fan-out is in flight. The logo branch sizes a
	// band from the rating strip and stays sequential.
	usesBackdrop := req.MediaType == "backdrop" ||
		(req.MediaType == "poster" && req.Config.BackdropAsPoster) ||
		req.MediaType == "thumbnail"
	var (
		earlyResized image.Image
		earlyTook    time.Duration
		earlyDone    chan struct{}
	)
	if req.MediaType != "logo" {
		earlyDone = make(chan struct{})
		go func() {
			defer close(earlyDone)
			defer func() {
				if v := recover(); v != nil {
					logRenderPanic(ctx, "resize", v)
					earlyResized = nil
				}
			}()
			started := time.Now()
			// Saliency-aware cropping for the backdrop family, so off-centre
			// subjects are not clipped by a naive centre crop.
			if usesBackdrop {
				earlyResized = resizeFitSmart(srcImg, dim.Width, dim.Height)
			} else {
				earlyResized = resizeFit(srcImg, dim.Width, dim.Height)
			}
			earlyTook = time.Since(started)
		}()
	}

	// Collect ratings up front so the logo letterbox can reserve a clear band
	// for the rating strip beneath the wordmark. ratingID differs from
	// req.MediaID for episodes, so per-episode ratings resolve correctly.
	ratingReq := req
	ratingReq.MediaID = ratingIDForSources(ratingID, meta)
	// Series-level sources are asked about this instead. The anime map is keyed
	// on series ids, so an episode tconst matches nothing in it.
	ratingReq.seriesID = titleID(req.MediaID)
	if series, season, episode, ok := parseEpisodeID(req.MediaID); ok {
		season, episode, _ = p.alignAiredSeason(series, season, episode)
		if meta != nil && meta.LocatedSeason > 0 {
			season, episode = meta.LocatedSeason, meta.LocatedEpisode
		}
		ratingReq.episode = &episodeRef{series: series, season: season, number: episode}
	}
	ratingReq.artworkFrom = artworkFrom
	if meta != nil {
		// FetchEpisode sends no language, so the name is always TMDB's en-US one.
		ratingReq.episodeName = meta.EpisodeName
	}
	// A TMDB id only becomes an IMDb one here, so this is the earliest the addon
	// can be asked about it. Either way the call overlaps the rating fan-out and
	// is awaited only once the badge row is about to be drawn.
	if resolveQuality == nil {
		resolveQuality = p.startQualityDetect(ctx, badgeCfg, req.ContentType, ratingReq.MediaID)
	}
	// Custom marks load alongside the rating fan-out.
	type marksResult struct {
		marks  map[string]customMark
		failed bool
	}
	marksDone := make(chan marksResult, 1)
	go func() {
		defer func() {
			if v := recover(); v != nil {
				logRenderPanic(ctx, "custom marks", v)
				marksDone <- marksResult{nil, true}
			}
		}()
		m, failed := p.marks.resolve(ctx, selectedMarkURLs(req.Config))
		marksDone <- marksResult{m, failed}
	}()
	ratingsCtx, faults := withFaultRetry(ctx)
	ratingsCtx, staleRatings := withStaleRatings(ratingsCtx)
	var allRatings []provider.Rating
	var ratingProviders []string
	var degraded, sourceFault, queueHeld bool
	if meta != nil && !meta.RatingsHeldUntil.IsZero() {
		// An episode with no ratings of its own yet would otherwise show the
		// series', read as the episode's.
		result.FreshFor = time.Until(meta.RatingsHeldUntil)
		p.log().DebugContext(ctx, "Drew no ratings on an episode that has none of its own yet",
			"id", logging.RequestID(ctx), "media_id", req.MediaID, "held_until", meta.RatingsHeldUntil)
	} else {
		allRatings, ratingProviders, degraded, sourceFault, queueHeld, _ = p.collectRatingsWithProviders(ratingsCtx, ratingReq, meta)
	}
	timings.mark("ratings")
	// Resolved here, where the title's identity is, so the draw path receives an
	// answer rather than an id and never needs to know a bundled list exists.
	facts := titleFactsFor(meta, req.MediaID)
	marks := <-marksDone
	facts.customMarks = marks.marks
	facts.keepRTMarks = req.Config.CustomIconKeepRTMarks
	// The ranking finishes building after the process starts, so a meta cached
	// before then carries rank 0 and keeps it for the ratings cache TTL. Read
	// the live table instead of trusting what the cache handed back.
	p.applyTopRatedRank(meta, req.MediaID)
	result.RatingProviders = ratingProviders
	result.StaleRatings = staleRatings.Load()
	result.FreshFor = faults.capFreshFor(result.FreshFor)
	result.Degraded = degraded
	result.DegradedByUs = degraded && !sourceFault
	result.DegradedByQueue = result.DegradedByUs && queueHeld
	if degraded && sourceFault {
		result.FaultRetryIn = faults.after()
	}
	if req.ArtworkURL != "" && artworkURL != provider.TMDBImageAt(req.ArtworkURL, req.MediaType, string(req.Config.Size)) {
		if !result.Degraded {
			result.Degraded, result.DegradedByUs = true, true
		}
	}
	// A custom icon that failed draws the bundled one; caching that for the
	// full TTL would keep it long after the icon's host recovers.
	if marks.failed {
		result.Degraded = true
		result.DegradedByUs = false
		result.DegradedByQueue = false
		result.FaultRetryIn = 0
	}
	// A held-out source keeps its place in the strip so the gap is visible.
	// Kept out of allRatings deliberately: that list feeds the average, the
	// ring and the score bar, and a placeholder carries no score to average.
	// A rating resting on a handful of votes claims more than it can support, so
	// it is dropped before the average, the ring and the bar see it.
	allRatings, thinSources := splitThinRatings(allRatings, req.Config)
	for _, name := range thinSources {
		p.log().DebugContext(ctx, "Hid a rating with too few votes to mean anything",
			"source", name, "media_id", req.MediaID)
	}
	stripRatings := allRatings
	// A source that is held out is not marked. At that moment we cannot tell a
	// rating we failed to reach from one that never existed, and the second is
	// the common case: measured 2026-09-04, an unreachable Letterboxd is wrong
	// on 78% of series, and Roger Ebert is wrong on 44% of films.
	//
	// A rating hidden for thin votes still is. There we fetched the score and
	// chose not to show it, so the mark states a fact, and only someone who
	// turned the minimum-votes filter on ever sees it.
	if req.Config.RatingUnavailableMark {
		for _, name := range thinSources {
			stripRatings = append(stripRatings, provider.Rating{Source: name, Unavailable: true, Withheld: true})
		}
	}
	if animeKnown {
		meta.IsAnime = isAnime
	} else {
		meta.IsAnime = p.isAnimeTitle(ctx, req)
	}
	timings.mark("anime_lookup")

	// The kind of title is only known once the anime lookup has answered, so the
	// per-type rating override is resolved here and every consumer below reads
	// the one list. Without an override this is exactly cfg.Ratings.
	req.Config.Ratings = imageconfig.RatingsFor(req.Config, contentKind, meta.IsAnime)

	var resized image.Image
	switch req.MediaType {
	case "logo":
		// Letterbox the logo above a clear band reserved for the rating strip so
		// rating/age overlays sit beneath the wordmark instead of cropping it.
		// The logo is still letterboxed, never cover-cropped.
		logoH := dim.Height
		if band := ratingsBandHeight(req.MediaType, dim.Width, dim.Height, stripRatings, req.Config, facts); band > 0 {
			if maxBand := dim.Height / 2; band > maxBand {
				band = maxBand
			}
			logoH = dim.Height - band
		}
		boxed := resizeContain(srcImg, dim.Width, logoH)
		canvas := image.NewNRGBA(image.Rect(0, 0, dim.Width, dim.Height))
		// A "dark" logo background fills the otherwise-transparent canvas with an
		// opaque dark panel, so a light wordmark reads on a pale surface behind it.
		if req.Config.LogoBackground == "dark" {
			draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: color.NRGBA{R: 18, G: 20, B: 26, A: 255}}, image.Point{}, draw.Src)
		}
		draw.Draw(canvas, image.Rect(0, 0, dim.Width, logoH), boxed, image.Point{}, draw.Over)
		resized = canvas
	default:
		<-earlyDone
		resized = earlyResized
	}
	if resized == nil {
		return nil, errors.New("resizing the artwork failed")
	}

	// Convert to NRGBA once — all overlay functions draw in-place.
	composed := toNRGBA(resized)
	if req.MediaType == "logo" {
		timings.mark("resize")
	} else {
		timings.recordOverlapped("resize", earlyTook)
	}

	scale := overlayScale(frameScale(req.MediaType, composed.Bounds().Dx(), req.Config.Size), composed.Bounds().Dy())

	// The bottom fade and blur sit on the bare art, under the logo and every badge.
	if req.MediaType == "poster" || (req.MediaType != "logo" && req.Config.BackdropLogo) {
		drawBottomLook(composed, bottomLookFromConfig(req.Config))
	}

	// occ tracks regions claimed by overlays so corner-anchored badges and the
	// average-rating ring are placed without overlapping one another or, on the
	// logo media type, the wordmark itself.
	occ := newOccupancy(composed.Bounds()).withInsetX(thumbnailSafeInsetPx(req.MediaType, composed.Bounds().Dx(), req.Config))
	if req.MediaType == "logo" {
		// Reserve the wordmark's content box so no overlay draws over the title.
		occ.reserve(nonTransparentBounds(composed))
	}

	// A bottom-centre clean label owns the poster's foot, so it is drawn first
	// and everything bottom-anchored stacks above it.
	cleanBand := 0
	if cleanBandActive(req.MediaType, req.Config, len(meta.Genres) > 0 || req.Config.GenrePlaceholder) {
		cleanBand = drawCleanGenreBand(composed, meta.Genres, scale, occ, genreOptsFromConfig(req.Config, meta.IsAnime, statedContentKind(req)))
		if l := req.Config.RatingsLayout; l == "" || l == imageconfig.LayoutBottom {
			req.Config.RatingBadgeOffsetY -= cleanBand
		}
	}

	var ratingsH int
	// The presentation mode decides how ratings appear. "none" hides them;
	// "editorial" replaces the badge strip with a genre label above a large
	// score; anything else uses the standard badge strip.
	switch req.Config.RatingPresentation {
	case "none":
		// Ratings intentionally hidden.
	case "editorial":
		if len(allRatings) > 0 && len(req.Config.Ratings) > 0 {
			drawEditorialRating(composed, allRatings, meta.Genres, req.Config, scale, occ)
		}
	case "minimal":
		if len(allRatings) > 0 && len(req.Config.Ratings) > 0 {
			drawMinimalRating(composed, allRatings, meta.Genres, meta.IsAnime, req.Config, scale, occ)
		}
	case "dual":
		if len(allRatings) > 0 && len(req.Config.Ratings) > 0 {
			drawDualRating(composed, allRatings, meta.Genres, meta.IsAnime, req.Config, scale, occ, true)
		}
	case "dual-minimal":
		if len(allRatings) > 0 && len(req.Config.Ratings) > 0 {
			drawDualRating(composed, allRatings, meta.Genres, meta.IsAnime, req.Config, scale, occ, false)
		}
	case "average":
		if len(allRatings) > 0 && len(req.Config.Ratings) > 0 {
			drawAverageRating(composed, allRatings, meta.Genres, meta.IsAnime, req.Config, scale, occ)
		}
	case "scorebar":
		// Replace the badge strip with a single full-width score bar coloured by
		// the aggregate score.
		if len(allRatings) > 0 && len(req.Config.Ratings) > 0 {
			drawAggregateBar(req.MediaType, composed, allRatings, req.Config, meta.Genres, meta.IsAnime)
		}
	default:
		// Gated on the list it draws, not on allRatings. An outage that takes
		// every configured source leaves allRatings empty, and gating on that
		// drew nothing in the one case this exists for.
		if len(stripRatings) > 0 && len(req.Config.Ratings) > 0 {
			ratingsH = drawBadgesInPlace(req.MediaType, composed, stripRatings, req.Config, facts)
		}
	}
	if ratingsH > 0 {
		// Reserve the full-width band the ratings strip occupies so corner
		// overlays (notably the ring) float clear of it. The strip is drawn with
		// its own vertical offset, so the band carries the same offset or a
		// corner overlay avoids where the strip is not.
		_, stripOffsetY := ratingStripOffsets(req.Config)
		band := int(20*scale + 0.5)
		for _, r := range ratingBands(composed.Bounds(), ratingsH, band, stripOffsetY, req.Config.RatingsLayout) {
			occ.reserve(r)
		}
	}
	// The hanging tab is pinned to the top edge and cannot shift, so it reserves
	// before every corner plate. The pill style places like a plate and stays below.
	trendRank, trendRanked := 0, false
	if req.Config.TrendingRank {
		trendRank, trendRanked = p.trendingRankOf(ctx, req, meta)
	}
	if trendRanked && req.Config.TrendingTagStyle != "pill" {
		drawTrendingRankTab(composed, occ, trendRank, req.Config, scale)
	}
	if showQualityBadges(req.Config) {
		badges := req.Config.Badges
		verified := false
		if resolveQuality != nil {
			badges, verified = resolveQuality()
			timings.mark("quality")
			// An unverified row is the picked badges drawn on trust. Holding it
			// for the full TTL would keep an addon's outage on the poster long
			// after the addon came back.
			if !verified {
				result.Degraded = true
				result.DegradedByUs = false
				result.FaultRetryIn = 0
			}
		}
		badges = applyQualityMode(badges, req.Config.QualityBadgesMode, verified)
		if len(badges) > 0 {
			drawQualityBadges(composed, badges, scale, occ, qualityOptsFromConfig(req.Config))
		}
	}
	// Before the badges below, so the occupancy map keeps them clear of it.
	// The age rating is one of its three parts; the line stands without it.
	drawMetaLine(composed, *meta, req.Config, scale, occ)
	if req.Config.AgeRating && (meta.ContentRating != "" || req.Config.AgeRatingPlaceholder) {
		drawAgeRatingBadge(composed, meta.ContentRating, req.Config.AgeRatingPos, scale, occ, ageOptsFromConfig(req.Config))
	}
	if req.Config.ReleaseStatus {
		// The badge names the next thing that happens to a title, and falls back
		// to the last thing that did. A film in cinemas with a digital date
		// still ahead answers when it reaches home rather than repeating where
		// it is now.
		mode := releaseCase(req.Config)
		upcoming, status := meta.UpcomingRelease, meta.ReleaseStatus
		if req.Config.ReleaseStatusPreferDisc {
			if meta.Disc.Next.Kind != "" {
				upcoming = meta.Disc.Next
			}
			if meta.Disc.Landed {
				status = "physical"
			}
		}
		label, accent, ok := upcomingReleaseLabelAs(upcoming, req.Config.ReleaseStatusDateFormat, mode != "upper")
		outAtHome := status == "digital" || status == "physical"
		if !ok && (!req.Config.ReleaseStatusHideDigital || !outAtHome) {
			if status == "physical" {
				label, accent, ok = discReleaseLabel(meta.Disc.Format, req.Config.Language, mode)
			} else {
				label, accent, ok = releaseStatusLabel(status, req.Config.Language)
				label = releaseLabelInCase(label, mode)
			}
		}
		if ok {
			drawReleaseBadge(composed, label, accent, req.Config.ReleaseStatusPos, scale, occ, releaseStatusOptsFromConfig(req.Config))
		}
	}
	if req.Config.TopRated && meta.TopRatedRank > 0 {
		drawTopRatedBadge(composed, meta.TopRatedRank, req.Config.TopRatedPos, scale, occ, topRatedOptsFromConfig(req.Config))
	}
	if req.Config.Awards && meta.Awards.Has() {
		drawAwardsBadge(composed, meta.Awards, req.Config.AwardsPos, scale, occ, awardsOptsFromConfig(req.Config))
	}
	if req.Config.Stinger && meta.Stinger.Has() {
		drawStingerBadge(composed, meta.Stinger, req.Config.StingerPos, scale, occ, stingerOptsFromConfig(req.Config))
	}
	logosHeldBack := func() {
		p.log().WarnContext(ctx, "A studio or service logo could not be fetched; serving the artwork without it",
			"id", logging.RequestID(ctx), "media_id", req.MediaID)
		result.Degraded = true
		result.DegradedByUs = false
		result.FaultRetryIn = 0
	}
	if req.Config.Studio {
		if !drawStudioBadge(composed, meta, scale, occ, req.Config) {
			logosHeldBack()
		}
	}
	if trendRanked && req.Config.TrendingTagStyle == "pill" {
		drawTrendingRankTab(composed, occ, trendRank, req.Config, scale)
	}
	// The ring claims its corner before the strips do. It is a fixed circle that
	// can neither narrow nor move, while a genre strip can drop a genre and a
	// provider row can drop a chip, so reserving it first is what leaves the
	// elastic overlays something to measure against. It also now precedes the
	// trending tag and the aggregate bar, both of which can move and it cannot.
	if req.Config.RatingRing {
		drawAverageRatingRing(composed, allRatings, req.Config, scale, occ)
	}
	if cleanBand == 0 && req.Config.Genre && (len(meta.Genres) > 0 || req.Config.GenrePlaceholder) {
		drawGenreBadge(composed, meta.Genres, req.Config.GenrePos, scale, occ, genreOptsFromConfig(req.Config, meta.IsAnime, statedContentKind(req)))
	}
	if req.Config.Providers && len(meta.WatchProviders) > 0 {
		if !drawProviderBadges(composed, selectProviders(meta.WatchProviders, req.Config), scale, occ, providerOptsFromConfig(req.Config)) {
			logosHeldBack()
		}
	}
	if req.Config.AggregateBar {
		drawAggregateBar(req.MediaType, composed, allRatings, req.Config, meta.Genres, meta.IsAnime)
	}
	if req.Config.Trending && p.isTrending(ctx, req, meta) {
		drawTrendingBadgeSurfaced(composed, scale, occ, trendingStyleFromConfig(req.Config.TrendingStyle), req.Config.TrendingPos, req.Config.TrendingTextColor, req.Config.TrendingTagStyle, trendingOptsFromConfig(req.Config))
	}
	// Show the logo overlay when explicitly requested OR when the user has
	// chosen to use the backdrop as a poster (backdrop images don't carry
	// baked-in title text, so the overlay is the only way to show the title).
	// Auto-enable the logo overlay only when an actual backdrop is in use.
	// If BackdropURL is empty the pipeline falls back to poster artwork (which
	// already carries baked-in title text), so adding a logo overlay there would
	// double-stamp the title.
	//
	// "Clean" artwork is the textless base with the title logo composited back
	// on top — that logo overlay is exactly what distinguishes it from plain
	// "textless", which leaves the art bare. (Not on the logo surface, whose
	// base image is already the wordmark.)
	// A "clean" request no source could honour comes back as ordinary art with
	// the title baked in. Compositing the logo onto that prints the title twice,
	// so the overlay asks what actually arrived rather than what was asked for.
	// Only art taken from the poster can carry a baked-in title; a backdrop is
	// language-neutral by nature.
	cleanOverlay := req.Config.TextPreference == imageconfig.TextClean && req.MediaType != "logo"
	// Whether the title is already in the artwork is a property of the artwork,
	// not of the switch that asked for the logo, and it is asked of whichever
	// surface is actually being drawn. Backdrops usually carry no title; some do.
	titleAlreadyDrawn := artworkCarriesTitle(meta, req.MediaType, req.Config)
	wantsLogoOverlay := (req.Config.BackdropLogo || cleanOverlay ||
		(req.MediaType == "poster" && req.Config.BackdropAsPoster && meta.BackdropURL != "")) &&
		!titleAlreadyDrawn
	timings.mark("overlays")
	if wantsLogoOverlay && meta.LogoURL != "" {
		p.log().DebugContext(ctx, "Overlaying a title logo",
			"id", logging.RequestID(ctx), "logo_url", meta.LogoURL,
			"language", req.Config.Language, "clean", cleanOverlay)
		if logoBytes, err := p.fetcher.Fetch(ctx, meta.LogoURL); err == nil {
			drawBackdropLogoOverlay(composed, logoBytes, ratingsH, logoOptsFromConfig(req.Config))
		} else {
			// The poster is served titleless, indistinguishable from deliberate
			// textless art. Marking it degraded caps its cache TTL so a transient
			// fetch failure is not frozen for the full retention.
			p.log().WarnContext(ctx, "The title logo could not be fetched; serving the poster without it",
				"id", logging.RequestID(ctx),
				"media_id", req.MediaID, "logo_url", meta.LogoURL, "error", err)
			result.Degraded = true
			result.DegradedByUs = false
			result.FaultRetryIn = 0
		}
		timings.mark("logo_overlay")
	} else if wantsLogoOverlay {
		// Wanted an overlay but no logo URL arrived. Usually permanent for a
		// title, so it is not marked degraded; logged apart from a fetch failure
		// because the two share a symptom.
		p.log().DebugContext(ctx, "A title logo overlay was wanted but no logo URL was available",
			"id", logging.RequestID(ctx), "media_id", req.MediaID)
	}

	if req.MediaType == "poster" && req.Config.WatchedProgress && req.WatchedPercent > 0 {
		drawWatchedBar(composed, req.WatchedPercent, req.Config)
	}

	data, contentType, err := render.Encode(composed, req.MediaType, string(req.Config.Size),
		render.Format(req.Config.OutputFormat), req.Config.OutputQuality)
	timings.mark("encode")
	if err != nil {
		p.log().WarnContext(ctx, "The composed artwork could not be encoded; serving a placeholder",
			"id", logging.RequestID(ctx),
			"media_type", req.MediaType, "media_id", req.MediaID, "error", err)
		result.ImageBytes = render.PlaceholderPNG(req.MediaType)
		result.Placeholder = true
		return result, nil
	}

	result.ImageBytes = data
	result.ContentType = contentType
	return result, nil
}

// identifyEpisode asks TMDB which episode an IMDb id names. Only a tt-id can be
// one: every other form either carries the numbers already or names a title.
//
// The answer costs the /find that resolving the tt-id would have made anyway,
// so long as the caller addresses the series numerically afterwards.
func (p *Pipeline) identifyEpisode(ctx context.Context, mediaID string) (series string, season, episode int, ok bool) {
	if !strings.HasPrefix(mediaID, "tt") {
		return "", 0, 0, false
	}
	ident, isIdent := p.providers.Get("tmdb").(provider.EpisodeIdentifier)
	if !isIdent {
		return "", 0, 0, false
	}
	seriesID, s, e, found, err := ident.IdentifyEpisode(ctx, mediaID)
	if err != nil {
		p.log().DebugContext(ctx, "Could not tell whether the id names an episode",
			"id", logging.RequestID(ctx), "media_id", mediaID, "error", err)
		return "", 0, 0, false
	}
	if !found {
		return "", 0, 0, false
	}
	return seriesID, s, e, true
}

// parseEpisodeID detects an episode identifier of the form
// "<series>:<season>:<episode>" — the Stremio/AIOMetadata format for series
// episodes, where <series> may be an IMDb tt-id, "tmdb:<id>", or a bare numeric
// TMDB id (e.g. "tt0903747:1:1", "tmdb:1396:1:1"). Anime episode schemes
// (kitsu:/mal:) are left to their own providers and not matched here.
func parseEpisodeID(id string) (series string, season, episode int, ok bool) {
	parts := strings.Split(id, ":")
	if len(parts) < 3 {
		return "", 0, 0, false
	}
	e, err1 := strconv.Atoi(parts[len(parts)-1])
	s, err2 := strconv.Atoi(parts[len(parts)-2])
	if err1 != nil || err2 != nil {
		return "", 0, 0, false
	}
	series = strings.Join(parts[:len(parts)-2], ":")
	// TMDB seasons can be 0 (specials); episodes are 1-based.
	if series == "" || s < 0 || e < 1 {
		return "", 0, 0, false
	}
	if !looksLikeTitleID(series) {
		return "", 0, 0, false
	}
	return series, s, e, true
}

// recoverAnimeSeasonSlot corrects an episode id whose season position holds an
// anime catalogue id, as "tt5607616:11209:1" does: 11209 is Re:Zero's Kitsu id
// and no series has a season 11209. Callers outside XRDB build this shape by
// joining a resolved IMDb id to the tail of a Kitsu episode id.
//
// A candidate is accepted only when the id maps to this same series, so a number
// that happens to be another title's id is refused rather than rendering the
// wrong programme. Services disagreeing about the same number refuse too.
func (p *Pipeline) recoverAnimeSeasonSlot(ctx context.Context, series string, season, episode int) (int, int, bool) {
	resolver, ok := p.anime.(animeSeasonResolver)
	if !ok || resolver == nil || series == "" || season <= 0 {
		return season, episode, false
	}
	// A number the dataset names as a season of this series is a season, however
	// large. Asking the data rather than bounding the number means a series with
	// a small catalogue id keeps its own seasons, and one with six hundred of
	// them keeps those too.
	if resolver.KnowsTMDBSeason(series, season) {
		return season, episode, false
	}
	var found animemap.SeasonMapping
	any := false
	refusals := make([]string, 0, 4)
	named := false
	for _, service := range animeServices {
		m, refusal := resolver.SeasonForAnimeID(service+":"+strconv.Itoa(season), series)
		if refusal != animemap.SeasonResolved || !m.Resolved() {
			refusals = append(refusals, service+"="+string(refusal))
			// An id belonging to another series says nothing about this one.
			if refusal != animemap.SeasonNoRows && refusal != animemap.SeasonWrongSeries {
				named = true
			}
			continue
		}
		if any && (m.TMDBSeason != found.TMDBSeason || m.EpisodeDelta != found.EpisodeDelta) {
			p.logSeasonSlotDeclined(ctx, series, season, []string{"services_disagree"}, true)
			return season, episode, false
		}
		found, any = m, true
	}
	if !any {
		if s2, ok := p.statedSeasonFor(series, season); ok {
			return s2, episode, true
		}
		if s2, ok := p.firstSeasonByElimination(series, season); ok {
			return s2, episode, true
		}
		p.logSeasonSlotDeclined(ctx, series, season, refusals, named || p.namesThisSeries(series, season))
		return season, episode, false
	}
	return found.TMDBSeason, episode + found.EpisodeDelta, true
}

// alignAiredSeason converts an aired season TMDB does not have into the TMDB
// season and episode holding it. TMDB files some anime as one long season, so
// "tt26743760:2:4" is TMDB 1x28.
//
// Only a season the dataset does not name as a TMDB season is touched, and only
// when the dataset places it.
func (p *Pipeline) alignAiredSeason(series string, season, episode int) (int, int, bool) {
	if series == "" || season <= 0 {
		return season, episode, false
	}
	aired, ok := p.anime.(animeAiredSeasonResolver)
	if !ok || aired == nil {
		return season, episode, false
	}
	if known, ok := p.anime.(animeSeasonResolver); ok && known.KnowsTMDBSeason(series, season) {
		return season, episode, false
	}
	m, refusal := aired.SeasonFor(series, season)
	if refusal != animemap.SeasonResolved || !m.Resolved() || m.TMDBSeason == season {
		return season, episode, false
	}
	return m.TMDBSeason, episode + m.EpisodeDelta, true
}

// animeServices are the catalogues a number in the season position might be an
// id from, tried in order.
var animeServices = []string{"kitsu", "mal", "anilist", "anidb"}

// namesThisSeries reports whether the number, read as an anime id on any
// service, names this series. An id absent from the season index refuses as
// no_rows whether or not it is an anime id, so this is what separates a
// catalogue id we could not place from a number that was never one.
func (p *Pipeline) namesThisSeries(series string, season int) bool {
	namer, ok := p.anime.(animeSeriesNamer)
	if !ok || namer == nil {
		return false
	}
	for _, service := range animeServices {
		if namer.NamesSeries(service+":"+strconv.Itoa(season), series) {
			return true
		}
	}
	return false
}

// statedSeasonFor places an anime id that names a TMDB season outright but no
// aired season, which keeps it out of the season index entirely.
//
// Taken only when nothing else of that series names the same TMDB season, so the
// episodes begin at its first and no offset is needed.
func (p *Pipeline) statedSeasonFor(series string, season int) (int, bool) {
	resolver, ok := p.anime.(animeStatedSeasonResolver)
	if !ok || resolver == nil {
		return 0, false
	}
	for _, service := range animeServices {
		if s2, ok := resolver.SoleClaimOfStatedSeason(service+":"+strconv.Itoa(season), series); ok {
			return s2, true
		}
	}
	return 0, false
}

// locateEpisode asks TMDB where an episode it did not find sits, for a series
// that numbers episodes on across seasons.
func (p *Pipeline) locateEpisode(ctx context.Context, series string, season, episode int) (int, int, bool) {
	locator, ok := p.providers.Get("tmdb").(episodeLocator)
	if !ok || locator == nil || series == "" {
		return 0, 0, false
	}
	return locator.LocateEpisode(ctx, strings.TrimPrefix(series, "tmdb:"), season, episode)
}

func (p *Pipeline) imdbEpisode(series string, season, episode int) (string, int, []int, bool) {
	index, ok := p.Provider("imdb_local").(imdbEpisodeIndex)
	if !ok || index == nil {
		return "", 0, nil, false
	}
	return index.IMDbEpisode(series, season, episode)
}

// coversThrough reports whether IMDb's first seasons, up to at least season,
// add up to exactly tmdbEpisodes. IMDb lists announced seasons TMDB has not
// filed yet, so only a prefix has to match.
func coversThrough(perSeason []int, season, tmdbEpisodes int) bool {
	sum := 0
	for i, n := range perSeason {
		sum += n
		if i+1 >= season && sum == tmdbEpisodes {
			return true
		}
		if sum > tmdbEpisodes {
			return false
		}
	}
	return false
}

func (p *Pipeline) onlySeasonEpisodes(ctx context.Context, series string) (int, bool) {
	counter, ok := p.providers.Get("tmdb").(onlySeasonCounter)
	if !ok || counter == nil || series == "" {
		return 0, false
	}
	return counter.OnlySeasonEpisodes(ctx, strings.TrimPrefix(series, "tmdb:"))
}

// minCatalogueSeasonSlot is the smallest season number read as a catalogue id.
// Below it the number is a real season in a numbering TMDB merges into one
// (Dandadan: IMDb S2E1 is TMDB S1E13), and the episode is left unplaced.
const minCatalogueSeasonSlot = 100

// seriesHasOneSeason reports whether TMDB files the series under exactly one
// season. False when it cannot say, so an unreachable or unknown series leaves
// the render exactly as it is today.
func (p *Pipeline) seriesHasOneSeason(ctx context.Context, series string) bool {
	counter, ok := p.providers.Get("tmdb").(seriesSeasonCounter)
	if !ok || counter == nil || series == "" {
		return false
	}
	n, ok := counter.SeasonCount(ctx, strings.TrimPrefix(series, "tmdb:"))
	return ok && n == 1
}

// firstSeasonByElimination places an anime id whose series records no season at
// all. Nothing states which season it is, and nothing else could be: it is the
// only entry mapping to that series, so its episodes are the first season.
//
// Narrow on purpose. A series with several entries refuses, because which one
// comes first is exactly what the missing data would have said, and a series
// with any season recorded is a different case that this must not touch.
func (p *Pipeline) firstSeasonByElimination(series string, season int) (int, bool) {
	namer, ok := p.anime.(animeSeriesNamer)
	if !ok || namer == nil {
		return 0, false
	}
	for _, service := range animeServices {
		if namer.SoleSeasonlessSeries(service+":"+strconv.Itoa(season), series) {
			return 1, true
		}
	}
	return 0, false
}

// logSeasonSlotDeclined records a recovery that did not happen, which is
// otherwise invisible: the render simply 404s with no artwork.
//
// named is true when the number is an anime id naming this series, whether that
// came from a refusal other than no_rows or from the reverse index. That is the
// population a fix would reach, so it goes to info. Everything else is at debug,
// because an ordinary episode of a series the anime dataset has never heard of
// reaches here too and there are far more of those.
//
// The reverse index is what makes the split honest. Reading the refusal alone
// undercounts badly: an entry is absent from the season index unless it carries
// both a TVDB and a TMDB season, so an anime id with one or neither refuses as
// no_rows, exactly as a number that was never an id does.
func (p *Pipeline) logSeasonSlotDeclined(ctx context.Context, series string, season int, refusals []string, named bool) {
	log, msg := p.log().DebugContext, "Left an unrecognised season number alone"
	if named {
		log, msg = p.log().InfoContext, "An anime id in the season position could not be converted"
	}
	log(ctx, msg,
		"id", logging.RequestID(ctx), "series", series,
		"season_slot", season, "refusals", strings.Join(refusals, ","))
}

// looksLikeTitleID reports whether s can stand alone as a title id: a tt-id, or
// one whose last colon-segment is numeric. A bare scheme name cannot.
func looksLikeTitleID(s string) bool {
	if strings.HasPrefix(s, "tt") {
		return true
	}
	if i := strings.LastIndex(s, ":"); i >= 0 {
		s = s[i+1:]
	}
	_, err := strconv.Atoi(s)
	return err == nil
}

// fetchEpisode resolves per-episode artwork and ratings for a series episode.
// It returns the episode still bytes, a meta seeded with TMDB's episode rating,
// and the id under which the remaining rating providers should be queried (the
// episode's own IMDb tconst when known, so their ratings are per-episode too).
// handled is false when this isn't resolvable as an episode, so the caller
// falls back to normal series-level artwork.
// The last result says the still was absent rather than unreachable: TMDB
// answered and had none. Only that is safe to retry against another season, so
// a timeout or a failed download does not spend further requests on a source
// that is already failing.
func (p *Pipeline) fetchEpisode(ctx context.Context, req Request, series string, season, episode int) ([]byte, *provider.MediaMeta, string, string, bool, bool) {
	// "series" mode skips the episode still and falls through to the normal
	// series artwork path. "still"/"streaming" (and the default) use the still —
	// v3 has no separate streaming-thumbnail source, so streaming maps to still.
	//
	// The rating id is still the episode's: the setting names artwork, so a
	// viewer who wants the series poster on an episode row has not asked for the
	// series' rating on it.
	if req.Config.EpisodeArtworkMode == "series" {
		id, rating, name := p.episodeRatingFor(ctx, req, series, season, episode)
		var meta *provider.MediaMeta
		if rating != nil || name != "" {
			meta = &provider.MediaMeta{EpisodeName: name}
			if rating != nil {
				meta.Ratings = []provider.Rating{*rating}
			}
		}
		return nil, meta, id, "", false, false
	}
	tmdb := p.TMDBClient()
	if tmdb == nil {
		return nil, nil, "", "", false, false
	}
	seriesID := strings.TrimPrefix(series, "tmdb:")
	info, err := tmdb.FetchEpisode(ctx, seriesID, season, episode, provider.ArtworkOptions{
		Language:         req.Config.Language,
		FallbackLanguage: req.Config.FallbackLanguage,
		Size:             string(req.Config.Size),
	})
	if err != nil {
		// TMDB saying this episode is not there is an absence the caller may act
		// on. Anything else, including a 404 while resolving the series, is TMDB
		// not answering about the episode at all.
		return nil, nil, "", "", false, errors.Is(err, provider.ErrEpisodeNotFound)
	}
	if info == nil {
		return nil, nil, "", "", false, true
	}
	if info.StillURL == "" {
		if held := ratingsHeldUntil(info.AirDate, time.Now()); !held.IsZero() {
			return nil, &provider.MediaMeta{EpisodeName: info.Name, RatingsHeldUntil: held}, "", "", false, true
		}
		return nil, nil, "", "", false, true
	}
	data, err := p.fetcher.Fetch(ctx, info.StillURL)
	if err != nil || len(data) == 0 {
		return nil, nil, "", "", false, false
	}
	meta := &provider.MediaMeta{EpisodeName: info.Name}
	if info.Rating != nil {
		meta.Ratings = []provider.Rating{*info.Rating}
	}
	ratingID := req.MediaID
	if info.IMDbID != "" {
		ratingID = info.IMDbID
	}
	return data, meta, ratingID, info.StillURL, true, false
}

// recentlyAired is how long after its air date an episode with no TMDB still
// is still treated as having no ratings of its own.
const recentlyAired = 7 * 24 * time.Hour

// recheckRecent is how soon a recently aired episode's render is looked at again.
const recheckRecent = 6 * time.Hour

// ratingsHeldUntil is when an episode TMDB has no still for can be rated, or
// zero when it can be now. Before its air date has ended in UTC that is the end
// of the day; within a week after, it is a short recheck. TMDB gives a date
// without a time.
func ratingsHeldUntil(date, now time.Time) time.Time {
	if date.IsZero() {
		return time.Time{}
	}
	end := date.UTC().Add(24 * time.Hour)
	switch {
	case end.After(now):
		return end
	case now.Sub(end) < recentlyAired:
		return now.Add(recheckRecent)
	}
	return time.Time{}
}

// episodeRatingFor is the id the rating sources should be asked about for one
// episode, and the episode's own TMDB rating. Used where the still is not wanted
// but the ratings still are, so both ways of addressing an episode answer with
// the same granularity.
//
// The rating is fetched even for an IMDb id, where the id alone would do: the
// series artwork supplies a series-level TMDB score.
func (p *Pipeline) episodeRatingFor(ctx context.Context, req Request, series string, season, episode int) (string, *provider.Rating, string) {
	id := ""
	if strings.HasPrefix(req.MediaID, "tt") {
		id = req.MediaID
	}
	tmdb := p.TMDBClient()
	if tmdb == nil {
		return id, nil, ""
	}
	info, err := tmdb.FetchEpisode(ctx, strings.TrimPrefix(series, "tmdb:"), season, episode,
		provider.ArtworkOptions{Language: req.Config.Language, FallbackLanguage: req.Config.FallbackLanguage})
	if err != nil || info == nil {
		return id, nil, ""
	}
	if info.IMDbID != "" {
		id = info.IMDbID
	}
	return id, info.Rating, info.Name
}

// applyEpisodeRating puts an episode's own rating in place of the series-level
// one from the same source. Builds a new slice: a provider may hand one meta to
// concurrent renders.
func applyEpisodeRating(meta *provider.MediaMeta, rating *provider.Rating) {
	if meta == nil || rating == nil {
		return
	}
	out := make([]provider.Rating, 0, len(meta.Ratings)+1)
	replaced := false
	for _, r := range meta.Ratings {
		if strings.EqualFold(r.Source, rating.Source) {
			out = append(out, *rating)
			replaced = true
			continue
		}
		out = append(out, r)
	}
	if !replaced {
		out = append(out, *rating)
	}
	meta.Ratings = out
}

// ratingIDFor picks the id the rating sources are asked about. An episode's own
// id wins where one was resolved, so the artwork falling back to the series does
// not drag the ratings up with it.
func ratingIDFor(episodeID, mediaID string) string {
	if episodeID != "" {
		return episodeID
	}
	return mediaID
}

// fetchSourceImageAndMeta fetches the artwork bytes and metadata from the
// configured provider. The returned string is the id under which ratings
// should be collected — normally req.MediaID, but the episode's own IMDb tconst
// for a series-episode request so ratings resolve per-episode. The second string
// names the provider whose artwork was actually used, which is not always the
// configured source: a source that cannot serve this id falls through to the
// next, and the ratings pass must not skip a source that never answered.
func (p *Pipeline) fetchSourceImageAndMeta(ctx context.Context, req Request) (_ []byte, outMeta *provider.MediaMeta, _ string, _ string, _ string, err error) {
	var unairedUntil time.Time
	var locatedSeason, locatedEpisode int
	defer func() {
		// The meta may be a cached one shared by other renders, so it is copied.
		if outMeta != nil && (!unairedUntil.IsZero() || locatedSeason > 0) {
			m := *outMeta
			m.RatingsHeldUntil = unairedUntil
			m.LocatedSeason, m.LocatedEpisode = locatedSeason, locatedEpisode
			outMeta = &m
		}
	}()
	// The fetch timeout below bounds one HTTP request, and this stage tries one
	// per provider, so a title whose sources all hang costs as many timeouts as
	// there are providers and holds a render slot for the sum. The stage gets
	// its own bound: twice the per-fetch budget, which lets one slow source be
	// answered by the next provider without letting a dead one be tried by all
	// of them.
	parent := ctx
	started := time.Now()
	waitingOn, waitingFor := "", ""
	var stageCtx context.Context
	if d := p.artStageTimeout(); d > 0 {
		var cancel context.CancelFunc
		stageCtx, cancel = context.WithTimeout(ctx, d)
		defer cancel()
		ctx = stageCtx
	}
	// A stage we cut short is a statement about us, not about the title, and the
	// caller treats the two differently. The parent is checked as well, because
	// a caller that gave up is neither.
	defer func() {
		if err != nil && stageCtx != nil &&
			stageCtx.Err() == context.DeadlineExceeded && parent.Err() == nil {
			err = &artStageCut{waitingOn: waitingOn, waitingFor: waitingFor, waited: time.Since(started), err: err}
		}
	}()
	// Series-episode requests (thumbnails from AIOMetadata) resolve the episode
	// still + per-episode ratings instead of the series-level artwork.
	//
	// An episode addressed by its own IMDb id reaches the same path: the id
	// carries no season or episode, so it is asked for rather than parsed out.
	// req.MediaID is left as the tt-id — the sources below index titles by it,
	// and replacing it with the series number is what made an episode render as
	// its series.
	series, season, episode, ok := parseEpisodeID(req.MediaID)
	parsed := ok
	if !ok {
		series, season, episode, ok = p.identifyEpisode(ctx, req.MediaID)
	}
	if ok {
		if s2, e2, aligned := p.alignAiredSeason(series, season, episode); aligned {
			p.log().InfoContext(ctx, "An aired season TMDB does not have was moved to where TMDB files it",
				"id", logging.RequestID(ctx), "media_id", req.MediaID, "season", s2, "episode", e2)
			season, episode = s2, e2
		} else if s2, e2, recovered := p.recoverAnimeSeasonSlot(ctx, series, season, episode); recovered {
			p.log().InfoContext(ctx, "An anime catalogue id was sitting in the season position; converted it",
				"id", logging.RequestID(ctx), "media_id", req.MediaID,
				"season", s2, "episode", e2)
			season, episode = s2, e2
		}
	}
	episodeRatingID := ""
	var episodeRating *provider.Rating
	if ok {
		waitingOn, waitingFor = "tmdb", "episode"
		data, meta, ratingID, stillURL, handled, absent := p.fetchEpisode(ctx, req, series, season, episode)
		if meta != nil && !meta.RatingsHeldUntil.IsZero() {
			unairedUntil = meta.RatingsHeldUntil
		}
		if absent {
			if s2, e2, found := p.locateEpisode(ctx, series, season, episode); found {
				if d2, m2, r2, u2, ok2, _ := p.fetchEpisode(ctx, req, series, s2, e2); ok2 {
					p.log().InfoContext(ctx, "An episode TMDB numbers on from the previous season was placed",
						"id", logging.RequestID(ctx), "media_id", req.MediaID, "season", s2, "episode", e2)
					data, meta, ratingID, stillURL, handled, absent = d2, m2, r2, u2, ok2, false
					season, episode = s2, e2
					locatedSeason, locatedEpisode = s2, e2
				}
			}
		}
		if absent && season >= minCatalogueSeasonSlot {
			// BUG-286 case 1. Callers outside XRDB put a catalogue id where the
			// season belongs, and for most of the anime dataset nothing maps it
			// back, so no conversion is possible. A series TMDB files under one
			// season has only one place the episode can be, whatever the number
			// said, so ask and retry there.
			//
			// Asked here rather than beside the other season-slot arms because
			// this one costs requests: a series lookup to resolve the id and the
			// series fetch itself, so two unless the resolution is already
			// cached. Here it is reached only where TMDB answered and had no
			// still, which is rare; there it would run on every episode of every
			// series the anime dataset does not cover.
			//
			// Season 0 is excluded rather than only season 1: TMDB numbers
			// specials as season 0, and a special with no still would otherwise
			// be answered with a different episode's artwork.
			if p.seriesHasOneSeason(ctx, series) {
				if d2, m2, r2, u2, ok2, _ := p.fetchEpisode(ctx, req, series, 1, episode); ok2 {
					p.log().InfoContext(ctx, "An unplaceable season number fell back to the only season the series has",
						"id", logging.RequestID(ctx), "media_id", req.MediaID, "season_slot", season)
					data, meta, ratingID, stillURL, handled = d2, m2, r2, u2, ok2
				}
			}
		}
		if absent && season >= 1 && season < minCatalogueSeasonSlot && strings.HasPrefix(series, "tt") {
			// BUG-302. IMDb splits a series into seasons TMDB merges into one, so
			// an IMDb-numbered episode is absent from TMDB. IMDb's episode index
			// names the episode itself, which every IMDb-keyed rating answers for.
			if epID, absolute, perSeason, found := p.imdbEpisode(series, season, episode); found {
				ratingID = epID
				// TMDB's still and score are taken from the merged season only when
				// IMDb's seasons through this one count the same episodes; otherwise
				// the offset could land on another episode.
				n, one := p.onlySeasonEpisodes(ctx, series)
				if one && coversThrough(perSeason, season, n) {
					if d2, m2, _, u2, ok2, _ := p.fetchEpisode(ctx, req, series, 1, absolute); ok2 {
						data, meta, stillURL, handled = d2, m2, u2, ok2
					}
				}
				p.log().InfoContext(ctx, "Placed an episode by IMDb's own numbering",
					"id", logging.RequestID(ctx), "media_id", req.MediaID, "episode_id", epID,
					"tmdb_episode", absolute, "imdb_seasons", len(perSeason), "tmdb_episodes", n, "tmdb_still", handled)
			}
		}
		if handled {
			// The episode still comes from TMDB whatever the configured source is.
			return data, meta, ratingID, "tmdb", stillURL, nil
		}
		// Not handled means the still was skipped — episodeArtworkMode "series",
		// or TMDB having none — and the series artwork is what stands in. The
		// sources below are keyed on titles, so a colon-form episode id asks all
		// of them for something none of them has and ends as a placeholder; a
		// tt-id they accept, and TMDB resolves it to the series on its own.
		//
		// Whichever id fetches the artwork, the ratings are still the episode's:
		// the setting names artwork, and both ways of addressing an episode have
		// to answer with the same granularity or the same title reads
		// differently depending how it was asked for.
		episodeRatingID = ratingID
		if meta != nil && len(meta.Ratings) > 0 {
			episodeRating = &meta.Ratings[0]
		}
		// A parsed id carries a season and episode the sources below cannot use,
		// so it is replaced by the series whatever scheme it names: the tt
		// prefix makes the first field acceptable, not the whole string. An
		// identified id carries no tail and is already one they index, and the
		// series it resolved to is a bare number that names no kind.
		if parsed {
			req.MediaID = series
		}
	}
	opts := provider.ArtworkOptions{
		Language:           req.Config.Language,
		FallbackLanguage:   req.Config.FallbackLanguage,
		LogoCountryOnly:    req.Config.LogoCountryOnly,
		TextPreference:     string(req.Config.TextPreference),
		Size:               string(req.Config.Size),
		RandomText:         req.Config.RandomPosterText,
		RandomLanguage:     req.Config.RandomPosterLanguage,
		RandomMinVoteCount: req.Config.RandomPosterMinVoteCount,
		RandomMinVoteAvg:   req.Config.RandomPosterMinVoteAverage,
		RandomMinWidth:     req.Config.RandomPosterMinWidth,
		RandomMinHeight:    req.Config.RandomPosterMinHeight,
		RandomFallback:     req.Config.RandomPosterFallback,

		WatchProvidersCountry: req.Config.ProvidersCountry,
	}
	// Try the configured artwork source first, then fall back across the other
	// image-capable providers so a surface missing from one source (most often a
	// logo) is filled from wherever it exists. baseMeta keeps the first
	// provider's metadata for overlays, backfilling image URLs it lacked.
	var baseMeta *provider.MediaMeta
	var baseFrom string
	order := p.artworkOrderFor(string(req.Config.ArtworkSource), req.MediaType, req.MediaID)
	if req.seasonPoster != "" {
		order = withKitsuFirst(order)
	}
	knownID, knownType := p.identify(ctx, req, order)
	contentType := req.ContentType
	// The kind token is stripped off the id before providers see it, so an id
	// that names its own kind has to hand it over here or it arrives as a guess.
	if contentType == "" {
		contentType = contentKindFromID(req.MediaID)
	}
	if contentType == "" {
		contentType = knownType
	}
	// urlFrom names the source of each artwork URL, for a merged fallback.
	urlFrom := map[string]string{}
	for _, name := range order {
		prov := p.providers.Get(name)
		if prov == nil {
			continue
		}
		if !providerReady(prov) {
			continue
		}
		// Kitsu is keyed on its own ids, so a mainstream id reaches it only
		// through the anime map. A title with no mapping is not an anime Kitsu
		// knows, and the next source in the order covers it.
		providerID := stripContentKindPrefix(req.MediaID)
		if name == string(imageconfig.ArtworkKitsu) {
			id, ok := p.kitsuID(ctx, req)
			if !ok {
				p.log().DebugContext(ctx, "No Kitsu id is mapped for this title, so Kitsu is skipped",
					"id", logging.RequestID(ctx), "media_id", req.MediaID)
				continue
			}
			p.log().DebugContext(ctx, "Resolved the title to a Kitsu id",
				"id", logging.RequestID(ctx), "media_id", req.MediaID, "kitsu_id", id)
			providerID = id
		}
		// MediUX is keyed on the numeric TMDB id, so a tt-id is resolved first.
		// A title that cannot be resolved falls through to the next source.
		sourceType := contentType
		if name == string(imageconfig.ArtworkMediux) {
			id, kind, ok := p.tmdbNumericID(ctx, req, knownID, knownType)
			if !ok {
				p.log().DebugContext(ctx, "No numeric TMDB id was resolved for this title, so MediUX is skipped",
					"id", logging.RequestID(ctx), "media_id", req.MediaID)
				continue
			}
			p.log().DebugContext(ctx, "Resolved the title to a numeric TMDB id",
				"id", logging.RequestID(ctx), "media_id", req.MediaID, "tmdb_id", id, "kind", kind)
			providerID = id
			if kind != "" {
				sourceType = kind
			}
		}
		var meta *provider.MediaMeta
		var err error
		// Providers are queried by content type (movie/series), never by the
		// artwork surface; the surface only decides which image URL we pick.
		if af, ok := prov.(provider.ArtworkFetcher); ok {
			// An id from a source already consulted lets the next one verify that
			// its own lookup landed on the same work, without spending a call.
			srcOpts := opts
			srcOpts.TMDBID = knownID
			if baseMeta != nil && baseMeta.TMDBID != "" {
				srcOpts.TMDBID = baseMeta.TMDBID
			}
			waitingOn, waitingFor = name, "metadata"
			meta, err = af.FetchArtwork(ctx, sourceType, providerID, srcOpts)
		} else {
			waitingOn, waitingFor = name, "metadata"
			meta, err = prov.Fetch(ctx, sourceType, providerID)
		}
		if err != nil || meta == nil {
			p.log().DebugContext(ctx, "A metadata provider returned no result",
				"id", logging.RequestID(ctx),
				"provider", name, "media_type", req.MediaType, "media_id", req.MediaID,
				"error", err)
			continue
		}
		for _, u := range []string{meta.PosterURL, meta.BackdropURL, meta.LogoURL} {
			if u != "" && urlFrom[u] == "" {
				urlFrom[u] = name
			}
		}
		if baseMeta == nil {
			// Copied at the provider boundary: a provider may hand the same
			// object to concurrent renders of one title, and everything below
			// writes into this one.
			local := *meta
			baseMeta, baseFrom = &local, name
			applyEpisodeRating(baseMeta, episodeRating)
			p.log().DebugContext(ctx, "Resolved the artwork language for this render",
				"id", logging.RequestID(ctx), "provider", name,
				"media_type", req.MediaType, "media_id", req.MediaID,
				"requested", req.Config.Language, "effective", local.Language)
		} else {
			mergeArtworkURLs(baseMeta, meta)
		}
		if req.ArtworkURL != "" && baseFrom == name {
			chosen := provider.TMDBImageAt(req.ArtworkURL, req.MediaType, string(req.Config.Size))
			waitingOn, waitingFor = name, "image"
			data, ferr := p.fetcher.Fetch(ctx, chosen)
			if _, usable := imageBounds(data); ferr == nil && usable {
				if req.MediaType == "poster" {
					baseMeta.PosterTextless = req.ArtworkTextless
				}
				p.enrichMetaForOverlays(ctx, req, baseMeta)
				p.log().DebugContext(ctx, "Used the artwork the profile owner chose for this title",
					"id", logging.RequestID(ctx), "media_type", req.MediaType, "media_id", req.MediaID)
				return data, baseMeta, ratingIDFor(episodeRatingID, req.MediaID), name, chosen, nil
			}
			p.log().WarnContext(ctx, "The chosen artwork could not be fetched, so the usual pick is used",
				"id", logging.RequestID(ctx), "media_type", req.MediaType, "media_id", req.MediaID, "error", ferr)
		}
		// Strict per-surface selection: no logo→poster substitution yet, so the
		// loop keeps trying other providers for a real logo first.
		if url := selectSurfaceURL(meta, req.MediaType, req.Config); url != "" {
			url = p.posterURLFor(ctx, meta, url)
			waitingOn, waitingFor = name, "image"
			if data, ferr := p.fetcher.Fetch(ctx, url); ferr == nil && len(data) > 0 {
				data, url = p.betterPoster(ctx, req, meta, url, data)
				p.enrichMetaForOverlays(ctx, req, baseMeta)
				return data, baseMeta, ratingIDFor(episodeRatingID, req.MediaID), name, url, nil
			}
		}
	}
	if baseMeta == nil {
		return nil, nil, ratingIDFor(episodeRatingID, req.MediaID), "", "", fmt.Errorf("no artwork provider returned metadata")
	}
	// No provider had the exact surface. Last resort allows a poster to stand in
	// for a missing logo/thumbnail, using art merged from every source tried.
	p.enrichMetaForOverlays(ctx, req, baseMeta)
	if url := selectArtworkURL(baseMeta, req.MediaType, req.Config); url != "" {
		waitingOn, waitingFor = urlFrom[url], "image"
		if waitingOn == "" {
			waitingOn = baseFrom
		}
		data, err := p.fetcher.Fetch(ctx, url)
		if err == nil && len(data) > 0 {
			return data, baseMeta, ratingIDFor(episodeRatingID, req.MediaID), baseFrom, url, nil
		}
		// The URL was in the metadata and fetching it is what failed. Reporting
		// that as a missing URL sends a reader to the provider's response when
		// the fault is in the request that followed it.
		if err != nil {
			return nil, baseMeta, ratingIDFor(episodeRatingID, req.MediaID), baseFrom, url, fmt.Errorf("artwork fetch failed: %w", err)
		}
		return nil, baseMeta, ratingIDFor(episodeRatingID, req.MediaID), baseFrom, url, fmt.Errorf("artwork fetch returned no bytes")
	}
	return nil, baseMeta, ratingIDFor(episodeRatingID, req.MediaID), baseFrom, "", fmt.Errorf("no artwork URL in metadata")
}

// identify asks an id-authoritative source what MediaID actually resolves to.
//
// Fanart is matched through a third-party id index that carries wrong tt-ids,
// so when it answers before any other source there is nothing to check its
// record against. One lookup buys both the id and the content type. Sources
// that resolve ids themselves need neither, so nothing is spent on them.
func (p *Pipeline) identify(ctx context.Context, req Request, order []string) (tmdbID, contentType string) {
	if !strings.HasPrefix(req.MediaID, "tt") && !strings.HasPrefix(req.MediaID, "tvdb:") {
		return "", ""
	}
	if firstReady(p.providers, order) != "fanart" {
		return "", ""
	}
	tmdb := p.providers.Get("tmdb")
	if tmdb == nil || !providerReady(tmdb) {
		return "", ""
	}
	ident, ok := tmdb.(provider.TitleIdentifier)
	if !ok {
		return "", ""
	}
	tmdbID, contentType, err := ident.IdentifyID(ctx, req.MediaID, req.ContentType)
	if err != nil {
		p.log().DebugContext(ctx, "Could not identify the title before fetching artwork",
			"id", logging.RequestID(ctx), "media_id", req.MediaID, "error", err)
		return "", ""
	}
	return tmdbID, contentType
}

// firstReady names the first provider in order that can be queried.
func firstReady(reg *provider.Registry, order []string) string {
	for _, name := range order {
		if prov := reg.Get(name); prov != nil && providerReady(prov) {
			return name
		}
	}
	return ""
}

// artworkOrder lists providers to try for artwork: the configured source first,
// then the remaining image-capable providers as fallbacks. Providers not
// registered (e.g. Fanart without an API key) are skipped by the caller.
func (p *Pipeline) artworkOrder(primary, surface string) []string {
	return p.artworkOrderFor(primary, surface, "")
}

// artworkOrderFor is artworkOrder with the media id in hand. Kitsu answers only
// for its own ids and is not in the fallback list, so a kitsu: id needs it added.
// contentKindTokens lead an id in the {type}:{id} shape AIOMetadata emits.
var contentKindTokens = []string{"movie:", "series:", "tv:"}

// contentKindFromID reads the kind an id names in its own text, in either the
// "series:tmdb:330176" or "tmdb:series:330176" shape. Empty when it names none.
func contentKindFromID(id string) string {
	for _, tok := range contentKindTokens {
		if strings.HasPrefix(id, tok) {
			if tok == "movie:" {
				return "movie"
			}
			return "series"
		}
	}
	if rest, ok := strings.CutPrefix(id, "tmdb:"); ok {
		switch {
		case strings.HasPrefix(rest, "movie:"):
			return "movie"
		case strings.HasPrefix(rest, "series:"), strings.HasPrefix(rest, "tv:"):
			return "series"
		}
	}
	return ""
}

// withKitsuFirst moves Kitsu to the front of an artwork order.
func withKitsuFirst(order []string) []string {
	out := make([]string, 0, len(order)+1)
	out = append(out, string(imageconfig.ArtworkKitsu))
	for _, name := range order {
		if name != string(imageconfig.ArtworkKitsu) {
			out = append(out, name)
		}
	}
	return out
}

// stripContentKindPrefix removes that token. resolveContentKind has already
// read it, and no artwork provider parses it.
func stripContentKindPrefix(id string) string {
	for _, tok := range contentKindTokens {
		if rest, found := strings.CutPrefix(id, tok); found {
			return rest
		}
	}
	return id
}

func (p *Pipeline) artworkOrderFor(primary, surface, mediaID string) []string {
	// OMDB only ever returns a poster, so on other surfaces it cannot be the
	// primary; fall straight through to the general sources.
	if primary == string(imageconfig.ArtworkOMDB) && surface != "poster" {
		primary = ""
	}
	order := make([]string, 0, 4)
	if primary != "" {
		order = append(order, primary)
	}
	for _, name := range generalArtworkSources {
		if name != primary {
			order = append(order, name)
		}
	}
	if strings.HasPrefix(mediaID, "kitsu:") && primary != string(imageconfig.ArtworkKitsu) {
		order = append([]string{string(imageconfig.ArtworkKitsu)}, order...)
	}
	// A mal: id is only answerable by the general sources once the anime map
	// knows its TMDB id, and a title exists before that mapping does. MAL's own
	// image server has the artwork for exactly that window, so it goes last
	// rather than first: a mapped title still takes the configured source.
	if strings.HasPrefix(stripContentKindPrefix(mediaID), "mal:") {
		order = append(order, "mal")
	}
	return order
}

// selectSurfaceURL returns the provider's own image for the requested surface,
// WITHOUT the logo→poster substitution selectArtworkURL applies — so the
// fallback loop exhausts every provider for a real logo before settling.
func selectSurfaceURL(meta *provider.MediaMeta, surface string, cfg imageconfig.Config) string {
	switch surface {
	case "backdrop":
		return meta.BackdropURL
	case "thumbnail":
		if meta.BackdropURL != "" {
			return meta.BackdropURL
		}
		return meta.PosterURL
	case "logo":
		return meta.LogoURL
	default: // poster
		if cfg.BackdropAsPoster && meta.BackdropURL != "" {
			return meta.BackdropURL
		}
		return meta.PosterURL
	}
}

// mergeArtworkURLs backfills image URLs missing from dst with those from src, so
// overlays (e.g. the clean-artwork logo) can use art discovered on a fallback
// provider even when the base source lacked it.
func mergeArtworkURLs(dst, src *provider.MediaMeta) {
	if dst.PosterURL == "" {
		dst.PosterURL = src.PosterURL
	}
	if dst.BackdropURL == "" {
		dst.BackdropURL = src.BackdropURL
	}
	if dst.LogoURL == "" {
		dst.LogoURL = src.LogoURL
	}
	// Sticky rather than first-wins. The base is whichever provider answered
	// first, and only TMDB carries this, so taking the base's value would drop
	// the flag whenever TMDB is not the first source in the order.
	if src.Adult {
		dst.Adult = true
	}
}

// enrichMetaForOverlays fills overlay metadata (content rating, genres, watch
// providers, stinger, release status, info line) from TMDB when the artwork source doesn't supply it.
// Without this, switching artwork to fanart/cinemeta would silently drop the
// age/genre/provider/stinger badges even though the data exists.
func (p *Pipeline) enrichMetaForOverlays(ctx context.Context, req Request, meta *provider.MediaMeta) {
	metaLine := req.Config.MetaLine
	wantsRating := req.Config.AgeRating || metaLine && req.Config.MetaLineAgeRating
	// A later season's Kitsu cover carries Kitsu's rating scale, not the series'.
	needsRating := wantsRating && (meta.ContentRating == "" || req.seasonPoster != "")
	needsGenres := (req.Config.Genre || metaLine && req.Config.MetaLineGenre) && len(meta.Genres) == 0
	needsYear := metaLine && meta.Year == 0
	needsProviders := req.Config.Providers && len(meta.WatchProviders) == 0
	// Stinger is read from TMDB's keywords, so any other artwork source leaves it
	// empty and the badge never draws.
	needsStinger := req.Config.Stinger && !meta.Stinger.Has()
	needsRelease := req.Config.ReleaseStatus && meta.ReleaseStatus == "" && meta.UpcomingRelease.Kind == ""
	needsStudio := req.Config.Studio && len(meta.Companies) == 0 && len(meta.Networks) == 0
	if !needsRating && !needsGenres && !needsProviders && !needsStinger && !needsStudio && !needsRelease && !needsYear {
		return
	}
	tmdb := p.providers.Get("tmdb")
	if tmdb == nil || tmdb.Name() == string(req.Config.ArtworkSource) && req.seasonPoster == "" {
		return
	}
	var extra *provider.MediaMeta
	var err error
	// The top-up needs the configured region too, or the provider badges would
	// fall back to US whenever artwork came from somewhere other than TMDB.
	if af, ok := tmdb.(provider.ArtworkFetcher); ok {
		extra, err = af.FetchArtwork(ctx, req.ContentType, req.MediaID,
			provider.ArtworkOptions{WatchProvidersCountry: req.Config.ProvidersCountry})
	} else {
		extra, err = tmdb.Fetch(ctx, req.ContentType, req.MediaID)
	}
	if err != nil || extra == nil {
		return
	}
	if needsRating && extra.ContentRating != "" {
		meta.ContentRating = extra.ContentRating
	}
	if needsGenres {
		meta.Genres = extra.Genres
	}
	if needsProviders {
		meta.WatchProviders = extra.WatchProviders
	}
	if needsStinger {
		meta.Stinger = extra.Stinger
	}
	if needsStudio {
		meta.Companies, meta.Networks = extra.Companies, extra.Networks
	}
	if needsYear {
		meta.Year = extra.Year
	}
	if needsRelease {
		meta.ReleaseStatus = extra.ReleaseStatus
		meta.UpcomingRelease = extra.UpcomingRelease
		meta.Disc = extra.Disc
	}
	// Carried whenever TMDB was consulted at all, since it is the only source
	// that knows. This does not reach a render that needs no top-up: an adult
	// title whose artwork comes from another source and whose config asks for
	// none of the badges above is still served its own art.
	if extra.Adult {
		meta.Adult = true
	}
}

func selectArtworkURL(meta *provider.MediaMeta, mediaType string, cfg imageconfig.Config) string {
	switch mediaType {
	case "backdrop":
		return meta.BackdropURL
	case "thumbnail":
		// Thumbnails are 16:9 — wide backdrop art crops correctly; a 2:3
		// poster center-cropped into that frame loses heads and titles.
		if meta.BackdropURL != "" {
			return meta.BackdropURL
		}
		return meta.PosterURL
	case "logo":
		// A poster never stands in for a logo; no logo art means an empty logo.
		return meta.LogoURL
	default: // poster
		if cfg.BackdropAsPoster && meta.BackdropURL != "" {
			// Use the backdrop center-cropped to poster dimensions.
			// resizeFit already handles the cover-and-crop, so no extra work here.
			return meta.BackdropURL
		}
		return meta.PosterURL
	}
}

// maxDecodePixels bounds the pixel count of any fetched image before a full decode.
const maxDecodePixels = 50_000_000

var errImageTooLarge = errors.New("image dimensions exceed the pixel cap")

// checkImagePixels reads the header and refuses an image over maxDecodePixels.
func checkImagePixels(data []byte) error {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > maxDecodePixels {
		return fmt.Errorf("%w: %dx%d", errImageTooLarge, cfg.Width, cfg.Height)
	}
	return nil
}

// decodeImage decodes PNG, JPEG, or WebP bytes into an image.Image.
func decodeImage(data []byte) (image.Image, error) {
	if err := checkImagePixels(data); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

// capToSource shrinks an output box so a render never scales its source up. The
// box keeps its aspect ratio, and a source too small for the media type's base
// dimensions yields those instead.
func capToSource(dim render.Dimensions, src image.Rectangle, floor render.Dimensions) render.Dimensions {
	srcW, srcH := src.Dx(), src.Dy()
	if srcW <= 0 || srcH <= 0 || dim.Width <= 0 || dim.Height <= 0 {
		return dim
	}
	// What a cover-crop would scale by. At or below 1 the source already carries
	// every pixel the box wants.
	cover := math.Max(float64(dim.Width)/float64(srcW), float64(dim.Height)/float64(srcH))
	if cover <= 1 {
		return dim
	}
	capped := render.Dimensions{
		Width:  int(float64(dim.Width)/cover + 0.5),
		Height: int(float64(dim.Height)/cover + 0.5),
	}
	if capped.Width < floor.Width || capped.Height < floor.Height {
		return floor
	}
	return capped
}

// resizeFit scales src to cover maxW×maxH with a Catmull-Rom kernel,
// then center-crops to exact dimensions.
func resizeFit(src image.Image, maxW, maxH int) image.Image {
	srcB := src.Bounds()
	srcW, srcH := srcB.Dx(), srcB.Dy()
	if srcW == 0 || srcH == 0 {
		return image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
	}

	// The source is often already the output size: a TMDB w780 poster is exactly
	// the 780x1170 a poster render wants. Interpolating that costs as much as a
	// real resize and changes nothing, so hand it back untouched.
	if srcW == maxW && srcH == maxH {
		return render.ToNRGBA(src)
	}

	scaleX := float64(maxW) / float64(srcW)
	scaleY := float64(maxH) / float64(srcH)
	scale := scaleX
	if scaleY > scaleX {
		scale = scaleY
	}

	scaledW := int(float64(srcW)*scale + 0.5)
	scaledH := int(float64(srcH)*scale + 0.5)
	if scaledW < maxW {
		scaledW = maxW
	}
	if scaledH < maxH {
		scaledH = maxH
	}

	offsetX := (scaledW - maxW) / 2
	offsetY := (scaledH - maxH) / 2
	crop := image.Rect(offsetX, offsetY, offsetX+maxW, offsetY+maxH)
	if scaledW == srcW && scaledH == srcH {
		// Cover needs no scale, only the crop. Reached when the box shares the
		// source's longer axis but rounds a pixel short on the other.
		dst := image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
		draw.Draw(dst, dst.Bounds(), src, srcB.Min.Add(crop.Min), draw.Src)
		return dst
	}
	return render.ResizeCrop(src, scaledW, scaledH, crop)
}

// collectRatingsWithProviders calls all non-artwork providers in parallel and
// merges their ratings with those already returned by the artwork source.
// Duplicate sources are deduplicated. Also returns the names of every
// non-artwork provider that returned data (for TTL selection), and whether any
// source failed outright with nothing remembered to stand in for it.
//
// A source that answers with no rating is not degraded: most titles genuinely
// lack a score on most sources, and treating that as a failure would put every
// render on the short TTL.
// The third and fourth results are whether the render lost a wanted source, and
// whether any of those losses was the source's own doing rather than one of our
// gates.
// askAbout is the request one source is given. A series-level source gets the
// series id where the request names an episode; everything else gets the request
// unchanged.
func askAbout(req Request, prov provider.Provider) Request {
	if req.animeEntry != "" {
		if e, ok := prov.(animeEntryScoped); ok {
			if id, found := e.EntryID(req.animeEntry); found {
				req.MediaID = id
				return req
			}
		}
	}
	if req.seriesID == "" || req.seriesID == req.MediaID {
		return req
	}
	if !provider.AsksAboutTheSeries(prov) {
		return req
	}
	req.MediaID = req.seriesID
	return req
}

// applicabilityID is the id prov decides applicability on. A source that
// answers per episode by numbers is asked about the numbers.
func applicabilityID(req Request, prov provider.Provider) string {
	if _, ok := prov.(provider.EpisodeRatingProvider); ok && req.episode != nil {
		return fmt.Sprintf("%s:%d:%d", req.episode.series, req.episode.season, req.episode.number)
	}
	return req.MediaID
}

func (p *Pipeline) collectRatingsWithProviders(ctx context.Context, req Request, artwork *provider.MediaMeta) ([]provider.Rating, []string, bool, bool, bool, []string) {
	if artwork == nil {
		artwork = &provider.MediaMeta{}
	}
	// Each source bounds its own HTTP call and the stage waits for all of them,
	// so the slowest source decides how long a render holds its slot. The stage
	// gets its own bound, inside the window the caller is queuing in (BUG-243).
	ctx, cancelStage := withRatingsStage(ctx, p.ratingsStageTimeout(ctx))
	defer cancelStage()
	if req.episode != nil && req.malID > 0 && req.malEpisode > 0 {
		ctx = provider.WithAnimeEpisodeHint(ctx, provider.AnimeEpisodeHint{MALID: req.malID, Episode: req.malEpisode})
	}
	if req.episode != nil && req.episodeName != "" {
		ctx = provider.WithEpisodeName(ctx, req.episodeName)
	}
	all := make([]provider.Rating, len(artwork.Ratings))
	copy(all, artwork.Ratings)
	seen := make(map[string]bool, len(all))
	for _, r := range all {
		seen[r.Source] = true
	}

	// Several providers can supply the same source: MDBList carries a Trakt
	// score and so does Trakt. Whichever answer is merged first is the one the
	// badge shows, so the merge runs in provider-name order after every call has
	// returned rather than in the order the network happened to answer.
	var wg sync.WaitGroup
	var contributors []string
	// Skip the provider that actually supplied the artwork, not the one that was
	// configured to. A source that cannot serve this id — Cinemeta given a raw
	// episode id — fails, the fallback supplies the artwork, and skipping the
	// configured source anyway drops a rating it could have answered for, since
	// the ratings pass queries by a resolved id rather than the artwork one.
	// Before the artwork is fetched artworkFrom is empty, so nothing is skipped.
	artworkSource := req.artworkFrom
	var called []provider.Provider
	for _, name := range p.providers.Names() {
		if name != "" && name == artworkSource {
			continue
		}
		prov := p.providers.Get(name)
		if prov == nil {
			continue
		}
		if !providerReady(prov) {
			continue
		}
		if !providerWanted(prov, req.Config, req.ContentType) {
			continue
		}
		called = append(called, prov)
	}

	answers := make([]*provider.MediaMeta, len(called))
	var degraded, sourceFault, queueHeld atomic.Bool
	degradedFlags := make([]bool, len(called))
	unanswered := make([]bool, len(called))

	// A supplier that costs nothing to consult is asked before the rest. Where
	// it has the title, the sources it answered for need no other supplier and
	// theirs are never called. Where it does not, nothing has been spent and
	// every supplier runs as before — coverage is per title, so which of the two
	// it is cannot be known until it has answered.
	done := make(map[int]bool)
	covered := make(map[string]bool)
	for _, i := range freePreferredSuppliers(called, req.Config, req.ContentType) {
		prov := called[i]
		req := askAbout(req, prov)
		if !provider.SourceApplies(ctx, prov, req.ContentType, applicabilityID(req, prov)) {
			continue
		}
		started := time.Now()
		fetched := false
		meta, fromMemory, err := p.fetchRatingsResilient(withFetchProbe(ctx, &fetched), prov, req, artwork)
		// Logged exactly as a source in the fan-out is. A supplier consulted on
		// a different path and left out of the record is invisible, and a render
		// where it answered cannot be told from one where it was never asked.
		switch {
		case err != nil:
			p.log().Log(ctx, didNotAnswerLevel(err), "A ratings source did not answer",
				"id", logging.RequestID(ctx), "source", prov.Name(),
				"media_id", req.MediaID, "took_ms", time.Since(started).Milliseconds(),
				"error", err)
		case fromMemory:
		default:
			p.log().InfoContext(ctx, "A ratings source answered",
				"id", logging.RequestID(ctx), "source", prov.Name(),
				"media_id", req.MediaID, "took_ms", time.Since(started).Milliseconds(),
				"ratings", len(ratingsOf(meta)), "fetched", fetched)
		}
		// A failed free supplier is asked again in the fan-out, which logs it.
		if err == nil {
			p.logEmptyBadge(ctx, prov.Name(), req.MediaID, p.emptyBadgeReason(ctx, prov, req, meta, nil), nil)
		}
		if err != nil || meta == nil {
			continue
		}
		answers[i] = meta
		done[i] = true
		for _, r := range meta.Ratings {
			covered[strings.ToLower(r.Source)] = true
		}
	}
	skip := redundantAfter(called, covered, req.Config, req.ContentType, done)
	if len(skip) > 0 {
		p.log().DebugContext(ctx, "Skipped rating suppliers a free source already answered for",
			"id", logging.RequestID(ctx), "media_id", req.MediaID, "skipped", len(skip))
	}

	for i, prov := range called {
		if done[i] || skip[i] {
			continue
		}
		wg.Add(1)
		go func(i int, prov provider.Provider) {
			defer wg.Done()
			defer func() {
				if v := recover(); v != nil {
					logRenderPanic(ctx, "ratings source "+prov.Name(), v)
				}
			}()
			req := askAbout(req, prov)
			// What a source can answer for is settled before whether it is
			// available. Every hold-out gate lives inside fetchRatingsResilient,
			// and a gate marks what it refuses as degraded, which puts a
			// placeholder on the poster. A source that cannot apply to this
			// title is not a source the render lost.
			//
			// Asked here rather than where the provider list is built: a mapping
			// lookup can reach a live API for a title the local dataset misses,
			// and in front of the fan-out that would serialise one network call
			// per anime source before any source is called at all.
			if !provider.SourceApplies(ctx, prov, req.ContentType, applicabilityID(req, prov)) {
				p.log().DebugContext(ctx, "A ratings source does not apply to this title",
					"id", logging.RequestID(ctx), "source", prov.Name(),
					"media_id", req.MediaID)
				return
			}
			started := time.Now()
			fetched := false
			meta, fromMemory, err := p.fetchRatingsResilient(withFetchProbe(ctx, &fetched), prov, req, artwork)
			// Info, because a held-out source is only meaningful against the
			// number of renders that reached the source at all. Without it a
			// window with no warning is indistinguishable from a window that
			// asked for nothing. Logged only where the source did answer, so
			// the count means what its name says.
			switch {
			case err != nil:
				unanswered[i] = gaveNoAnswer(ctx, err)
				if provider.IsNotFound(err) {
					p.slow.answered(slowTitleKey(ctx, prov, req))
				}
				p.log().Log(ctx, didNotAnswerLevel(err), "A ratings source did not answer",
					"id", logging.RequestID(ctx), "source", prov.Name(),
					"media_id", req.MediaID, "took_ms", time.Since(started).Milliseconds(),
					"error", err)
			case fromMemory:
				// Already logged where the memory was read, with the gate and
				// the age. Logging it here as well would count it as an answer.
			default:
				p.slow.answered(slowTitleKey(ctx, prov, req))
				p.log().InfoContext(ctx, "A ratings source answered",
					"id", logging.RequestID(ctx), "source", prov.Name(),
					"media_id", req.MediaID, "took_ms", time.Since(started).Milliseconds(),
					"ratings", len(ratingsOf(meta)), "fetched", fetched)
			}
			emptyReason := p.emptyBadgeReason(ctx, prov, req, meta, err)
			p.logEmptyBadge(ctx, prov.Name(), req.MediaID, emptyReason, err)
			if err != nil {
				// Only a throttled source counts. A scraped source reports "no
				// match" as an error too, and that is a permanent fact about the
				// title rather than something a later render would find.
				if errors.Is(err, provider.ErrRateLimited) {
					degraded.Store(true)
					degradedFlags[i] = true
					// The per-request drop is otherwise invisible: the badge is
					// gone from the poster and only a debug line records why, so a
					// source missing from most renders leaves no warn to act on.
					// "gate" names which of the four hold-out paths fired; only
					// upstream_refusal means the source refused this request.
					gate := provider.HoldOutGate(err)
					if !provider.GateIsOurOwn(gate) {
						sourceFault.Store(true)
						faultRetryFrom(ctx).note(p.faultWait(ctx, prov.Name(), gate, err))
					}
					if provider.GateIsAQueue(gate) {
						queueHeld.Store(true)
					}
					// A source whose remembered answer is "no rating" lost nothing.
					if emptyReason == emptyNoRating {
						return
					}
					// Whose allowance was spent, on every gate rather than only
					// the paced ones. On an upstream refusal it is the field that
					// separates a visitor's own exhausted key from ours, and
					// reconstructing it afterwards means joining request ids back
					// to their query strings.
					attrs := []any{"id", logging.RequestID(ctx), "source", prov.Name(),
						"media_id", req.MediaID, "gate", gate,
						"outcome", outcomeHeldOut,
						// The hold is kept per caller class, so a line without
						// the class cannot say which traffic was held.
						"caller_class", provider.CallerClassFrom(ctx).String(),
						"owner_keyed", provider.HasOwnerKey(ctx, prov.Name())}
					if gate == provider.GatePacerBacklog {
						attrs = append(attrs, "min_interval_ms",
							provider.PacedInterval(prov.Name()).Milliseconds(),
							"backfill", p.queueBackfill(ctx, prov, req, artwork))
					}
					// Which constraint set the rate that refused. A spent day and
					// a configured ceiling produce the same gate and want opposite
					// responses.
					if reason := provider.HoldOutReason(err); reason != "" {
						attrs = append(attrs, "paced_by", reason)
					}
					// How far over the caller's budget the pacing delay was. A
					// band a fraction too slow and one saturated by an order of
					// magnitude produce the same gate and want opposite fixes.
					if wait, budget, ok := provider.HoldOutWait(err); ok {
						attrs = append(attrs, "wait_ms", wait.Milliseconds(),
							"budget_ms", budget.Milliseconds())
					}
					// Says what happened rather than what might. Every gate
					// reaches this line only with an empty remembered store, by
					// one of two routes: cooldown and bulk_allowance consult the
					// store before the gate and return early on a hit, and the
					// rest consult it after the fetch and return there. Naming
					// the possibility asserted something nothing had checked.
					p.log().WarnContext(ctx, "A ratings source was held out and did not answer; its badge is left empty",
						attrs...)
					// Counted as well as logged: the log holds minutes, and the
					// question "how many renders lost a rating today" needs an
					// answer that outlives the window.
					p.health.NoteHeldOutEmpty(prov.Name(), gate,
						provider.HasOwnerKey(ctx, prov.Name()))
				}
				return
			}
			if meta == nil {
				return
			}
			answers[i] = meta
		}(i, prov)
	}
	wg.Wait()

	// Which provider supplies a source is a preference, not the order the
	// registry happens to sort names in. Resolved per source, because a
	// provider can be the preferred supplier of one and not of another.
	winner := preferredSuppliers(called, answers)

	for i, meta := range answers {
		if meta == nil {
			continue
		}
		// The rank arrives from whichever provider computes it, not from the
		// artwork source, so carry it across onto the meta the badges read.
		if meta.TopRatedRank > 0 && artwork.TopRatedRank == 0 {
			artwork.TopRatedRank = meta.TopRatedRank
		}
		fillContentRating(artwork, meta.ContentRating)
		if meta.Awards.Has() && !artwork.Awards.Has() {
			artwork.Awards = meta.Awards
		}
		contributed := false
		for _, r := range meta.Ratings {
			if w, ok := winner[r.Source]; ok && w != called[i].Name() {
				continue
			}
			if !seen[r.Source] {
				seen[r.Source] = true
				all = append(all, r)
				contributed = true
			}
		}
		if contributed {
			contributors = append(contributors, called[i].Name())
		}
	}
	wanted := wantedSources(req.Config, req.ContentType)
	for i, prov := range called {
		if unanswered[i] && leftABadgeMissing(prov, wanted, seen, req.Config.Awards && !artwork.Awards.Has()) {
			p.noteSlowTitle(ctx, prov, askAbout(req, prov), artwork)
		}
	}
	var degradedSources []string
	for i, f := range degradedFlags {
		if f {
			degradedSources = append(degradedSources, called[i].Name())
		}
	}
	all, contributors = withEpisodeMAL(all, contributors, req.episode != nil, !req.Config.MALEpisodeOnly)
	return all, contributors, degraded.Load(), sourceFault.Load(), queueHeld.Load(), degradedSources
}

// toNRGBA converts any image.Image to *image.NRGBA for in-place drawing.
// If src is already *image.NRGBA, it is returned as-is.
func toNRGBA(src image.Image) *image.NRGBA {
	return render.ToNRGBA(src)
}

func buildCacheKey(req Request) string {
	cfgKey := imageconfig.CacheKey(req.Config)
	return render.TypedCacheKey(req.MediaType, req.MediaID, cfgKey)
}
