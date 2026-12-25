package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// MediUX's public API and image host. Reading artwork needs no key.
var (
	mediuxAPI    = sourceBaseURL("MEDIUX_API", "https://api.mediux.io")
	mediuxImages = sourceBaseURL("MEDIUX_IMAGES", "https://img.mediux.io")
)

const (
	mediuxFoundTTL      = 24 * time.Hour
	mediuxNotFoundTTL   = 6 * time.Hour
	mediuxMaxBody       = 8 << 20
	mediuxSweepAt       = 4096
	mediuxFlightTimeout = 40 * time.Second
)

// MediUX is a curated-artwork source keyed on a TMDB id. It returns the poster
// and backdrop from the most downloaded community sets for a title.
type MediUX struct {
	baseURL    string // overrides mediuxAPI; set in tests
	imageBase  string // overrides mediuxImages; set in tests
	httpClient *http.Client
	lookup     *http.Client

	flight singleflight.Group
	mu     sync.Mutex
	cache  map[string]mediuxEntry
}

type mediuxEntry struct {
	meta    *MediaMeta
	expires time.Time
}

// NewMediUX creates the MediUX provider.
func NewMediUX() *MediUX {
	client := newHTTPClient("mediux", 12*time.Second)
	lookup := *client
	lookup.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &MediUX{httpClient: client, lookup: &lookup}
}

func (m *MediUX) Name() string { return "mediux" }

func (m *MediUX) api() string {
	if m.baseURL != "" {
		return strings.TrimRight(m.baseURL, "/")
	}
	return strings.TrimRight(mediuxAPI, "/")
}

func (m *MediUX) images() string {
	if m.imageBase != "" {
		return strings.TrimRight(m.imageBase, "/")
	}
	return strings.TrimRight(mediuxImages, "/")
}

type mediuxSetSummary struct {
	ID            int `json:"id"`
	DownloadCount int `json:"downloadCount"`
}

type mediuxAsset struct {
	ID        string `json:"id"`
	Extension string `json:"extension"`
	Set       *struct {
		ID int `json:"id"`
	} `json:"set"`
}

type mediuxAssets struct {
	Posters   []mediuxAsset `json:"posters"`
	Backdrops []mediuxAsset `json:"backdrops"`
}

// Fetch satisfies the Provider interface, delegating to FetchArtwork.
func (m *MediUX) Fetch(ctx context.Context, mediaType, id string) (*MediaMeta, error) {
	return m.FetchArtwork(ctx, mediaType, id, ArtworkOptions{})
}

// FetchArtwork returns the poster and backdrop for a numeric TMDB id. Answers
// are held for a while, since MediUX limits repeat requests for one URL.
func (m *MediUX) FetchArtwork(ctx context.Context, mediaType, id string, _ ArtworkOptions) (*MediaMeta, error) {
	tmdbID := strings.TrimSpace(id)
	if tmdbID == "" || !isNumericID(tmdbID) {
		return nil, fmt.Errorf("mediux: needs a numeric TMDB id, got %q: %w", id, errNotFound)
	}
	family := mediuxFamily(mediaType)
	key := family + "/" + tmdbID
	if meta, ok := m.cached(key); ok {
		if meta == nil {
			return nil, fmt.Errorf("mediux: no artwork for %s: %w", key, errNotFound)
		}
		return cloneMeta(meta), nil
	}
	ch := m.flight.DoChan(key, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), mediuxFlightTimeout)
		defer cancel()
		meta, err := m.fetch(ctx, family, tmdbID)
		switch {
		case err == nil:
			m.store(key, meta, mediuxFoundTTL)
		case errors.Is(err, errNotFound):
			m.store(key, nil, mediuxNotFoundTTL)
		}
		return meta, err
	})
	select {
	case r := <-ch:
		if r.Err != nil {
			return nil, r.Err
		}
		return cloneMeta(r.Val.(*MediaMeta)), nil
	case <-ctx.Done():
		return nil, fmt.Errorf("mediux: %s: %w", key, ctx.Err())
	}
}

func (m *MediUX) fetch(ctx context.Context, family, tmdbID string) (*MediaMeta, error) {
	mediuxID, err := m.resolve(ctx, family, tmdbID)
	if err != nil {
		return nil, err
	}
	var sets []mediuxSetSummary
	if err := m.get(ctx, "/"+family+"/"+mediuxID+"/sets", &sets); err != nil {
		return nil, err
	}
	var assets mediuxAssets
	if err := m.get(ctx, "/"+family+"/"+mediuxID+"/assets", &assets); err != nil {
		return nil, err
	}
	meta := m.mediaFromAssets(sets, assets)
	if meta.PosterURL == "" && meta.BackdropURL == "" {
		return nil, fmt.Errorf("mediux: no artwork for %s/%s: %w", family, tmdbID, errNotFound)
	}
	return meta, nil
}

