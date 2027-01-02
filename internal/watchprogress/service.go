package watchprogress

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/profile"
)

const (
	defaultCacheTTL = 5 * time.Minute
	// mdblistCacheTTL keeps an owner inside MDBList's free daily allowance.
	mdblistCacheTTL   = 10 * time.Minute
	defaultFailureTTL = time.Minute
	// defaultWaitTimeout is how long renders wait for a read, counted from its start.
	defaultWaitTimeout = 6 * time.Second
	// readTimeout bounds a whole read, every page of it.
	readTimeout = 90 * time.Second
	// fullReadEvery is how long an unchanged activity stamp can stand in for a
	// full read. Episodes air without moving the stamp.
	fullReadEvery = 6 * time.Hour
	// refreshMargin is how long before expiry a token is renewed. Trakt access
	// tokens last 7 days.
	refreshMargin = 24 * time.Hour
	// staleWindow is how long the last map read keeps being served while the
	// tracker is failing.
	staleWindow = 6 * time.Hour
	// minPollInterval is the floor between device-token polls for one profile.
	minPollInterval = 5 * time.Second
	maxEntries      = 1024
)

// TokenStore holds each profile's sealed Trakt link.
type TokenStore interface {
	TraktAuth(profileID string) (*profile.TraktAuth, error)
	SetTraktAuth(profileID string, a *profile.TraktAuth) error
	ChangeTraktAuth(profileID string, change func(now *profile.TraktAuth) (*profile.TraktAuth, bool)) error
	CanStoreSecrets() bool
}

// Options configures a Service.
type Options struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	UserAgent    string
	APIBase      string
	AuthBase     string
	HTTP         *http.Client
	Logger       *slog.Logger
	CacheTTL     time.Duration
	FailureTTL   time.Duration
	FetchTimeout time.Duration
	MDBListBase  string
	Now          func() time.Time
}

// Source is the tracker an owner's progress is read from.
type Source string

const (
	SourceTrakt   Source = "trakt"
	SourceMDBList Source = "mdblist"
)

// Owner is whose progress to read, and from where.
type Owner struct {
	ProfileID  string
	Source     Source
	MDBListKey string
}

// cacheKey separates sources and MDBList keys, so changing either starts afresh.
func (o Owner) cacheKey() string {
	if o.Source != SourceMDBList {
		return o.ProfileID
	}
	sum := sha256.Sum256([]byte("mdblist|" + o.MDBListKey))
	return o.ProfileID + "|mdblist|" + hex.EncodeToString(sum[:8])
}

func (o Owner) sourceName() string {
	if o.Source == SourceMDBList {
		return "MDBList"
	}
	return "Trakt"
}

// Service reads owners' progress from their tracker and keeps each owner's map
// for a few minutes, so a page of posters costs one read.
type Service struct {
	client       *TraktClient
	mdblist      *MDBListClient
	store        TokenStore
	log          *slog.Logger
	cacheTTL     time.Duration
	failureTTL   time.Duration
	fetchTimeout time.Duration
	now          func() time.Time

	mu       sync.Mutex
	entries  map[string]*entry
	lastPoll map[string]time.Time

	// refreshing serialises token refreshes: Trakt refresh tokens are single-use.
	refreshing sync.Mutex
}

type entry struct {
	m       Map
	until   time.Time
	loaded  bool
	loading chan struct{}
	started time.Time // when the read under way began
	// good is the last map the tracker answered with, served through a failure
	// until staleWindow after goodAt.
	good    Map
	goodAt  time.Time
	hasGood bool
	// showsAt is when the tracker last answered for series.
	showsAt time.Time
	// stamp is the activity good was read at, and fullAt when it was read whole.
	stamp  string
	fullAt time.Time
}

// outcome is what a read established.
type outcome int

const (
	fetchOK     outcome = iota // the map is current
	fetchGone                  // no link, or the tracker refused the credential
	fetchFailed                // the read failed; the last good map still stands
)

