package watchprogress

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMDBListBase = "https://api.mdblist.com"
	mdblistPageLimit   = 1000
	// maxMDBListPages bounds one history read.
	maxMDBListPages = 50
)

// ErrKeyRefused is MDBList refusing the owner's API key.
var ErrKeyRefused = errors.New("mdblist refused the api key")

// MDBListClient reads an owner's history with their own API key. Errors it
// returns never carry the key.
type MDBListClient struct {
	APIBase   string
	UserAgent string
	HTTP      *http.Client
}

func (c *MDBListClient) base() string {
	if c.APIBase != "" {
		return strings.TrimRight(c.APIBase, "/")
	}
	return defaultMDBListBase
}

// looseInt reads an id or a count sent as a number, a string or null.
type looseInt int

func (n *looseInt) UnmarshalJSON(b []byte) error {
	v, err := strconv.Atoi(strings.Trim(string(b), `"`))
	if err != nil {
		v = 0
	}
	*n = looseInt(v)
	return nil
}

// loosePercent reads a percent sent as a number, a string or null. MDBList
// sends playback progress as "45.00".
type loosePercent float64

func (p *loosePercent) UnmarshalJSON(b []byte) error {
	v, err := strconv.ParseFloat(strings.Trim(string(b), `"`), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0
	}
	*p = loosePercent(v)
	return nil
}

// looseTime reads a timestamp, leaving one it cannot parse at zero.
type looseTime struct{ time.Time }

func (t *looseTime) UnmarshalJSON(b []byte) error {
	v, err := time.Parse(time.RFC3339, strings.Trim(string(b), `"`))
	if err != nil {
		v = time.Time{}
	}
	t.Time = v
	return nil
}

// mdblistIDs accepts both spellings: history uses imdb and tmdb, playback
// imdbid and tmdbid.
type mdblistIDs struct {
	IMDb   string   `json:"imdb"`
	TMDB   looseInt `json:"tmdb"`
	TVDB   looseInt `json:"tvdb"`
	IMDbID string   `json:"imdbid"`
	TMDBID looseInt `json:"tmdbid"`
}

func (i mdblistIDs) ids() titleIDs {
	out := titleIDs{IMDb: i.IMDb, TMDB: int(i.TMDB), TVDB: int(i.TVDB)}
	if out.IMDb == "" {
		out.IMDb = i.IMDbID
	}
	if out.TMDB == 0 {
		out.TMDB = int(i.TMDBID)
	}
	return out
}

type mdblistTitle struct {
	IDs     mdblistIDs `json:"ids"`
	Aired   looseInt   `json:"total_aired_episodes"`
	Watched looseInt   `json:"watched_episodes"`
}

type mdblistRow struct {
	LastWatchedAt looseTime     `json:"last_watched_at"`
	Movie         *mdblistTitle `json:"movie"`
	Show          *mdblistTitle `json:"show"`
	// The counts are also read off the row itself.
	Aired   looseInt `json:"total_aired_episodes"`
	Watched looseInt `json:"watched_episodes"`
}

type mdblistPage struct {
	Movies     []mdblistRow `json:"movies"`
	Shows      []mdblistRow `json:"shows"`
	Pagination struct {
		NextCursor string `json:"next_cursor"`
	} `json:"pagination"`
}

// Activity is a stamp that moves when the owner's history or pauses change.
func (c *MDBListClient) Activity(ctx context.Context, key string) (string, error) {
	var a struct {
		Watched        string `json:"watched_at"`
		SeasonWatched  string `json:"season_watched_at"`
		EpisodeWatched string `json:"episode_watched_at"`
		Paused         string `json:"paused_at"`
		Journal        string `json:"journal_at"`
	}
	if err := c.getJSON(ctx, key, "/sync/last_activities", nil, &a); err != nil {
		return "", err
	}
	stamp := strings.Join([]string{a.Watched, a.SeasonWatched, a.EpisodeWatched, a.Paused, a.Journal}, "|")
	if strings.Trim(stamp, "|") == "" {
		return "", nil
	}
	return stamp, nil
}

// Movies reads the owner's paused and watched movies.
func (c *MDBListClient) Movies(ctx context.Context, key string) (titles, int, error) {
	var playback []struct {
		Progress loosePercent  `json:"progress"`
		PausedAt looseTime     `json:"paused_at"`
		Type     string        `json:"type"`
		Movie    *mdblistTitle `json:"movie"`
	}
	if err := c.getJSON(ctx, key, "/sync/playback", nil, &playback); err != nil {
		return titles{}, 0, err
	}
	b := newTitleBuilder()
	err := c.watched(ctx, key, "movie", func(p mdblistPage) {
		for _, r := range p.Movies {
			if r.Movie != nil {
				b.add(r.Movie.IDs.ids(), 100, r.LastWatchedAt.Time)
			}
		}
	})
	if err != nil {
		return titles{}, 0, err
	}
	for _, p := range playback {
		if p.Type == "movie" && p.Movie != nil {
			b.add(p.Movie.IDs.ids(), int(math.Floor(float64(p.Progress))), p.PausedAt.Time)
		}
	}
	return b.t, b.count, nil
}

// Shows reads how much of each started series the owner has watched.
func (c *MDBListClient) Shows(ctx context.Context, key string) (titles, int, error) {
	b := newTitleBuilder()
	err := c.watched(ctx, key, "show", func(p mdblistPage) {
		for _, r := range p.Shows {
			if r.Show == nil {
				continue
			}
			aired, watched := r.Show.Aired, r.Show.Watched
			if aired == 0 {
				aired, watched = r.Aired, r.Watched
			}
			b.add(r.Show.IDs.ids(), seriesPercent(int(watched), int(aired)), r.LastWatchedAt.Time)
		}
	})
	if err != nil {
		return titles{}, 0, err
	}
	return b.t, b.count, nil
}

func (c *MDBListClient) watched(ctx context.Context, key, mediaType string, each func(mdblistPage)) error {
	q := url.Values{"mediatype": {mediaType}, "limit": {strconv.Itoa(mdblistPageLimit)}}
	for page := 0; page < maxMDBListPages; page++ {
		var p mdblistPage
		if err := c.getJSON(ctx, key, "/sync/watched", q, &p); err != nil {
			return err
		}
		each(p)
		if p.Pagination.NextCursor == "" || p.Pagination.NextCursor == q.Get("cursor") {
			return nil
		}
		q.Set("cursor", p.Pagination.NextCursor)
	}
	return nil
}

func (c *MDBListClient) getJSON(ctx context.Context, key, path string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base()+path, nil)
	if err != nil {
		return fmt.Errorf("build mdblist request: %w", err)
	}
	withKey := url.Values{"apikey": {key}}
	for k, v := range q {
		withKey[k] = v
	}
	req.URL.RawQuery = withKey.Encode()
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	resp, err := send(c.HTTP, req, "mdblist")
	if err != nil {
		return err
	}
	defer drain(resp)
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrKeyRefused
	case http.StatusTooManyRequests:
		return &RateLimitedError{Service: "mdblist", RetryAfter: retryAfter(resp.Header)}
	default:
		return &StatusError{Service: "mdblist", Path: path, Status: resp.StatusCode}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxSyncBody)).Decode(out); err != nil {
		return fmt.Errorf("decode mdblist %s: %w", path, err)
	}
	return nil
}