// resolve maps a TMDB id to MediUX's own id through its provider lookup, which
// answers with a redirect to the title.
func (m *MediUX) resolve(ctx context.Context, family, tmdbID string) (string, error) {
	resp, err := m.do(ctx, m.lookup, "/"+family+"/tmdb/"+tmdbID)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, mediuxMaxBody))
	switch resp.StatusCode {
	case http.StatusFound, http.StatusMovedPermanently, http.StatusSeeOther, http.StatusTemporaryRedirect:
	case http.StatusNotFound:
		return "", fmt.Errorf("mediux: no %s for TMDB id %s: %w", family, tmdbID, errNotFound)
	default:
		return "", mediuxStatusError(resp)
	}
	loc, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		return "", fmt.Errorf("mediux: lookup redirect: %w", err)
	}
	id := path.Base(loc.Path)
	if !isNumericID(id) {
		return "", fmt.Errorf("mediux: lookup redirect to %q has no id", loc.Path)
	}
	return id, nil
}

func (m *MediUX) get(ctx context.Context, apiPath string, out any) error {
	resp, err := m.do(ctx, m.httpClient, apiPath)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return fmt.Errorf("mediux: %s: %w", apiPath, errNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return mediuxStatusError(resp)
	}
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, mediuxMaxBody)).Decode(&env); err != nil {
		return fmt.Errorf("mediux: decode %s: %w", apiPath, err)
	}
	if len(env.Data) == 0 || string(env.Data) == "null" {
		return fmt.Errorf("mediux: %s: %w", apiPath, errNotFound)
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("mediux: decode %s: %w", apiPath, err)
	}
	return nil
}

func (m *MediUX) do(ctx context.Context, client *http.Client, apiPath string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.api()+apiPath, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "XRDB/"+version()+" (+https://ibbylabs.dev)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mediux: request: %w", redactHTTPErr(err))
	}
	return resp, nil
}

// mediuxStatusError turns a non-success answer into an error, logging MediUX's
// own error code.
func mediuxStatusError(resp *http.Response) error {
	switch resp.StatusCode {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		wait := retryAfter(resp.Header.Get("Retry-After"))
		if wait == 0 && resp.StatusCode == http.StatusTooManyRequests {
			wait = 10 * time.Minute
		}
		return &RateLimitError{Source: "mediux", Status: resp.StatusCode, RetryAfter: wait}
	}
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&env) == nil && env.Error.Code != "" {
		slog.Default().Warn("MediUX refused a request",
			"status", resp.StatusCode, "code", env.Error.Code, "message", env.Error.Message)
	}
	return HTTPFault("mediux", resp.StatusCode)
}

// mediaFromAssets takes the poster and the backdrop each from the most
// downloaded set that has one.
func (m *MediUX) mediaFromAssets(sets []mediuxSetSummary, assets mediuxAssets) *MediaMeta {
	downloads := make(map[int]int, len(sets))
	for _, s := range sets {
		downloads[s.ID] = s.DownloadCount
	}
	return &MediaMeta{
		PosterURL:   m.imageURL(bestAsset(assets.Posters, downloads)),
		BackdropURL: m.imageURL(bestAsset(assets.Backdrops, downloads)),
	}
}

func bestAsset(list []mediuxAsset, downloads map[int]int) *mediuxAsset {
	score := func(a mediuxAsset) int {
		if a.Set == nil {
			return -1
		}
		if n, ok := downloads[a.Set.ID]; ok {
			return n
		}
		return -1
	}
	ranked := make([]mediuxAsset, 0, len(list))
	for _, a := range list {
		if a.ID != "" {
			ranked = append(ranked, a)
		}
	}
	if len(ranked) == 0 {
		return nil
	}
	sort.SliceStable(ranked, func(i, j int) bool { return score(ranked[i]) > score(ranked[j]) })
	return &ranked[0]
}

// imageURL is the asset's JPG copy, which fits a poster in 1000×1500 and a
// backdrop in 3840×2160.
func (m *MediUX) imageURL(a *mediuxAsset) string {
	if a == nil {
		return ""
	}
	return m.images() + "/assets/jpg/" + url.PathEscape(a.ID) + ".jpg"
}

func mediuxFamily(mediaType string) string {
	switch strings.ToLower(strings.TrimSpace(mediaType)) {
	case "series", "tv", "show", "shows":
		return "shows"
	}
	return "movies"
}

func (m *MediUX) cached(key string) (*MediaMeta, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.cache[key]
	if !ok || time.Now().After(e.expires) {
		return nil, false
	}
	return e.meta, true
}

func (m *MediUX) store(key string, meta *MediaMeta, ttl time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cache == nil {
		m.cache = make(map[string]mediuxEntry)
	}
	now := time.Now()
	if len(m.cache) >= mediuxSweepAt {
		for k, e := range m.cache {
			if now.After(e.expires) {
				delete(m.cache, k)
			}
		}
		for k := range m.cache {
			if len(m.cache) <= mediuxSweepAt*3/4 {
				break
			}
			delete(m.cache, k)
		}
	}
	m.cache[key] = mediuxEntry{meta: meta, expires: now.Add(ttl)}
}

func cloneMeta(meta *MediaMeta) *MediaMeta {
	if meta == nil {
		return nil
	}
	c := *meta
	return &c
}

// maxNumericIDLen is longer than any TMDB, TVDB or MediUX id.
const maxNumericIDLen = 12

func isNumericID(s string) bool {
	if s == "" || len(s) > maxNumericIDLen {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
