package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"xrdb_rewrite/internal/logging"
)

var mdblistBase = sourceBaseURL("MDBLIST", "https://api.mdblist.com")

// mdblistAltBase is MDBList's other host for the same data. It answers movies
// and shows from one call, reports a missing title as a 200 with response
// false, and carries no awards field.
var mdblistAltBase = sourceBaseURL("MDBLIST_ALT", "https://mdblist.com/api")

// errHostUnreachable marks a failure of api.mdblist.com itself rather than of
// the request or the key. Only these are worth retrying on the other host: a
// refusal is metered against the key, which both hosts share.
var errHostUnreachable = errors.New("mdblist: host unreachable")

// MDBList is the MDBList metadata provider.
// It accepts an IMDb tt-prefixed ID and returns ratings from multiple sources
// (IMDb, Rotten Tomatoes, Metacritic, Letterboxd, Trakt, and MDBList's own aggregate).
type MDBList struct {
	mu         sync.RWMutex
	keys       *keyRing
	baseURL    string // overrides mdblistBase; set in tests
	altBaseURL string // overrides mdblistAltBase; set in tests
	httpClient *http.Client
	// knownType remembers which endpoint answered for a title. A bare
	// /poster/tt... request carries no content type, so a series would otherwise
	// spend a guaranteed 404 on the movie endpoint every single render, against
	// the one source that meters by the day.
	knownType sync.Map // imdb id -> "movie" | "show"
	// batcher joins sweep lookups into one request; nil when batching is off.
	batcher *mdblistBatcher
	// quiet holds sweep lookups off MDBList at the top of each hour; nil is off.
	quiet *mdblistQuietWindow
	// probing is set once startup has loaded the budgets; probeMu serialises runs.
	probing atomic.Bool
	probeMu sync.Mutex
}

// NewMDBList creates an MDBList provider.
func NewMDBList(apiKey string) *MDBList {
	m := &MDBList{
		keys:       newKeyRing(apiKey),
		httpClient: newHTTPClient("mdblist", 10*time.Second),
	}
	// The budget counts every key's calls together, so it needs to know how many
	// there are to hold its reserve against the ring rather than one key.
	noteKeyRing("mdblist", m.keys.all())
	if minutes := mdblistBulkQuietMinutes(); minutes > 0 {
		m.quiet = newMDBListQuietWindow(minutes)
		m.log().Info("MDBList skips sweep lookups at the top of each hour",
			"quiet_minutes", minutes)
	} else {
		m.log().Info("MDBList's top-of-hour quiet window for sweep lookups is off",
			"quiet_minutes", minutes)
	}
	if size := mdblistBatchSize(); size > 1 {
		m.batcher = newMDBListBatcher(m, size, mdblistBatchWindow())
		slots, wait := mdblistBulkBatchSlots(), mdblistBulkBatchWait()
		m.batcher.capBulk(slots, wait)
		m.log().Info("MDBList joins sweep lookups into batches",
			"batch_size", size, "window_ms", mdblistBatchWindow().Milliseconds(),
			"bulk_batches_in_flight", slots, "bulk_slot_wait_ms", wait.Milliseconds())
	}
	return m
}

func (m *MDBList) Name() string { return "mdblist" }

// UpdateCredentials swaps the live API keys so a key saved in the UI takes
// effect without a restart. Several may be given, separated by commas.
func (m *MDBList) UpdateCredentials(apiKey string) {
	m.mu.Lock()
	m.keys.set(apiKey)
	m.mu.Unlock()
	noteKeyRing("mdblist", m.keys.all())
	if m.probing.Load() {
		go m.probeKeys(context.Background(), dailyBudgetFor("mdblist"))
	}
}

// HasCredentials reports whether the provider can make authenticated requests.
func (m *MDBList) HasCredentials() bool {
	return m.key(context.Background()) != ""
}