// reading is the result of one fetch.
type reading struct {
	m       Map
	ttl     time.Duration
	outcome outcome
	err     error
	stamp   string
	fullAt  time.Time
	showsAt time.Time
}

// New builds a Service. It is usable whatever the options; Available says
// whether it can do anything.
func New(store TokenStore, o Options) *Service {
	httpClient := o.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	s := &Service{
		client: &TraktClient{
			ClientID: o.ClientID, ClientSecret: o.ClientSecret, RedirectURI: o.RedirectURI,
			APIBase: o.APIBase, AuthBase: o.AuthBase, UserAgent: o.UserAgent, HTTP: httpClient,
		},
		mdblist:      &MDBListClient{APIBase: o.MDBListBase, UserAgent: o.UserAgent, HTTP: httpClient},
		store:        store,
		log:          o.Logger,
		cacheTTL:     o.CacheTTL,
		failureTTL:   o.FailureTTL,
		fetchTimeout: o.FetchTimeout,
		now:          o.Now,
		entries:      map[string]*entry{},
		lastPoll:     map[string]time.Time{},
	}
	if s.log == nil {
		s.log = slog.Default()
	}
	if s.cacheTTL <= 0 {
		s.cacheTTL = defaultCacheTTL
	}
	if s.failureTTL <= 0 {
		s.failureTTL = defaultFailureTTL
	}
	if s.fetchTimeout <= 0 {
		s.fetchTimeout = defaultWaitTimeout
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// Available reports whether Trakt linking can work on this server.
func (s *Service) Available() bool {
	return s != nil && s.client.ClientID != "" && s.store != nil && s.store.CanStoreSecrets()
}

// canRead reports whether o names a source this server can ask.
func (s *Service) canRead(o Owner) bool {
	if s == nil || o.ProfileID == "" {
		return false
	}
	if o.Source == SourceMDBList {
		return o.MDBListKey != ""
	}
	return s.Available()
}

// Percent is how far the owner is through the movie or series mediaID, 0 when
// unknown or when their tracker could not be read.
func (s *Service) Percent(ctx context.Context, o Owner, mediaID, contentType string) int {
	if !s.canRead(o) || !IDKnown(mediaID, contentType) {
		return 0
	}
	return s.progressFor(ctx, o).Percent(mediaID, contentType)
}

// Invalidate drops the Trakt map cached for a profile, including one being read.
func (s *Service) Invalidate(profileID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, profileID)
}

// standing is the map an entry can still serve while a read runs.
func (e *entry) standing(now time.Time) Map {
	if !e.loaded || (e.hasGood && now.Sub(e.goodAt) > staleWindow) {
		return Map{}
	}
	return e.m
}

// standingShows is the series progress still young enough to serve.
func (e *entry) standingShows(now time.Time) titles {
	if now.Sub(e.showsAt) > staleWindow {
		return titles{}
	}
	return e.good.shows
}

func (s *Service) progressFor(ctx context.Context, o Owner) Map {
	key := o.cacheKey()
	s.mu.Lock()
	e := s.entries[key]
	now := s.now()
	if e != nil && e.loaded && (now.Before(e.until) || e.loading != nil) {
		// Fresh, or being refreshed: the last map stands until the new one lands.
		m := e.m
		if e.loading != nil {
			m = e.standing(now)
		}
		s.mu.Unlock()
		return m
	}
	if e == nil {
		s.pruneLocked(now)
		e = &entry{}
		s.entries[key] = e
	}
	if e.loading == nil {
		e.loading, e.started = make(chan struct{}), now
		go s.load(context.WithoutCancel(ctx), o, key, e, *e)
	}
	ch := e.loading
	left := s.fetchTimeout - now.Sub(e.started)
	s.mu.Unlock()

	wait := time.NewTimer(max(left, 0))
	defer wait.Stop()
	select {
	case <-ch:
	case <-ctx.Done():
	case <-wait.C:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries[key] != e {
		// Unlinked or relinked while this read ran; its answer is not wanted.
		return Map{}
	}
	if e.loading != nil {
		return e.standing(s.now())
	}
	return e.m
}

// load reads o's progress into e. prev is e as it was when the read started.
func (s *Service) load(ctx context.Context, o Owner, key string, e *entry, prev entry) {
	readCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	res := s.fetchRecovered(readCtx, o, prev)

	s.mu.Lock()
	ch := e.loading
	e.loading = nil
	defer close(ch)
	if s.entries[key] != e {
		s.mu.Unlock()
		return
	}
	now := s.now()
	kept, staleFor := false, time.Duration(0)
	switch res.outcome {
	case fetchOK:
		e.good, e.goodAt, e.hasGood = res.m, now, true
		e.stamp, e.fullAt, e.showsAt = res.stamp, res.fullAt, res.showsAt
	case fetchGone:
		e.good, e.hasGood, e.stamp = Map{}, false, ""
	case fetchFailed:
		staleFor = now.Sub(e.goodAt)
		if e.hasGood && staleFor <= staleWindow {
			e.good.shows = e.standingShows(now)
			res.m, kept = e.good, true
		} else {
			e.good, e.hasGood, e.stamp = Map{}, false, ""
		}
	}
	e.m, e.loaded, e.until = res.m, true, now.Add(res.ttl)
	s.mu.Unlock()

	if res.err == nil {
		return
	}
	attrs := []any{"id", logging.RequestID(ctx), "profile_id", o.ProfileID, "source", string(o.Source),
		"error", res.err, "retry_in_s", int(res.ttl.Seconds())}
	switch {
	case res.outcome == fetchOK:
		s.log.WarnContext(ctx, "Could not read series progress from "+o.sourceName()+"; movies are up to date", attrs...)
	case kept:
		s.log.WarnContext(ctx, "Could not read watched progress from "+o.sourceName()+"; serving the last progress it returned",
			append(attrs, "stale_s", int(staleFor.Seconds()))...)
	case errors.Is(res.err, ErrKeyRefused):
		s.log.WarnContext(ctx, "MDBList refused a profile's API key, so its posters show no bar", attrs...)
	case res.outcome == fetchFailed:
		s.log.WarnContext(ctx, "Could not read watched progress from "+o.sourceName()+"; posters show no bar until it answers", attrs...)
	}
}

// fetchRecovered is fetch with a panic turned into a failed read. The read has
// its own goroutine, so nothing above it would recover one.
func (s *Service) fetchRecovered(ctx context.Context, o Owner, prev entry) (res reading) {
	defer func() {
		if v := recover(); v != nil {
			s.log.ErrorContext(ctx, "Recovered from a panic while reading watched progress from "+o.sourceName(),
				"id", logging.RequestID(ctx), "profile_id", o.ProfileID, "panic", fmt.Sprint(v), "stack", string(debug.Stack()))
			res = s.failed(fmt.Errorf("panic while reading watched progress: %v", v))
		}
	}()
	return s.fetch(ctx, o, prev)
}

func (s *Service) pruneLocked(now time.Time) {
	if len(s.entries) < maxEntries {
		return
	}
	for id, e := range s.entries {
		if e.loading == nil && now.After(e.until) {
			delete(s.entries, id)
		}
	}
}

// tracker is one owner's account at one service, credentials included.
type tracker struct {
	activity func(context.Context) (string, error)
	movies   func(context.Context) (titles, int, error)
	shows    func(context.Context) (titles, int, error)
	ttl      time.Duration
}

// fetch reads the owner's map and says how long to keep it. A failure is kept
// for the failure window, so a page of posters during an outage makes one
// attempt and logs one warning.
func (s *Service) fetch(ctx context.Context, o Owner, prev entry) reading {
	if o.Source == SourceMDBList {
		res, err := s.read(ctx, o, prev, tracker{
			activity: func(ctx context.Context) (string, error) { return s.mdblist.Activity(ctx, o.MDBListKey) },
			movies:   func(ctx context.Context) (titles, int, error) { return s.mdblist.Movies(ctx, o.MDBListKey) },
			shows:    func(ctx context.Context) (titles, int, error) { return s.mdblist.Shows(ctx, o.MDBListKey) },
			ttl:      max(s.cacheTTL, mdblistCacheTTL),
		})
		if err != nil {
			return s.failed(err)
		}
		return res
	}
	auth, err := s.store.TraktAuth(o.ProfileID)
	if err != nil {
		return reading{ttl: s.failureTTL, outcome: fetchFailed, err: err}
	}
	if !auth.Linked() {
		return reading{ttl: s.cacheTTL, outcome: fetchGone}
	}
	if auth, err = s.freshAuth(ctx, o.ProfileID, auth, false); err != nil {
		return s.failed(err)
	}
	res, err := s.read(ctx, o, prev, s.traktTracker(auth.AccessToken))
	if errors.Is(err, ErrUnauthorized) {
		if auth, err = s.freshAuth(ctx, o.ProfileID, auth, true); err == nil {
			res, err = s.read(ctx, o, prev, s.traktTracker(auth.AccessToken))
		}
	}
	if err != nil {
		return s.failed(err)
	}
	return res
}

func (s *Service) traktTracker(token string) tracker {
	return tracker{
		activity: func(ctx context.Context) (string, error) { return s.client.Activity(ctx, token) },
		movies:   func(ctx context.Context) (titles, int, error) { return s.client.Movies(ctx, token) },
		shows:    func(ctx context.Context) (titles, int, error) { return s.client.Shows(ctx, token) },
		ttl:      s.cacheTTL,
	}
}

// read asks t for what changed since prev. A failure reading series alone keeps
// the movies just read and the series prev had.
func (s *Service) read(ctx context.Context, o Owner, prev entry, t tracker) (reading, error) {
	stamp, err := t.activity(ctx)
	if err != nil {
		if refused(err) || ctx.Err() != nil {
			return reading{}, err
		}
		s.log.DebugContext(ctx, "Could not read recent activity from "+o.sourceName()+"; reading the full history",
			"id", logging.RequestID(ctx), "profile_id", o.ProfileID, "error", err)
		stamp = ""
	}
	if stamp != "" && prev.hasGood && prev.stamp == stamp && s.now().Sub(prev.fullAt) < fullReadEvery {
		return reading{m: prev.good, ttl: t.ttl, stamp: stamp, fullAt: prev.fullAt, showsAt: s.now()}, nil
	}
	movies, nMovies, err := t.movies(ctx)
	if err != nil {
		return reading{}, err
	}
	shows, nShows, err := t.shows(ctx)
	if err != nil {
		if errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrKeyRefused) {
			return reading{}, err
		}
		return reading{m: Map{movies: movies, shows: prev.standingShows(s.now())}, ttl: s.retryIn(err), err: err, showsAt: prev.showsAt}, nil
	}
	s.log.DebugContext(ctx, "Read watched progress from "+o.sourceName(),
		"id", logging.RequestID(ctx), "profile_id", o.ProfileID, "movies", nMovies, "series", nShows)
	now := s.now()
	return reading{m: Map{movies: movies, shows: shows}, ttl: t.ttl, stamp: stamp, fullAt: now, showsAt: now}, nil
}

// refused reports an answer that asking again at once would repeat.
func refused(err error) bool {
	var rl *RateLimitedError
	return errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrKeyRefused) || errors.As(err, &rl)
}

