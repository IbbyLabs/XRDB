// Package watchprogress reads how far a profile owner is through each movie and
// series from their own Trakt or MDBList account, for the progress bar drawn on
// their posters.
package watchprogress

import (
	"bytes"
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
	defaultTraktAPIBase  = "https://api.trakt.tv"
	defaultTraktAuthBase = "https://auth.trakt.tv"
	// DefaultRedirectURI is the out-of-band URI Trakt apps list for device sign-in.
	DefaultRedirectURI = "urn:ietf:wg:oauth:2.0:oob"
	// maxSyncBody bounds one sync response.
	maxSyncBody = 16 << 20
	// Trakt caps a page at 250 items, or 100 with extended=progress.
	traktMoviePage = 250
	traktShowPage  = 100
	// maxTraktPages bounds one history read.
	maxTraktPages = 80
)

var (
	// ErrUnauthorized is Trakt refusing the access token.
	ErrUnauthorized = errors.New("trakt refused the access token")
	// ErrInvalidGrant is Trakt refusing the refresh token, so the owner has to link again.
	ErrInvalidGrant = errors.New("trakt refused the refresh token")
)

// RateLimitedError is a 429 from a tracker.
type RateLimitedError struct {
	Service    string
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("%s rate limited the request, retry after %s", e.Service, e.RetryAfter)
}

// StatusError is any other unexpected status from a tracker.
type StatusError struct {
	Service string
	Path    string
	Status  int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s answered %s with status %d", e.Service, e.Path, e.Status)
}

// TraktClient speaks the parts of the Trakt API this package needs. Errors it
// returns never carry a token.
type TraktClient struct {
	ClientID     string
	ClientSecret string // optional; Trakt treats it as deprecated for these routes
	RedirectURI  string
	APIBase      string
	AuthBase     string
	UserAgent    string
	HTTP         *http.Client
}

// Tokens is a token response from Trakt.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	CreatedAt    int64  `json:"created_at"`
}

// ExpiresAt is when the access token stops working, in unix seconds.
func (t Tokens) ExpiresAt(now time.Time) int64 {
	created := t.CreatedAt
	if created <= 0 {
		created = now.Unix()
	}
	return created + t.ExpiresIn
}

// IssuedAt is when the access token was issued, in unix seconds.
func (t Tokens) IssuedAt(now time.Time) int64 {
	if t.CreatedAt > 0 {
		return t.CreatedAt
	}
	return now.Unix()
}