func (m *MDBList) key(ctx context.Context) string {
	// An owner-supplied credential stands in for the server's for this render.
	if k := keyFrom(ctx, KeyMDBList); k != "" {
		return k
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.keys.current()
}

// pick is key for an outgoing request, which may move a spread key list on.
func (m *MDBList) pick(ctx context.Context) string {
	if k := keyForRequest(ctx, KeyMDBList); k != "" {
		return k
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.keys.pick()
}

// Fetch retrieves multi-provider ratings from MDBList for the given IMDB tt-ID.
// AppliesTo reports whether the id is one MDBList can answer for.
func (m *MDBList) AppliesTo(_ context.Context, _, id string) bool { return isIMDbTitleOnly(id) }

// Returns an error (not a fatal failure) when the ID is not an IMDb tt-ID.
func (m *MDBList) Fetch(ctx context.Context, mediaType, id string) (*MediaMeta, error) {
	if m.key(ctx) == "" {
		return nil, fmt.Errorf("mdblist: no api key configured: %w", ErrNotConfigured)
	}
	if !isIMDbTitleOnly(id) {
		return nil, fmt.Errorf("mdblist: requires imdb tt-id, got %q: %w", id, ErrNotApplicable)
	}
	if err := m.quiet.hold(ctx); err != nil {
		return nil, err
	}
	if m.batcher.batches(ctx) {
		return m.batcher.fetch(ctx, id)
	}

	// MDBList serves movies and shows from distinct endpoints, but the artwork
	// surface (poster/backdrop/logo) doesn't tell us which. Try the type implied
	// by the content-type hint first, then fall back to the other on a not-found.
	// Without this, a series requested via the poster/logo surfaces hits the
	// movie endpoint, 404s, and every MDBList-sourced rating silently vanishes.
	primary, secondary := "movie", "show"
	if isSeriesType(mediaType) {
		primary, secondary = "show", "movie"
	}
	// A previous lookup already learned which endpoint holds this title.
	if remembered, ok := m.knownType.Load(id); ok {
		if kind, _ := remembered.(string); kind == "movie" || kind == "show" {
			primary = kind
			secondary = "show"
			if kind == "show" {
				secondary = "movie"
			}
		}
	}
	meta, err := m.fetchType(ctx, primary, id)
	if errors.Is(err, errNotFound) {
		if meta, err = m.fetchType(ctx, secondary, id); err == nil {
			m.knownType.Store(id, secondary)
			return meta, nil
		}
		return m.orAlternate(ctx, id, meta, err)
	}
	if err == nil {
		m.knownType.Store(id, primary)
		return meta, nil
	}
	return m.orAlternate(ctx, id, meta, err)
}

// orAlternate answers from MDBList's other host when the first one could not be
// reached. Anything else is returned as it stands: a refused key and a title
// that does not exist give the same answer on both hosts, and asking twice
// spends an allowance to learn nothing.
func (m *MDBList) orAlternate(ctx context.Context, id string, meta *MediaMeta, err error) (*MediaMeta, error) {
	// Our own pacing refused the call; the second host shares the governor.
	if !errors.Is(err, errHostUnreachable) || errors.Is(err, ErrGovernorBacklog) {
		return meta, err
	}
	alt, altErr := m.fetchAlternate(ctx, id)
	if altErr != nil {
		m.log().WarnContext(ctx, "Both MDBList hosts failed, so its ratings are missing from this render",
			"id", logging.RequestID(ctx), "media_id", id,
			"primary_error", err, "alternate_error", altErr)
		return meta, err
	}
	m.log().InfoContext(ctx, "MDBList answered from its second host, the first was unreachable",
		"id", logging.RequestID(ctx), "media_id", id, "primary_error", err)
	return alt, nil
}

// fetchAlternate queries mdblist.com/api, which answers for movies and shows
// from one call. Its failures do not arrive the way the first host's do: a
// missing title is a 200 whose body says otherwise, and it carries no awards
// field at all, so a render wanting the awards badge gets nothing rather than a
// wrong answer.
func (m *MDBList) fetchAlternate(ctx context.Context, id string) (*MediaMeta, error) {
	base := mdblistAltBase
	if m.altBaseURL != "" {
		base = m.altBaseURL
	}
	params := url.Values{"apikey": {m.pick(ctx)}, "i": {id}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mdblist alternate: request: %w", redactHTTPErr(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// This host answers 503 to a spent allowance and to a bad key alike, so
		// the status cannot say which. Reported as a fault rather than guessed at.
		return nil, HTTPFault("mdblist", resp.StatusCode)
	}
	var payload mdblistPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("mdblist alternate: decode response: %w", err)
	}
	if payload.Response != nil && !*payload.Response {
		return nil, fmt.Errorf("mdblist alternate: %q: %s: %w", id, payload.Error, ErrAnsweredNotFound)
	}
	return &MediaMeta{
		Ratings:       parseMDBListRatings(payload),
		ContentRating: commonSenseAge(payload),
		Awards:        ParseAwards(payload.Awards),
	}, nil
}

// fetchType queries one MDBList endpoint (mdbType is "movie" or "show"). It
// returns a wrapped errNotFound on a 404 so Fetch can retry the other type.
func (m *MDBList) fetchType(ctx context.Context, mdbType, id string) (*MediaMeta, error) {
	base := mdblistBase
	if m.baseURL != "" {
		base = m.baseURL
	}
	used := m.pick(ctx)
	params := url.Values{"apikey": {used}}
	endpoint := fmt.Sprintf("%s/imdb/%s/%s?%s", base, mdbType, url.PathEscape(id), params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mdblist: request: %w: %w", redactHTTPErr(err), errHostUnreachable)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		// 503 is how MDBList refuses a spent allowance, not how a host fails.
		return nil, m.refusal(ctx, resp, used)
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("mdblist: unauthorized (check api key): %w", HTTPFault("mdblist", resp.StatusCode))
	case http.StatusNotFound:
		return nil, fmt.Errorf("mdblist: %s not found for %q: %w", mdbType, id, ErrAnsweredNotFound)
	}
	if resp.StatusCode >= 500 {
		return nil, fmt.Errorf("%w: %w", HTTPFault("mdblist", resp.StatusCode), errHostUnreachable)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, HTTPFault("mdblist", resp.StatusCode)
	}

	var payload mdblistPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("mdblist: decode response: %w", err)
	}

	meta := &MediaMeta{
		Ratings:       parseMDBListRatings(payload),
		ContentRating: commonSenseAge(payload),
		Awards:        ParseAwards(payload.Awards),
	}
	// Raw sources alongside the kept ones: a name the parser does not recognise
	// is dropped, so the kept list alone cannot show that it arrived.
	if m.log().Enabled(ctx, slog.LevelDebug) {
		raw := make([]string, 0, len(payload.Ratings))
		for _, r := range payload.Ratings {
			raw = append(raw, r.Source)
		}
		kept := make([]string, 0, len(meta.Ratings))
		for _, r := range meta.Ratings {
			kept = append(kept, r.Source)
		}
		m.log().DebugContext(ctx, "MDBList answered",
			"id", logging.RequestID(ctx), "media_id", id, "media_type", mdbType,
			"raw_sources", raw, "kept_sources", kept, "raw_awards", payload.Awards)
	}
	return meta, nil
}

