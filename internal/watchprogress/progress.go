package watchprogress

import (
	"strconv"
	"strings"
	"time"
)

// Map is one owner's progress, 1-100 percent, through movies and series. A
// series percent is the share of its aired episodes watched, specials left out.
type Map struct {
	movies titles
	shows  titles
}

// titles is percent watched by IMDb, TMDB and TVDB id.
type titles struct {
	imdb map[string]int
	tmdb map[int]int
	tvdb map[int]int
}

func newTitles() titles {
	return titles{imdb: map[string]int{}, tmdb: map[int]int{}, tvdb: map[int]int{}}
}

// titleRef is a render's media id taken apart.
type titleRef struct {
	scheme string // imdb|tmdb|tvdb
	id     string
	movie  bool
	show   bool
}

// parseRef reads the forms a tracker can answer: tt ids, tmdb:movie:N,
// tmdb:tv:N, tmdb:series:N, tvdb:N, and tmdb:N with a content type.
func parseRef(mediaID, contentType string) (titleRef, bool) {
	r := titleRef{movie: contentType != "series", show: contentType != "movie"}
	if strings.HasPrefix(mediaID, "tt") {
		r.scheme, r.id = "imdb", mediaID
		return r, true
	}
	if rest, ok := strings.CutPrefix(mediaID, "tvdb:"); ok {
		r.scheme, r.id, r.movie = "tvdb", rest, false
		return r, r.show
	}
	rest, ok := strings.CutPrefix(mediaID, "tmdb:")
	if !ok {
		return titleRef{}, false
	}
	r.scheme = "tmdb"
	if id, ok := strings.CutPrefix(rest, "movie:"); ok {
		r.id, r.show = id, false
		return r, r.movie
	}
	for _, p := range []string{"tv:", "series:"} {
		if id, ok := strings.CutPrefix(rest, p); ok {
			r.id, r.movie = id, false
			return r, r.show
		}
	}
	r.id = rest
	return r, contentType != ""
}

func (t titles) percent(r titleRef) int {
	if r.scheme == "imdb" {
		return t.imdb[r.id]
	}
	n, err := strconv.Atoi(r.id)
	if err != nil {
		return 0
	}
	if r.scheme == "tvdb" {
		return t.tvdb[n]
	}
	return t.tmdb[n]
}

// Percent returns the percent watched for a render's media id, 0 when none is
// known. contentType is the request's movie|series hint.
func (m Map) Percent(mediaID, contentType string) int {
	r, ok := parseRef(mediaID, contentType)
	if !ok {
		return 0
	}
	if r.movie {
		if pct := m.movies.percent(r); pct > 0 {
			return pct
		}
	}
	if r.show {
		return m.shows.percent(r)
	}
	return 0
}

// IDKnown reports whether mediaID is a form Percent can answer, so a caller can
// skip the tracker read for ids that never could.
func IDKnown(mediaID, contentType string) bool {
	_, ok := parseRef(mediaID, contentType)
	return ok
}

// Step rounds a percent down to its 10% step, the granularity a poster URL
// changes at.
func Step(pct int) int {
	if pct <= 0 {
		return 0
	}
	if pct >= 100 {
		return 100
	}
	return pct / 10 * 10
}

// titleIDs are the ids a tracker gives for one movie or series.
type titleIDs struct {
	IMDb string
	TMDB int
	TVDB int
}

// titleBuilder keeps, per title, whichever entry is newest: a pause after the
// last full watch is a rewatch under way.
type titleBuilder struct {
	t     titles
	when  map[string]time.Time
	count int
}

func newTitleBuilder() *titleBuilder {
	return &titleBuilder{t: newTitles(), when: map[string]time.Time{}}
}

func (b *titleBuilder) add(ids titleIDs, pct int, at time.Time) {
	if pct <= 0 {
		return
	}
	if pct > 100 {
		pct = 100
	}
	imdb := strings.HasPrefix(ids.IMDb, "tt")
	key := ""
	switch {
	case imdb:
		key = ids.IMDb
	case ids.TMDB > 0:
		key = "tmdb:" + strconv.Itoa(ids.TMDB)
	case ids.TVDB > 0:
		key = "tvdb:" + strconv.Itoa(ids.TVDB)
	default:
		return
	}
	prev, seen := b.when[key]
	if seen && at.Before(prev) {
		return
	}
	if !seen {
		b.count++
	}
	b.when[key] = at
	if imdb {
		b.t.imdb[ids.IMDb] = pct
	}
	if ids.TMDB > 0 {
		b.t.tmdb[ids.TMDB] = pct
	}
	if ids.TVDB > 0 {
		b.t.tvdb[ids.TVDB] = pct
	}
}

// seriesPercent is the share of aired episodes watched. A started series is at
// least 1, and only a finished one is 100.
func seriesPercent(watched, aired int) int {
	if watched <= 0 || aired <= 0 {
		return 0
	}
	if watched >= aired {
		return 100
	}
	return max(1, watched*100/aired)
}