// DeviceCode is the start of a device sign-in.
type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURL string `json:"verification_url"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// PollResult is what one device-token poll found.
type PollResult int

const (
	PollPending PollResult = iota
	PollLinked
	PollSlowDown
	PollExpired
	PollDenied
)

func (c *TraktClient) apiBase() string {
	if c.APIBase != "" {
		return strings.TrimRight(c.APIBase, "/")
	}
	return defaultTraktAPIBase
}

func (c *TraktClient) authBase() string {
	if c.AuthBase != "" {
		return strings.TrimRight(c.AuthBase, "/")
	}
	return defaultTraktAuthBase
}

func (c *TraktClient) redirectURI() string {
	if c.RedirectURI != "" {
		return c.RedirectURI
	}
	return DefaultRedirectURI
}

// withSecret adds the client secret to an auth body when one is configured.
func (c *TraktClient) withSecret(body map[string]string) map[string]string {
	if c.ClientSecret != "" {
		body["client_secret"] = c.ClientSecret
	}
	return body
}

func (c *TraktClient) newRequest(ctx context.Context, method, target string, body any) (*http.Request, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode trakt request: %w", err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, rd)
	if err != nil {
		return nil, fmt.Errorf("build trakt request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("trakt-api-version", "2")
	req.Header.Set("trakt-api-key", c.ClientID)
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	return req, nil
}

func (c *TraktClient) do(req *http.Request) (*http.Response, error) {
	return send(c.HTTP, req, "trakt")
}

// send does req. Transport errors are reduced to their kind so a URL or header
// never ends up in a log line.
func send(client *http.Client, req *http.Request, service string) (*http.Response, error) {
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctxErr := req.Context().Err(); ctxErr != nil {
			return nil, fmt.Errorf("%s request to %s: %w", service, req.URL.Path, ctxErr)
		}
		var netErr interface{ Timeout() bool }
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, fmt.Errorf("%s request to %s timed out", service, req.URL.Path)
		}
		return nil, fmt.Errorf("%s request to %s failed", service, req.URL.Path)
	}
	return resp, nil
}

func drain(resp *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	_ = resp.Body.Close()
}

func retryAfter(h http.Header) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(h.Get("Retry-After"))); err == nil && s > 0 {
		return time.Duration(s) * time.Second
	}
	return time.Minute
}

// StartDevice asks Trakt for a device code.
func (c *TraktClient) StartDevice(ctx context.Context) (DeviceCode, error) {
	req, err := c.newRequest(ctx, http.MethodPost, c.authBase()+"/oauth/device/code", map[string]string{"client_id": c.ClientID})
	if err != nil {
		return DeviceCode{}, err
	}
	resp, err := c.do(req)
	if err != nil {
		return DeviceCode{}, err
	}
	defer drain(resp)
	if resp.StatusCode == http.StatusTooManyRequests {
		return DeviceCode{}, &RateLimitedError{Service: "trakt", RetryAfter: retryAfter(resp.Header)}
	}
	if resp.StatusCode != http.StatusOK {
		return DeviceCode{}, &StatusError{Service: "trakt", Path: req.URL.Path, Status: resp.StatusCode}
	}
	var dc DeviceCode
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&dc); err != nil {
		return DeviceCode{}, fmt.Errorf("decode trakt device code: %w", err)
	}
	if dc.DeviceCode == "" || dc.UserCode == "" {
		return DeviceCode{}, errors.New("trakt returned an empty device code")
	}
	return dc, nil
}

// PollDevice asks once whether the owner has approved the device code.
func (c *TraktClient) PollDevice(ctx context.Context, deviceCode string) (PollResult, Tokens, error) {
	body := c.withSecret(map[string]string{"code": deviceCode, "client_id": c.ClientID})
	req, err := c.newRequest(ctx, http.MethodPost, c.authBase()+"/oauth/device/token", body)
	if err != nil {
		return PollPending, Tokens{}, err
	}
	resp, err := c.do(req)
	if err != nil {
		return PollPending, Tokens{}, err
	}
	defer drain(resp)
	switch resp.StatusCode {
	case http.StatusOK:
		t, err := decodeTokens(resp.Body)
		if err != nil {
			return PollPending, Tokens{}, err
		}
		return PollLinked, t, nil
	case http.StatusBadRequest, http.StatusConflict:
		// A conflict is a code already traded in by another poll, which stores the link.
		return PollPending, Tokens{}, nil
	case http.StatusTooManyRequests:
		return PollSlowDown, Tokens{}, nil
	case http.StatusNotFound, http.StatusGone:
		return PollExpired, Tokens{}, nil
	case http.StatusTeapot:
		return PollDenied, Tokens{}, nil
	}
	return PollPending, Tokens{}, &StatusError{Service: "trakt", Path: req.URL.Path, Status: resp.StatusCode}
}

// Refresh trades a refresh token for a new pair. Trakt's refresh tokens are
// single-use, so the caller must store the returned pair before using it.
func (c *TraktClient) Refresh(ctx context.Context, refreshToken string) (Tokens, error) {
	body := c.withSecret(map[string]string{
		"refresh_token": refreshToken,
		"client_id":     c.ClientID,
		"redirect_uri":  c.redirectURI(),
		"grant_type":    "refresh_token",
	})
	req, err := c.newRequest(ctx, http.MethodPost, c.authBase()+"/oauth/token", body)
	if err != nil {
		return Tokens{}, err
	}
	resp, err := c.do(req)
	if err != nil {
		return Tokens{}, err
	}
	defer drain(resp)
	switch resp.StatusCode {
	case http.StatusOK:
		return decodeTokens(resp.Body)
	case http.StatusBadRequest, http.StatusUnauthorized:
		if !blamesClient(resp.Body) {
			return Tokens{}, ErrInvalidGrant
		}
	case http.StatusTooManyRequests:
		return Tokens{}, &RateLimitedError{Service: "trakt", RetryAfter: retryAfter(resp.Header)}
	}
	return Tokens{}, &StatusError{Service: "trakt", Path: req.URL.Path, Status: resp.StatusCode}
}

// blamesClient reports whether an OAuth refusal is about this server's own credentials or request, not the owner's token.
func blamesClient(body io.Reader) bool {
	var refusal struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 4096)).Decode(&refusal); err != nil {
		return false
	}
	switch refusal.Error {
	case "invalid_client", "unauthorized_client", "invalid_request", "unsupported_grant_type":
		return true
	}
	return false
}

// Revoke ends the access token at Trakt.
func (c *TraktClient) Revoke(ctx context.Context, accessToken string) error {
	body := c.withSecret(map[string]string{"token": accessToken, "client_id": c.ClientID})
	req, err := c.newRequest(ctx, http.MethodPost, c.authBase()+"/oauth/revoke", body)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer drain(resp)
	if resp.StatusCode != http.StatusOK {
		return &StatusError{Service: "trakt", Path: req.URL.Path, Status: resp.StatusCode}
	}
	return nil
}

func decodeTokens(r io.Reader) (Tokens, error) {
	var t Tokens
	if err := json.NewDecoder(io.LimitReader(r, 64<<10)).Decode(&t); err != nil {
		return Tokens{}, fmt.Errorf("decode trakt tokens: %w", err)
	}
	if t.AccessToken == "" || t.RefreshToken == "" {
		return Tokens{}, errors.New("trakt returned an incomplete token pair")
	}
	return t, nil
}

type traktIDs struct {
	IMDb string `json:"imdb"`
	TMDB int    `json:"tmdb"`
	TVDB int    `json:"tvdb"`
}

func (i traktIDs) ids() titleIDs { return titleIDs(i) }

// Activity is a stamp that moves when the owner's history or pauses change.
func (c *TraktClient) Activity(ctx context.Context, accessToken string) (string, error) {
	type times struct {
		Watched string `json:"watched_at"`
		Paused  string `json:"paused_at"`
	}
	var a struct {
		Movies   times `json:"movies"`
		Episodes times `json:"episodes"`
		Shows    struct {
			Reset string `json:"reset_at"`
		} `json:"shows"`
	}
	if _, err := c.getJSON(ctx, accessToken, "/sync/last_activities", nil, &a); err != nil {
		return "", err
	}
	stamp := strings.Join([]string{a.Movies.Watched, a.Movies.Paused, a.Episodes.Watched, a.Shows.Reset}, "|")
	if strings.Trim(stamp, "|") == "" {
		return "", nil
	}
	return stamp, nil
}

// Movies reads the owner's paused and watched movies.
func (c *TraktClient) Movies(ctx context.Context, accessToken string) (titles, int, error) {
	type playbackRow struct {
		Progress float64   `json:"progress"`
		PausedAt time.Time `json:"paused_at"`
		Type     string    `json:"type"`
		Movie    *struct {
			IDs traktIDs `json:"ids"`
		} `json:"movie"`
	}
	type watchedRow struct {
		LastWatchedAt time.Time `json:"last_watched_at"`
		Movie         *struct {
			IDs traktIDs `json:"ids"`
		} `json:"movie"`
	}
	playback, err := traktPages[playbackRow](ctx, c, accessToken, "/sync/playback/movies", traktMoviePage, "")
	if err != nil {
		return titles{}, 0, err
	}
	watched, err := traktPages[watchedRow](ctx, c, accessToken, "/sync/watched/movies", traktMoviePage, "")
	if err != nil {
		return titles{}, 0, err
	}
	b := newTitleBuilder()
	for _, w := range watched {
		if w.Movie != nil {
			b.add(w.Movie.IDs.ids(), 100, w.LastWatchedAt)
		}
	}
	for _, p := range playback {
		if p.Movie == nil || (p.Type != "" && p.Type != "movie") {
			continue
		}
		b.add(p.Movie.IDs.ids(), int(math.Floor(p.Progress)), p.PausedAt)
	}
	return b.t, b.count, nil
}

type traktShowRow struct {
	LastWatchedAt time.Time  `json:"last_watched_at"`
	ResetAt       *time.Time `json:"reset_at"`
	Show          *struct {
		IDs           traktIDs `json:"ids"`
		AiredEpisodes int      `json:"aired_episodes"`
	} `json:"show"`
	Seasons []struct {
		Number   int `json:"number"`
		Episodes []struct {
			Number        int       `json:"number"`
			LastWatchedAt time.Time `json:"last_watched_at"`
		} `json:"episodes"`
	} `json:"seasons"`
}

// watchedEpisodes counts regular episodes, and only those seen since the owner
// last restarted the series.
func (r traktShowRow) watchedEpisodes() int {
	n := 0
	for _, s := range r.Seasons {
		if s.Number == 0 {
			continue
		}
		for _, e := range s.Episodes {
			if r.ResetAt != nil && e.LastWatchedAt.Before(*r.ResetAt) {
				continue
			}
			n++
		}
	}
	return n
}

// Shows reads how much of each started series the owner has watched.
func (c *TraktClient) Shows(ctx context.Context, accessToken string) (titles, int, error) {
	rows, err := traktPages[traktShowRow](ctx, c, accessToken, "/sync/watched/shows", traktShowPage, "progress")
	if err != nil {
		return titles{}, 0, err
	}
	b := newTitleBuilder()
	for _, r := range rows {
		if r.Show != nil {
			b.add(r.Show.IDs.ids(), seriesPercent(r.watchedEpisodes(), r.Show.AiredEpisodes), r.LastWatchedAt)
		}
	}
	return b.t, b.count, nil
}

// traktPages reads every page of a list. X-Pagination-Page-Count ends the read,
// as does an empty page.
func traktPages[T any](ctx context.Context, c *TraktClient, accessToken, path string, limit int, extended string) ([]T, error) {
	q := url.Values{"limit": {strconv.Itoa(limit)}}
	if extended != "" {
		q.Set("extended", extended)
	}
	var out []T
	for page := 1; page <= maxTraktPages; page++ {
		q.Set("page", strconv.Itoa(page))
		var rows []T
		h, err := c.getJSON(ctx, accessToken, path, q, &rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
		pages, err := strconv.Atoi(h.Get("X-Pagination-Page-Count"))
		if len(rows) == 0 || err != nil || page >= pages {
			break
		}
	}
	return out, nil
}

func (c *TraktClient) getJSON(ctx context.Context, accessToken, path string, q url.Values, out any) (http.Header, error) {
	target := c.apiBase() + path
	if len(q) > 0 {
		target += "?" + q.Encode()
	}
	req, err := c.newRequest(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer drain(resp)
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case http.StatusTooManyRequests:
		return nil, &RateLimitedError{Service: "trakt", RetryAfter: retryAfter(resp.Header)}
	default:
		return nil, &StatusError{Service: "trakt", Path: path, Status: resp.StatusCode}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxSyncBody)).Decode(out); err != nil {
		return nil, fmt.Errorf("decode trakt %s: %w", path, err)
	}
	return resp.Header, nil
}