// refusal classifies a rate-limit response. mdblist meters a daily allowance
// rather than a per-second rate, so a spent allowance stands until the window
// rolls over and every further request is spent being refused. QuotaExhausted
// is what routes that into the longer cooldown; without it a spent day is
// indistinguishable from an ordinary refusal.
//
// The header is the only thing that can tell them apart, and whether mdblist
// sends it on a 429 is not established. When it is absent the refusal is logged
// as unclassified rather than guessed at, which answers the question the next
// time one arrives.
func (m *MDBList) refusal(ctx context.Context, resp *http.Response, used string) error {
	err := &RateLimitError{
		Source:     "mdblist",
		Status:     resp.StatusCode,
		RetryAfter: retryAfter(resp.Header.Get("Retry-After")),
	}

	remaining, ok := headerNumber(resp.Header, "X-RateLimit-Remaining")
	switch {
	case ok && remaining <= 0:
		err.QuotaExhausted = true
		// An owner-supplied credential has its own allowance; spending it says
		// nothing about ours and must not move the server's ring.
		if HasOwnerKey(ctx, KeyMDBList) {
			noteOwnerKeySpent(ctx, KeyMDBList, used)
		} else {
			m.keys.markSpent(used)
		}
		m.log().WarnContext(ctx, "mdblist refused a request and its daily allowance is spent",
			"status", resp.StatusCode, "remaining", remaining, "keys", m.keys.size())
	case ok:
		m.log().WarnContext(ctx, "mdblist refused a request with allowance left",
			"status", resp.StatusCode, "remaining", remaining)
	default:
		m.log().WarnContext(ctx, "mdblist refused a request without an allowance header, so it cannot be classified",
			"status", resp.StatusCode)
	}
	return err
}

func (m *MDBList) log() *slog.Logger { return slog.Default() }

type mdblistPayload struct {
	Score   float64         `json:"score"`
	Ratings []mdblistRating `json:"ratings"`
	Awards  string          `json:"awards"`
	// Response and Error carry mdblist.com/api's verdict, which it reports in
	// the body with a 200 rather than in the status.
	Response    *bool  `json:"response"`
	Error       string `json:"error"`
	AgeRating   *int   `json:"age_rating"`
	CommonSense *struct {
		CommonSense *int `json:"common_sense"`
	} `json:"commonsense_media"`
}

// commonSenseAge renders the Common Sense recommended minimum age as an age
// rating, e.g. "9+". MDBList reports it at the top level and inside the
// commonsense_media object; either will do.
func commonSenseAge(p mdblistPayload) string {
	age := 0
	switch {
	case p.AgeRating != nil && *p.AgeRating > 0:
		age = *p.AgeRating
	case p.CommonSense != nil && p.CommonSense.CommonSense != nil && *p.CommonSense.CommonSense > 0:
		age = *p.CommonSense.CommonSense
	default:
		return ""
	}
	if age > 21 {
		return ""
	}
	return strconv.Itoa(age) + "+"
}