// retryIn is the failure window, or the tracker's Retry-After when longer.
func (s *Service) retryIn(err error) time.Duration {
	var rl *RateLimitedError
	if errors.As(err, &rl) && rl.RetryAfter > s.failureTTL {
		return rl.RetryAfter
	}
	return s.failureTTL
}

// failed classifies a failed read. Only a refused credential ends the owner's
// progress; anything else is retried.
func (s *Service) failed(err error) reading {
	if errors.Is(err, ErrKeyRefused) {
		return reading{ttl: mdblistCacheTTL, outcome: fetchGone, err: err}
	}
	if errors.Is(err, ErrInvalidGrant) {
		return reading{ttl: s.failureTTL, outcome: fetchGone, err: err}
	}
	return reading{ttl: s.retryIn(err), outcome: fetchFailed, err: err}
}

// refreshDue reports whether a token is close enough to expiry to renew: within
// refreshMargin, or the last quarter of its lifetime when that is shorter.
func refreshDue(auth *profile.TraktAuth, now time.Time) bool {
	if auth.ExpiresAt == 0 {
		return false
	}
	margin := refreshMargin
	if auth.IssuedAt > 0 && auth.ExpiresAt > auth.IssuedAt {
		if q := time.Duration(auth.ExpiresAt-auth.IssuedAt) * time.Second / 4; q < margin {
			margin = q
		}
	}
	return time.Unix(auth.ExpiresAt, 0).Sub(now) <= margin
}

// freshAuth returns a link whose access token is good, refreshing it when it is
// near expiry or force is set.
func (s *Service) freshAuth(ctx context.Context, profileID string, auth *profile.TraktAuth, force bool) (*profile.TraktAuth, error) {
	if !force && !refreshDue(auth, s.now()) {
		return auth, nil
	}
	s.refreshing.Lock()
	defer s.refreshing.Unlock()
	// Another request, or another replica, may have refreshed while this one
	// waited, and the refresh token it holds is spent.
	stored, err := s.store.TraktAuth(profileID)
	if err != nil {
		return nil, err
	}
	if !stored.Linked() {
		return nil, ErrInvalidGrant
	}
	if stored.AccessToken != auth.AccessToken && !refreshDue(stored, s.now()) {
		return stored, nil
	}
	t, err := s.client.Refresh(ctx, stored.RefreshToken)
	if errors.Is(err, ErrInvalidGrant) {
		var newer *profile.TraktAuth
		serr := s.store.ChangeTraktAuth(profileID, func(now *profile.TraktAuth) (*profile.TraktAuth, bool) {
			newer = nil
			if !now.Linked() {
				return nil, false
			}
			if now.RefreshToken != stored.RefreshToken {
				newer = now
				return nil, false
			}
			return profile.TraktAuth{NeedsRelink: true}.WithDeviceOf(now), true
		})
		if serr != nil {
			s.log.ErrorContext(ctx, "Could not record that a Trakt link needs renewing",
				"id", logging.RequestID(ctx), "profile_id", profileID, "error", serr)
		}
		if newer != nil {
			return newer, nil
		}
		s.log.WarnContext(ctx, "Trakt refused a profile's refresh token, so the owner has to link Trakt again",
			"id", logging.RequestID(ctx), "profile_id", profileID)
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	next := &profile.TraktAuth{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, ExpiresAt: t.ExpiresAt(s.now()), IssuedAt: t.IssuedAt(s.now())}
	var kept *profile.TraktAuth
	replaced := false
	err = s.store.ChangeTraktAuth(profileID, func(now *profile.TraktAuth) (*profile.TraktAuth, bool) {
		kept = now
		// A refusal seen by another replica is of the token this pair replaces.
		replaced = now != nil && (now.NeedsRelink || now.RefreshToken == stored.RefreshToken && now.Linked())
		return next.WithDeviceOf(now), replaced
	})
	if err == nil && !replaced {
		s.log.InfoContext(ctx, "A profile's Trakt link was changed during a token refresh, so the newer one is kept",
			"id", logging.RequestID(ctx), "profile_id", profileID, "linked", kept.Linked())
		s.revokeUnused(ctx, profileID, next, kept)
		if !kept.Linked() {
			return nil, ErrInvalidGrant
		}
		return kept, nil
	}
	if err != nil {
		// The old refresh token is spent, so this pair is the only one left.
		s.log.ErrorContext(ctx, "Could not store a refreshed Trakt token; the owner may have to link Trakt again",
			"id", logging.RequestID(ctx), "profile_id", profileID, "error", err)
	} else {
		s.log.InfoContext(ctx, "Refreshed a profile's Trakt token",
			"id", logging.RequestID(ctx), "profile_id", profileID, "expires_at", time.Unix(next.ExpiresAt, 0).UTC())
	}
	return next, nil
}

// Status is what the configurator shows about a profile's Trakt link.
type Status struct {
	Available   bool `json:"available"`
	Linked      bool `json:"linked"`
	Pending     bool `json:"pending"`
	NeedsRelink bool `json:"needsRelink"`
}

// StatusOf reads a profile's link state.
func (s *Service) StatusOf(profileID string) (Status, error) {
	st := Status{Available: s.Available()}
	if s == nil || s.store == nil {
		return st, nil
	}
	auth, err := s.store.TraktAuth(profileID)
	if err != nil {
		return st, err
	}
	if auth != nil {
		st.Linked = auth.Linked()
		st.NeedsRelink = auth.NeedsRelink
		st.Pending = auth.DeviceCode != "" && s.now().Unix() < auth.DeviceExpiresAt
	}
	return st, nil
}

// LinkStart is what the owner needs to approve a device sign-in.
type LinkStart struct {
	UserCode        string `json:"userCode"`
	VerificationURL string `json:"verificationUrl"`
	ExpiresIn       int    `json:"expiresIn"`
	Interval        int    `json:"interval"`
}

// StartLink asks Trakt for a device code and keeps it on the profile. An
// existing link stays in place until the new one is approved.
func (s *Service) StartLink(ctx context.Context, profileID string) (LinkStart, error) {
	if _, err := s.store.TraktAuth(profileID); err != nil {
		return LinkStart{}, err
	}
	dc, err := s.client.StartDevice(ctx)
	if err != nil {
		return LinkStart{}, err
	}
	interval := dc.Interval
	if interval < int(minPollInterval/time.Second) {
		interval = int(minPollInterval / time.Second)
	}
	device := &profile.TraktAuth{
		DeviceCode:      dc.DeviceCode,
		DeviceExpiresAt: s.now().Add(time.Duration(dc.ExpiresIn) * time.Second).Unix(),
		DeviceInterval:  interval,
	}
	err = s.store.ChangeTraktAuth(profileID, func(now *profile.TraktAuth) (*profile.TraktAuth, bool) {
		if now == nil {
			return device, true
		}
		return now.WithDeviceOf(device), true
	})
	if err != nil {
		return LinkStart{}, err
	}
	s.mu.Lock()
	delete(s.lastPoll, profileID)
	s.mu.Unlock()
	return LinkStart{UserCode: dc.UserCode, VerificationURL: dc.VerificationURL, ExpiresIn: dc.ExpiresIn, Interval: interval}, nil
}

// Link states PollLink reports.
const (
	LinkNone    = "none"
	LinkPending = "pending"
	LinkLinked  = "linked"
	LinkExpired = "expired"
	LinkDenied  = "denied"
)

// PollLink checks once whether the owner approved the device code, at most
// once per Trakt's interval whatever the caller's pace.
func (s *Service) PollLink(ctx context.Context, profileID string) (string, error) {
	auth, err := s.store.TraktAuth(profileID)
	if err != nil {
		return "", err
	}
	if auth == nil || auth.DeviceCode == "" {
		return linkState(auth), nil
	}
	now := s.now()
	if now.Unix() >= auth.DeviceExpiresAt {
		return LinkExpired, s.clearDevice(profileID, auth)
	}
	interval := time.Duration(auth.DeviceInterval) * time.Second
	if interval < minPollInterval {
		interval = minPollInterval
	}
	s.mu.Lock()
	last, polled := s.lastPoll[profileID]
	if polled && now.Sub(last) < interval {
		s.mu.Unlock()
		return LinkPending, nil
	}
	s.lastPoll[profileID] = now
	s.mu.Unlock()

	result, t, err := s.client.PollDevice(ctx, auth.DeviceCode)
	if err != nil {
		return "", err
	}
	switch result {
	case PollLinked:
		next := &profile.TraktAuth{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, ExpiresAt: t.ExpiresAt(now), IssuedAt: t.IssuedAt(now)}
		var now *profile.TraktAuth
		wanted := false
		err := s.store.ChangeTraktAuth(profileID, func(stored *profile.TraktAuth) (*profile.TraktAuth, bool) {
			now = stored
			wanted = now != nil && now.DeviceCode == auth.DeviceCode
			return next, wanted
		})
		if err != nil {
			return "", err
		}
		if !wanted {
			s.log.InfoContext(ctx, "A Trakt link was approved after the profile stopped waiting for it, so it is not used",
				"id", logging.RequestID(ctx), "profile_id", profileID)
			s.revokeUnused(ctx, profileID, next, now)
			return linkState(now), nil
		}
		s.forgetPoll(profileID)
		s.Invalidate(profileID)
		s.log.InfoContext(ctx, "Linked a profile to Trakt",
			"id", logging.RequestID(ctx), "profile_id", profileID)
		return LinkLinked, nil
	case PollSlowDown:
		return LinkPending, s.changeDevice(profileID, auth.DeviceCode, &profile.TraktAuth{
			DeviceCode: auth.DeviceCode, DeviceExpiresAt: auth.DeviceExpiresAt, DeviceInterval: int(interval/time.Second) + 5,
		})
	case PollExpired:
		return LinkExpired, s.clearDevice(profileID, auth)
	case PollDenied:
		return LinkDenied, s.clearDevice(profileID, auth)
	}
	return LinkPending, nil
}

// linkState names what a stored link amounts to.
func linkState(auth *profile.TraktAuth) string {
	switch {
	case auth != nil && auth.DeviceCode != "":
		return LinkPending
	case auth.Linked():
		return LinkLinked
	}
	return LinkNone
}

// revokeUnused gives back a granted token that stored does not hold, best effort.
func (s *Service) revokeUnused(ctx context.Context, profileID string, granted, stored *profile.TraktAuth) {
	if stored != nil && stored.AccessToken == granted.AccessToken {
		return
	}
	if err := s.client.Revoke(ctx, granted.AccessToken); err != nil {
		s.log.WarnContext(ctx, "Could not revoke a Trakt token that was not needed",
			"id", logging.RequestID(ctx), "profile_id", profileID, "error", err)
	}
}

func (s *Service) forgetPoll(profileID string) {
	s.mu.Lock()
	delete(s.lastPoll, profileID)
	s.mu.Unlock()
}

func (s *Service) clearDevice(profileID string, auth *profile.TraktAuth) error {
	s.forgetPoll(profileID)
	return s.changeDevice(profileID, auth.DeviceCode, &profile.TraktAuth{})
}

// changeDevice moves the link being made under code on to device. A code
// started since is left alone.
func (s *Service) changeDevice(profileID, code string, device *profile.TraktAuth) error {
	return s.store.ChangeTraktAuth(profileID, func(now *profile.TraktAuth) (*profile.TraktAuth, bool) {
		if now == nil || now.DeviceCode != code {
			return nil, false
		}
		return now.WithDeviceOf(device), true
	})
}

// Unlink revokes the token at Trakt, best effort, and forgets the link.
func (s *Service) Unlink(ctx context.Context, profileID string) error {
	auth, err := s.store.TraktAuth(profileID)
	if err != nil {
		return err
	}
	if auth.Linked() {
		if err := s.client.Revoke(ctx, auth.AccessToken); err != nil {
			s.log.WarnContext(ctx, "Could not revoke a Trakt token while unlinking; forgetting it anyway",
				"id", logging.RequestID(ctx), "profile_id", profileID, "error", err)
		}
	}
	if err := s.store.SetTraktAuth(profileID, nil); err != nil {
		return err
	}
	s.forgetPoll(profileID)
	s.Invalidate(profileID)
	s.log.InfoContext(ctx, "Unlinked a profile from Trakt",
		"id", logging.RequestID(ctx), "profile_id", profileID)
	return nil
}