type mdblistRating struct {
	Source string  `json:"source"`
	Value  float64 `json:"value"`
	Score  float64 `json:"score"`
	Votes  int     `json:"votes"`
}

func parseMDBListRatings(p mdblistPayload) []Rating {
	seen := make(map[string]bool)
	var out []Rating

	for _, r := range p.Ratings {
		source := normalizeMDBSource(r.Source)
		if source == "" || seen[source] {
			continue
		}
		v := r.Value
		if v == 0 {
			v = r.Score
		}
		// Letterboxd's value is out of 5 on single lookups and out of 10 in
		// batches; score is 0-100 on both.
		if source == "letterboxd" && r.Score > 0 {
			v = r.Score / 20
		}
		if v == 0 {
			continue
		}
		normalized, label := mdblistNormalize(source, v)
		if normalized <= 0 {
			continue
		}
		seen[source] = true
		out = append(out, Rating{
			Source: source,
			Value:  normalized,
			Votes:  r.Votes,
			Label:  label,
		})
	}

	// MDBList aggregate score
	if p.Score > 0 && !seen["mdblist"] {
		out = append(out, Rating{
			Source: "mdblist",
			Value:  p.Score / 10,
			Label:  fmt.Sprintf("%.0f", p.Score),
		})
	}

	return out
}

// RatingSources lists the ratings this provider can supply, so a render that
// selected none of them skips the call. It must hold every identifier
// normalizeMDBSource can return; TestMDBListDeclaresEverySourceItMaps checks that.
func (m *MDBList) RatingSources() []string {
	return []string{
		"imdb", "rt", "rtaudience", "metacritic", "metacriticuser", "letterboxd",
		"mdblist", "trakt", "tmdb", "rogerebert", "commonsense", "mal", "anilist",
	}
}

// ProvidesAwards marks MDBList as a source of the awards summary, so a render
// that wants the awards badge fetches it even when no MDBList rating is shown.
func (m *MDBList) ProvidesAwards() bool { return true }

// normalizeMDBSource maps MDBList source strings to canonical source identifiers.
func normalizeMDBSource(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "imdb":
		return "imdb"
	case "tomatoes":
		return "rt"
	case "tomatoes_audience", "tomatoesaudience", "popcorn", "popcornmeter", "popcorntime":
		// api.mdblist.com sends "popcorn"; mdblist.com/api sends
		// "tomatoesaudience". The underscored spelling is kept for compatibility.
		return "rtaudience"
	case "metacritic":
		return "metacritic"
	case "metacritic_user", "metacriticuser", "metacriticusers":
		// The API sends "metacriticuser"; the underscored spelling is kept for
		// compatibility. Missing it dropped the score before it reached a badge.
		return "metacriticuser"
	case "letterboxd":
		return "letterboxd"
	case "mdblist":
		return "mdblist"
	case "trakt":
		return "trakt"
	case "tmdb":
		return "tmdb"
	case "rogerebert":
		return "rogerebert"
	case "commonsense":
		return "commonsense"
	case "myanimelist", "mal":
		return "mal"
	case "anilist":
		return "anilist"
	}
	return ""
}

// mdblistNormalize converts a raw MDBList value to a 0-10 normalized float and
// a display label appropriate for that provider.
func mdblistNormalize(source string, value float64) (float64, string) {
	switch source {
	case "imdb":
		// Already 0–10 scale
		return value, fmt.Sprintf("%.1f", value)
	case "tmdb":
		// MDBList reports TMDB as a 0–100 percentage, while TMDB itself shows a
		// 0–10 score, so 76 here is the 7.6 a viewer expects to read.
		return value / 10, fmt.Sprintf("%.1f", value/10)
	case "rt", "rtaudience":
		// 0–100 percentage
		return value / 10, fmt.Sprintf("%.0f%%", value)
	case "metacritic":
		// 0–100 score
		return value / 10, fmt.Sprintf("%.0f", value)
	case "metacriticuser":
		// Metacritic's user score is out of 10, unlike its critic score.
		return value, fmt.Sprintf("%.1f", value)
	case "letterboxd":
		// 0–5 scale → normalise to 0–10
		return value * 2, fmt.Sprintf("%.1f", value)
	case "rogerebert":
		// Roger Ebert uses a 0–4 star scale.
		return value / 4 * 10, fmt.Sprintf("%.1f", value)
	case "mdblist", "trakt", "commonsense":
		// 0–100 aggregate
		return value / 10, fmt.Sprintf("%.0f", value)
	case "mal", "anilist":
		// 0–10 scale
		return value, fmt.Sprintf("%.1f", value)
	default:
		if value > 10 {
			return value / 10, fmt.Sprintf("%.0f", value)
		}
		return value, fmt.Sprintf("%.1f", value)
	}
}
