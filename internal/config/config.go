package config

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"xrdb_rewrite/internal/quiethours"
)

// DefaultLogLevel is the verbosity used when neither XRDB_LOG_LEVEL nor a
// stored override is set. Exported so the admin revert path can fall back to
// the same value the loader would pick.
const DefaultLogLevel = "info"

// credential returns the first name that is set. v2 read several of these
// without the XRDB_ prefix.
func credential(names ...string) string {
	for _, name := range names {
		if v := strings.TrimSpace(os.Getenv(name)); v != "" {
			return v
		}
	}
	return ""
}

// CacheWarm describes the scheduled pre-render of an addon's catalogues, so a
// catalogue that is browsed often is served from cache rather than rendered on
// first sight. Each surface names its own addon; an empty URL warms nothing for
// that surface.
type CacheWarm struct {
	Enabled      bool
	PostersURL   string
	BackdropsURL string
	LogosURL     string
	// MaxItems caps how many titles are taken from one addon per surface.
	MaxItems int
	// Interval is how often the run repeats. The first run is at startup.
	Interval time.Duration
	// Profile is the profile id or alias the warm renders with; empty takes the
	// instance default profile.
	Profile string
	// Concurrency is how many warm renders run at once.
	Concurrency int
}

// cacheWarmFromEnv reads the warm schedule. Everything is off unless
// XRDB_CACHE_WARM_ENABLED says otherwise, so an instance nobody configured
// spends nothing on it.
// defaultWarmConcurrency is how many warm renders run at once when unset.
const defaultWarmConcurrency = 4

func cacheWarmFromEnv() CacheWarm {
	w := CacheWarm{
		Enabled:      envTruthy("XRDB_CACHE_WARM_ENABLED"),
		PostersURL:   os.Getenv("XRDB_CACHE_WARM_POSTERS_URL"),
		BackdropsURL: os.Getenv("XRDB_CACHE_WARM_BACKDROPS_URL"),
		LogosURL:     os.Getenv("XRDB_CACHE_WARM_LOGOS_URL"),
		MaxItems:     200,
		Interval:     24 * time.Hour,
		Profile:      strings.TrimSpace(os.Getenv("XRDB_CACHE_WARM_PROFILE")),
		Concurrency:  defaultWarmConcurrency,
	}
	if raw := os.Getenv("XRDB_CACHE_WARM_CONCURRENCY"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 1 {
			w.Concurrency = n
		}
	}
	if raw := os.Getenv("XRDB_CACHE_WARM_MAX_ITEMS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			w.MaxItems = n
		}
	}
	if raw := os.Getenv("XRDB_CACHE_WARM_INTERVAL_HOURS"); raw != "" {
		if h, err := strconv.ParseFloat(raw, 64); err == nil && h > 0 {
			w.Interval = time.Duration(h * float64(time.Hour))
		}
	}
	return w
}

// StatusPanel describes the panel XRDB keeps in a public Discord channel,
// naming the sources a render cannot currently reach. Off unless a webhook is
// configured, so an instance nobody set this up for posts nothing.
//
// The webhook URL is a credential: anyone holding it can post as the panel and
// rename it. It is never logged.
type StatusPanel struct {
	WebhookURL string
	// Interval is how often the state is recomputed. The panel is edited only
	// when that state differs from what was last posted.
	Interval time.Duration
	// StatePath holds the posted message id across restarts. Without it a
	// restart posts a second panel instead of editing the first.
	StatePath string
	// TrackerChannelID is linked in the footer for the question this panel
	// cannot answer about itself: whether XRDB is up at all.
	TrackerChannelID string
}

// Enabled reports whether the panel has somewhere to post.
func (s StatusPanel) Enabled() bool { return strings.TrimSpace(s.WebhookURL) != "" }

// statusPanelFromEnv reads the panel schedule. dataDir is where the message id
// is kept, alongside the database rather than in the working directory.
func statusPanelFromEnv(dataDir string) StatusPanel {
	p := StatusPanel{
		WebhookURL:       strings.TrimSpace(os.Getenv("XRDB_STATUS_WEBHOOK_URL")),
		Interval:         2 * time.Minute,
		StatePath:        os.Getenv("XRDB_STATUS_PANEL_STATE"),
		TrackerChannelID: strings.TrimSpace(os.Getenv("XRDB_STATUS_TRACKER_CHANNEL_ID")),
	}
	if raw := os.Getenv("XRDB_STATUS_PANEL_INTERVAL_SECONDS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			p.Interval = time.Duration(n) * time.Second
		}
	}
	if p.StatePath == "" {
		p.StatePath = filepath.Join(dataDir, "status-panel.json")
	}
	return p
}

func envTruthy(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// Surfaces returns the addon URL for each surface that has one.
func (w CacheWarm) Surfaces() map[string]string {
	out := make(map[string]string, 3)
	for surface, url := range map[string]string{
		"poster": w.PostersURL, "backdrop": w.BackdropsURL, "logo": w.LogosURL,
	} {
		if strings.TrimSpace(url) != "" {
			out[surface] = url
		}
	}
	return out
}

type Config struct {
	// CacheWarm pre-renders an addon's catalogues on a schedule.
	CacheWarm CacheWarm
	// QuietHours is the local-time window heavy background jobs start in.
	QuietHours quiethours.Window
	// QuietHoursRaw and QuietHoursErr hold a rejected XRDB_QUIET_HOURS for the startup warning.
	QuietHoursRaw string
	QuietHoursErr error
	// StatusPanel keeps a public panel naming the sources a render cannot reach.
	StatusPanel StatusPanel
	Address     string
	Version     string
	DBPath      string
	CacheDir    string
	CacheTTL    time.Duration
	// RPDBMaxSize caps the output size on the RPDB compatibility route. Stremio
	// caps a meta poster at 100KB, and a 4K one is ten times that, so the route
	// caps what the profile behind it asked for. Empty caps nothing.
	RPDBMaxSize string

	// NotFoundTTL is how long a render that produced no artwork is remembered,
	// so a burst over one title does not repeat the full provider sweep per
	// request. Zero disables it.
	NotFoundTTL time.Duration

	// DegradedCacheTTL caps how long a render that lost a badge to a failing
	// source is cached.
	DegradedCacheTTL time.Duration
	// HeldOutCacheTTL caps a render whose only missing badge was held back by
	// one of our own gates — a quota reserve or a pacing queue. Nothing failed,
	// so the render is stored and served normally, for less than the full TTL.
	HeldOutCacheTTL time.Duration
	// QueueHeldCacheTTL caps a render held back by one of our request queues.
	// A queue clears in seconds where the daily reserve stands for hours, so it
	// is held for much less than HeldOutCacheTTL.
	QueueHeldCacheTTL time.Duration
	RatingsCacheTTL   time.Duration
	// StreamAddonURL is a Stremio stream addon (Comet, Torrentio) asked which
	// release qualities a title has, so a quality badge stands for something
	// that exists rather than a label someone ticked. Defaults to a public
	// Comet instance so this holds on an instance nobody configured; "off"
	// disables the check and draws the picks as they are.
	// A URL carrying a debrid token narrows the answer to that account, so it
	// is treated as a secret and never logged past its host.
	StreamAddonURL string
	// StreamTimeout bounds the addon call itself. An addon that has to go and
	// scrape takes tens of seconds, so this is sized to let the answer arrive
	// and be remembered, not to a render waiting for it.
	StreamTimeout time.Duration
	// RenderTimingSample reports one render in n phase breakdowns at info, so a
	// live instance can be asked where its time goes without debug's volume.
	RenderTimingSample int
	// RatingsBackfillQueue bounds the titles waiting for a background fetch
	// after a pacing queue held them out of a render. 0 turns it off.
	RatingsBackfillQueue int
	// StreamBudget is how long a render waits for that call before drawing the
	// picked badges unverified. Sized to an addon answering from its own cache;
	// the call carries on without the render and warms the next one.
	StreamBudget time.Duration
	// StreamCacheTTL is how long a title's detected qualities stand. Availability
	// moves far more slowly than a render config changes.
	StreamCacheTTL  time.Duration
	CacheMaxEntries int   // hot tier entry cap
	CacheMaxBytes   int64 // hot tier byte cap
	// Disk tier caps. The disk tier is what a catalogue re-read hits, so a small
	// one means re-rendering titles that were rendered hours ago. 0 = default.
	CacheDiskMaxFiles int
	CacheDiskMaxBytes int64
	TMDBAPIKey        string
	TMDBReadToken     string
	MDBListAPIKey     string
	MediuxAPIKey      string
	OMDBAPIKey        string
	FanartAPIKey      string
	TraktClientID     string
	// TraktClientSecret and TraktRedirectURI belong to the same Trakt app as
	// TraktClientID and are used only to link an owner's Trakt account. Trakt
	// treats the secret as optional for device sign-in.
	TraktClientSecret string
	TraktRedirectURI  string
	SIMKLClientID     string
	SIMKLV2ClientID   string
	SIMKLV2Secret     string
	PMDBAPIKey        string
	IMDbDatasetDir    string // directory for cached IMDb dataset file; empty = disabled
	// IMDbTopRated enables the locally computed top-rated film ranking. It is
	// separate from IMDbDatasetDir because building it streams a second, much
	// larger dataset on each refresh.
	IMDbTopRated        bool
	TrendingWindow      string // TMDB trending period: day|week
	TrendingDepth       int    // how many trending titles earn the badge
	JikanURL            string // override Jikan API base URL; empty = a donated public instance
	AnimeMapURL         string // override anime ID mapping dataset URL; empty = default
	AnimeMapFallbackURL string // live anime mapping API base URL; "off" disables
	// AnimeMapSupplementURL is the secondary anime mapping dataset (nattadasu);
	// "" uses the built-in default, "off" disables it.
	AnimeMapSupplementURL string
	IMDbRefresh           time.Duration            // IMDb dataset rebuild interval while running
	Drain                 time.Duration            // not-ready period before shutdown
	AnimeMapRefresh       time.Duration            // anime mapping dataset refresh interval; 0 = default (7 days)
	ProviderTTLs          map[string]time.Duration // per-provider TTL overrides; key = provider name
	// SurfaceTTLs overrides the render TTL for one artwork surface. A surface
	// with no entry keeps the minimum across its rating sources.
	SurfaceTTLs map[string]time.Duration
	AdminKey    string // protects /api/admin/* routes
	// ConfigEncryptionKey encrypts owner-supplied provider credentials at rest.
	// Unset means the server will not accept them.
	ConfigEncryptionKey string
	APIKey              string // if set, required on all render routes
	RenderConcurrency   int    // max simultaneous renders; caps memory under bursts
	// RenderCapPerMinute bounds how many fresh renders one caller may ask for
	// each minute. Zero disables the cap.
	RenderCapPerMinute int
	// SharedProfileAliases names profiles several unrelated people use, which
	// are capped by address instead: a limit on the profile would hit a crowd.
	SharedProfileAliases []string

	// RenderQueueWait bounds how long a render waits for a slot before the
	// request is shed. Zero waits forever, which is what produced 144s renders.
	RenderQueueWait time.Duration
	// RenderQueueWaitBulk is the same bound for a caller sweeping the catalogue.
	// Nobody is watching a sweep, so it waits rather than being turned away, and
	// it stands aside while interactive requests are queued.
	RenderQueueWaitBulk time.Duration
	// RenderBulkConfigSharePercent is the most of the render budget one bulk
	// caller key may hold at a time. 100 turns the cap off.
	RenderBulkConfigSharePercent int
	// RenderQueueWaitHeavy is the total wait for a 4K poster or backdrop someone
	// is looking at; past RenderQueueWait it polls rather than holding the queue.
	RenderQueueWaitHeavy time.Duration
	// ArtFetchTimeout bounds the source-artwork HTTP fetch. A stalled fetch
	// otherwise holds a render slot doing nothing until it elapses, starving
	// the renders queued behind it.
	ArtFetchTimeout time.Duration
	// SourceArtCacheBytes caps the on-disk store of downloaded source images; 0 is off.
	SourceArtCacheBytes int64
	SourceArtCacheTTL   time.Duration
	MemoryLimitBytes    int64  // soft heap limit (debug.SetMemoryLimit); 0 = unset
	LogLevel            string // debug|info|warn|error (default info)
	// TrustedProxies is a comma-separated list of CIDRs or addresses whose
	// X-Forwarded-* and CF-Connecting-IP headers may be believed. Empty means
	// loopback plus the private ranges, which covers the usual reverse-proxy
	// topology without letting a public client claim someone else's address.
	TrustedProxies string
	// TrustProxyHeaders believes forwarded headers from any peer. Needed when
	// the proxy address is not predictable, and opt-in because it makes the
	// client address spoofable.
	TrustProxyHeaders bool
	// AIOMAllowPrivate lets the AIOMetadata install proxy reach private and
	// loopback addresses, for an AIOMetadata container on the same network.
	AIOMAllowPrivate bool
	// FolderWriter writes rendered artwork into the media library. Off by
	// default and deliberately so: it is the only feature that modifies a
	// user's files, and leaving it off keeps that guarantee intact.
	FolderWriter bool
	// RecordScoreMovement appends a sample every time an expired rating is
	// replaced, to derive the cache's age multipliers from how far scores
	// actually move. Off by default: the file answers a question about this
	// project rather than about anyone's instance, and it never leaves the disk
	// it is written on, so a self-hosted instance would carry the cost of it and
	// none of the use.
	RecordScoreMovement bool
	// LibraryRoots are the directories the folder writer walks.
	LibraryRoots []string
	// FolderWriterSurfaces limits which artwork is written; empty means poster
	// and backdrop.
	FolderWriterSurfaces []string
	// FolderWriterProfile is the profile id or alias whose look library
	// artwork takes; empty uses the defaults.
	FolderWriterProfile string
	// DefaultProfile is the profile id or alias a request with no config of its
	// own resolves to; empty serves the stock defaults. An explicit config in
	// the URL still wins. The profile is capped by address rather than as a
	// profile, the way a shared alias is.
	DefaultProfile string
	// FolderWriterOverwrite replaces artwork already present. Off by default so
	// a curated poster is not silently replaced.
	FolderWriterOverwrite bool
	// FolderWriterPace is the delay between titles, so a first pass over a
	// large library does not saturate the rating sources.
	FolderWriterPace time.Duration
	// FolderWriterInterval re-runs the pass on a schedule; 0 disables it.
	FolderWriterInterval time.Duration
}

// TTLProviders lists the providers whose cache TTL can be tuned, and is the
// whole of that set: XRDB_TTL_ naming anything else is read by nothing.
// Exported so the admin API offers the same set the loader knows about.
var TTLProviders = []string{
	"tmdb", "mdblist", "omdb", "fanart",
	"trakt", "simkl", "mal", "anilist", "kitsu", "imdb_local",
	"allocine", "filmweb", "pmdb",
}

// ProviderTTLEnvVar returns the environment variable that overrides a provider's
// cache TTL, e.g. "tmdb" -> "XRDB_TTL_TMDB", "imdb_local" -> "XRDB_TTL_IMDBLOCAL".
func ProviderTTLEnvVar(name string) string {
	return "XRDB_TTL_" + strings.ToUpper(strings.ReplaceAll(name, "_", ""))
}

// TTLSurfaces lists the artwork surfaces whose cache TTL can be set on its own.
// The names are the ones a render URL uses.
var TTLSurfaces = []string{"poster", "backdrop", "thumbnail", "logo"}

// SurfaceTTLEnvVar returns the environment variable that sets one surface's
// cache TTL, e.g. "thumbnail" -> "XRDB_TTL_SURFACE_THUMBNAIL". Prefixed apart
// from the provider variables so a surface name can never be read as a provider
// or the other way about.
func SurfaceTTLEnvVar(name string) string {
	return "XRDB_TTL_SURFACE_" + strings.ToUpper(name)
}

// loadSurfaceTTLs reads the per-surface overrides. Only a surface someone set
// appears: an absent one leaves the render on the minimum across its rating
// sources, which is what every render did before this existed.
func loadSurfaceTTLs() map[string]time.Duration {
	out := map[string]time.Duration{}
	for _, name := range TTLSurfaces {
		raw := os.Getenv(SurfaceTTLEnvVar(name))
		if raw == "" {
			continue
		}
		if h, err := strconv.ParseFloat(raw, 64); err == nil && h > 0 {
			out[name] = time.Duration(h * float64(time.Hour))
		}
	}
	return out
}

// ProviderEnvTTL returns a provider's TTL from its environment variable, or
// defaultTTL when unset or invalid. This is the value a runtime override reverts
// to when cleared, so it must match what the loader would pick.
func ProviderEnvTTL(name string, defaultTTL time.Duration) time.Duration {
	if raw := os.Getenv(ProviderTTLEnvVar(name)); raw != "" {
		if h, err := strconv.ParseFloat(raw, 64); err == nil && h > 0 {
			return time.Duration(h * float64(time.Hour))
		}
	}
	return defaultTTL
}

// loadProviderTTLs builds the per-provider TTL map. A provider in TTLProviders
// takes XRDB_TTL_<PROVIDER> in hours as a float, e.g. XRDB_TTL_MDBLIST=4. The
// rest inherit defaultTTL.
func loadProviderTTLs(defaultTTL time.Duration) map[string]time.Duration {
	ttls := make(map[string]time.Duration, len(TTLProviders))
	for _, name := range TTLProviders {
		ttls[name] = ProviderEnvTTL(name, defaultTTL)
	}
	return ttls
}

// UnknownTTLEnvVars reports XRDB_TTL_ variables in the environment that nothing
// reads: a provider outside TTLProviders, a surface outside TTLSurfaces, or a
// misspelling of either. The set a user might type is unbounded, so the check
// runs against what is actually set rather than against a list of likely errors.
func UnknownTTLEnvVars() []string {
	known := make(map[string]bool, len(TTLProviders)+len(TTLSurfaces))
	for _, name := range TTLProviders {
		known[ProviderTTLEnvVar(name)] = true
	}
	for _, name := range TTLSurfaces {
		known[SurfaceTTLEnvVar(name)] = true
	}
	var out []string
	for _, kv := range os.Environ() {
		name, _, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(name, "XRDB_TTL_") || known[name] {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// buildVersion is stamped into the binary at link time (-X). Empty for a plain
// `go build`, which is what makes the environment fallback below useful.
var buildVersion string

// resolveVersion reports the build this binary came from.
//
// The stamped value wins over the environment because it travels with the
// binary and nothing downstream can desynchronise it. An environment variable
// can: a container runtime that recreates a container on a new image while
// carrying the previous container's environment forward will pin the old value
// indefinitely, leaving a current build reporting a stale version.
func resolveVersion() string {
	if buildVersion != "" {
		return buildVersion
	}
	if v := os.Getenv("XRDB_VERSION"); v != "" {
		return v
	}
	return "dev"
}

// DefaultStreamAddonURL is asked which qualities a title is available in when
// no addon is configured. It is a public Comet instance: Comet aggregates
// Torrentio and its own sources, and the check drops a badge it cannot find, so
// a thinner source does not just miss detail, it removes badges that are true.
const DefaultStreamAddonURL = "https://comet.stremio.ru"

// streamAddonURL resolves the addon to ask. Unset takes the default so the
// check holds on an instance nobody configured; "off" turns it off for an
// operator who would rather not call out at all.
func streamAddonURL() string {
	raw := strings.TrimSpace(os.Getenv("XRDB_STREAM_ADDON_URL"))
	switch strings.ToLower(raw) {
	case "":
		return DefaultStreamAddonURL
	case "off", "none", "disabled", "false":
		return ""
	}
	return raw
}

// defaultRatingsBackfillQueue is the backfill queue bound when unset.
const defaultRatingsBackfillQueue = 256

// ratingsBackfillQueueFromEnv reads XRDB_RATINGS_BACKFILL_QUEUE. 0 turns the
// backfill off; a negative or unreadable value keeps the default.
func ratingsBackfillQueueFromEnv() int {
	raw := strings.TrimSpace(os.Getenv("XRDB_RATINGS_BACKFILL_QUEUE"))
	if raw == "" {
		return defaultRatingsBackfillQueue
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return defaultRatingsBackfillQueue
	}
	return n
}

func Load() Config {
	trendingDepth := 100
	if raw := os.Getenv("XRDB_TRENDING_DEPTH"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			trendingDepth = n
		}
	}
	addr := os.Getenv("XRDB_ADDR")
	if addr == "" {
		addr = ":8787"
	}
	version := resolveVersion()
	logLevel := os.Getenv("XRDB_LOG_LEVEL")
	if logLevel == "" {
		logLevel = DefaultLogLevel
	}
	dbPath := os.Getenv("XRDB_DB")
	if dbPath == "" {
		dbPath = "xrdb.db"
	}
	cacheDir := os.Getenv("XRDB_CACHE_DIR")
	if cacheDir == "" {
		cacheDir = "xrdb-cache"
	}
	cacheTTL := 72 * time.Hour
	if raw := os.Getenv("XRDB_CACHE_TTL_HOURS"); raw != "" {
		if d, err := time.ParseDuration(raw + "h"); err == nil && d > 0 {
			cacheTTL = d
		}
	}
	// A render missing a badge because its source errored is held only briefly,
	// so it re-renders soon after the source recovers instead of carrying the
	// gap for the full cache TTL. Zero falls back to the normal TTL.
	degradedCacheTTL := 20 * time.Minute
	if raw := os.Getenv("XRDB_DEGRADED_CACHE_TTL_MINUTES"); raw != "" {
		if d, err := time.ParseDuration(raw + "m"); err == nil && d >= 0 {
			degradedCacheTTL = d
		}
	}
	if degradedCacheTTL > cacheTTL {
		degradedCacheTTL = cacheTTL
	}
	// A render that lost a badge to our own pacing is complete apart from a
	// piece nobody asked for, so it is cached rather than recomputed on every
	// request. Shorter than the full TTL: the gate it hit usually clears well
	// inside the window.
	heldOutCacheTTL := 3 * time.Hour
	if raw := os.Getenv("XRDB_HELD_OUT_CACHE_TTL_HOURS"); raw != "" {
		if d, err := time.ParseDuration(raw + "h"); err == nil && d >= 0 {
			heldOutCacheTTL = d
		}
	}
	if heldOutCacheTTL > cacheTTL {
		heldOutCacheTTL = cacheTTL
	}
	// A pacing or budget queue clears in seconds, so a render it held back is
	// worth keeping only long enough to spare the repeat work.
	queueHeldCacheTTL := 15 * time.Minute
	if raw := os.Getenv("XRDB_QUEUE_HELD_CACHE_TTL_MINUTES"); raw != "" {
		if d, err := time.ParseDuration(raw + "m"); err == nil && d >= 0 {
			queueHeldCacheTTL = d
		}
	}
	if queueHeldCacheTTL > cacheTTL {
		queueHeldCacheTTL = cacheTTL
	}
	rpdbMaxSize := "small"
	if raw := os.Getenv("XRDB_RPDB_MAX_SIZE"); raw != "" {
		rpdbMaxSize = strings.ToLower(strings.TrimSpace(raw))
	}
	// Short by design: it collapses a burst without outliving the outage behind
	// it, so artwork appearing upstream is still picked up within the minute.
	notFoundTTL := 60 * time.Second
	if raw := os.Getenv("XRDB_NOT_FOUND_TTL_SECONDS"); raw != "" {
		if d, err := time.ParseDuration(raw + "s"); err == nil && d >= 0 {
			notFoundTTL = d
		}
	}
	// A title's available qualities move slowly, so they are held far longer
	// than a rating and well past the render that first asked for them.
	streamCacheTTL := 24 * time.Hour
	if raw := os.Getenv("XRDB_STREAM_CACHE_TTL_HOURS"); raw != "" {
		if d, err := time.ParseDuration(raw + "h"); err == nil && d >= 0 {
			streamCacheTTL = d
		}
	}
	// The addon answers alongside the rating sources, so this bounds the wait
	// rather than adding to it. Past this the render goes out without the row.
	streamTimeout := 30 * time.Second
	if raw := os.Getenv("XRDB_STREAM_TIMEOUT_MS"); raw != "" {
		if d, err := time.ParseDuration(raw + "ms"); err == nil && d > 0 {
			streamTimeout = d
		}
	}
	// One render in n reports its phase breakdown at info. Zero or one leaves it
	// at debug, where a live instance never sees it.
	renderTimingSample := 0
	if raw := os.Getenv("XRDB_RENDER_TIMING_SAMPLE"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			renderTimingSample = n
		}
	}

	ratingsBackfillQueue := ratingsBackfillQueueFromEnv()

	streamBudget := 300 * time.Millisecond
	if raw := os.Getenv("XRDB_STREAM_BUDGET_MS"); raw != "" {
		if d, err := time.ParseDuration(raw + "ms"); err == nil && d > 0 {
			streamBudget = d
		}
	}
	// A budget at or above the call's own timeout is the behaviour this split
	// exists to remove: the render would wait out the whole call again.
	if streamBudget >= streamTimeout {
		streamBudget = streamTimeout / 10
	}

	// Ratings are per title, so they outlive any one render config, and they
	// barely move day to day. A day's term keeps the paced sources off the render
	// path for titles already seen. Zero disables the cache. The stored shape is
	// versioned, so a MediaMeta change still invalidates regardless of term.
	ratingsCacheTTL := 24 * time.Hour
	if raw := os.Getenv("XRDB_RATINGS_CACHE_TTL_HOURS"); raw != "" {
		if d, err := time.ParseDuration(raw + "h"); err == nil && d >= 0 {
			ratingsCacheTTL = d
		}
	}
	cacheMaxEntries := 300
	if raw := os.Getenv("XRDB_CACHE_MAX_ENTRIES"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			cacheMaxEntries = n
		}
	}
	var cacheDiskMaxFiles int
	if raw := os.Getenv("XRDB_CACHE_DISK_MAX_FILES"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			cacheDiskMaxFiles = n
		}
	}
	var cacheDiskMaxBytes int64
	if raw := os.Getenv("XRDB_CACHE_DISK_MAX_MB"); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 && n <= math.MaxInt64>>20 {
			cacheDiskMaxBytes = n << 20
		}
	}
	var cacheMaxBytes int64 = 256 << 20
	if raw := os.Getenv("XRDB_CACHE_MAX_MB"); raw != "" {
		// Bound before shifting: values above MaxInt64>>20 MiB would overflow
		// the byte conversion and wrap the cap negative.
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 && n <= math.MaxInt64>>20 {
			cacheMaxBytes = n << 20
		}
	}
	// Cap concurrent renders so a burst of catalogue requests can't spawn
	// unbounded image composites and exhaust memory. Scales with CPUs; override
	// with XRDB_RENDER_CONCURRENCY.
	renderConcurrency := 2 * runtime.NumCPU()
	if renderConcurrency < 4 {
		renderConcurrency = 4
	}
	if raw := os.Getenv("XRDB_RENDER_CONCURRENCY"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			renderConcurrency = n
		}
	}
	// How long a render may sit waiting for a slot before it is turned away. A
	// burst that outruns throughput otherwise queues without bound, and the queue
	// is what turns a short burst into minutes of latency for everyone behind it.
	// 0 restores the old unbounded wait.
	// A crawler walking a catalogue arrives faster than the renderer can serve,
	// and the queue it builds is paid for by everyone behind it. 30 clears the
	// busiest real user measured, so the cap lands on the crawl rather than on
	// somebody scrolling a large library.
	//
	// Off by default. On a self-hosted instance the owner is the only caller, so
	// a cap protects them from themselves — it turned a large library into 429s
	// for the person who owns the box. A shared instance sets this in its own
	// environment.
	renderCapPerMinute := 0
	if raw := os.Getenv("XRDB_RENDER_CAP_PER_MINUTE"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			renderCapPerMinute = n
		}
	}
	sharedProfileAliases := []string{"aios", "cimofam"}
	if raw := os.Getenv("XRDB_SHARED_PROFILE_ALIASES"); raw != "" {
		sharedProfileAliases = nil
		for _, a := range strings.Split(raw, ",") {
			if a = strings.ToLower(strings.TrimSpace(a)); a != "" {
				sharedProfileAliases = append(sharedProfileAliases, a)
			}
		}
	}
	// A sweep has nobody waiting on it, so it is made to wait rather than shed.
	renderQueueWaitBulk := 60 * time.Second
	if raw := os.Getenv("XRDB_RENDER_QUEUE_WAIT_BULK_SECONDS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			renderQueueWaitBulk = time.Duration(n) * time.Second
		}
	}

	renderBulkConfigSharePercent := 25
	if raw := os.Getenv("XRDB_RENDER_BULK_CONFIG_SHARE_PERCENT"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 1 && n <= 100 {
			renderBulkConfigSharePercent = n
		}
	}

	renderQueueWait := 8 * time.Second
	if raw := os.Getenv("XRDB_RENDER_QUEUE_WAIT_SECONDS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			renderQueueWait = time.Duration(n) * time.Second
		}
	}
	// Clients have been seen waiting 18s for a render; a 4K one takes up to 4s.
	renderQueueWaitHeavy := 14 * time.Second
	if raw := os.Getenv("XRDB_RENDER_QUEUE_WAIT_HEAVY_SECONDS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			renderQueueWaitHeavy = time.Duration(n) * time.Second
		}
	}
	// Bounds the source-artwork fetch. A normal fetch runs around a second, so
	// this is generous while still failing fast: a stalled fetch that ran the
	// old 15s default held a render slot idle, which deepened the queue for
	// every render behind it under load.
	artFetchTimeout := 5 * time.Second
	if raw := os.Getenv("XRDB_ART_FETCH_TIMEOUT_SECONDS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			artFetchTimeout = time.Duration(n) * time.Second
		}
	}
	var sourceArtCacheBytes int64
	if raw := os.Getenv("XRDB_SOURCE_ART_CACHE_MB"); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 && n <= math.MaxInt64>>20 {
			sourceArtCacheBytes = n << 20
		}
	}
	sourceArtCacheTTL := 168 * time.Hour
	if raw := os.Getenv("XRDB_SOURCE_ART_CACHE_TTL"); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d > 0 {
			sourceArtCacheTTL = d
		}
	}
	// Optional soft heap limit so the Go runtime GCs harder before the container
	// cgroup cap triggers a kernel OOM-kill. Set to roughly the container limit.
	var memoryLimitBytes int64
	if raw := os.Getenv("XRDB_MEMORY_LIMIT_MB"); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 && n <= math.MaxInt64>>20 {
			memoryLimitBytes = n << 20
		}
	}
	var animeMapRefresh time.Duration
	if raw := os.Getenv("XRDB_ANIME_MAP_REFRESH_HOURS"); raw != "" {
		if h, err := strconv.ParseFloat(raw, 64); err == nil && h > 0 {
			animeMapRefresh = time.Duration(h * float64(time.Hour))
		}
	}
	// Matches the ratings file's daily age check. Zero turns the background
	// rebuild off and leaves the index as it was at startup.
	imdbRefresh := 24 * time.Hour
	if raw := os.Getenv("XRDB_IMDB_REFRESH_HOURS"); raw != "" {
		if h, err := strconv.ParseFloat(raw, 64); err == nil && h >= 0 {
			imdbRefresh = time.Duration(h * float64(time.Hour))
		}
	}
	// How long a stopping process reports not-ready while still serving, so a
	// load balancer stops sending it requests before it closes its listener.
	var drain time.Duration
	if raw := os.Getenv("XRDB_DRAIN_SECONDS"); raw != "" {
		if sec, err := strconv.ParseFloat(raw, 64); err == nil && sec > 0 {
			drain = time.Duration(sec * float64(time.Second))
		}
	}
	quietRaw := os.Getenv("XRDB_QUIET_HOURS")
	quietHours, quietErr := quiethours.Parse(quietRaw)
	return Config{
		QuietHours:            quietHours,
		QuietHoursRaw:         quietRaw,
		QuietHoursErr:         quietErr,
		Drain:                 drain,
		CacheWarm:             cacheWarmFromEnv(),
		StatusPanel:           statusPanelFromEnv(filepath.Dir(dbPath)),
		Address:               addr,
		Version:               version,
		DBPath:                dbPath,
		CacheDir:              cacheDir,
		RatingsCacheTTL:       ratingsCacheTTL,
		StreamAddonURL:        streamAddonURL(),
		StreamTimeout:         streamTimeout,
		StreamBudget:          streamBudget,
		RenderTimingSample:    renderTimingSample,
		RatingsBackfillQueue:  ratingsBackfillQueue,
		StreamCacheTTL:        streamCacheTTL,
		CacheTTL:              cacheTTL,
		DegradedCacheTTL:      degradedCacheTTL,
		HeldOutCacheTTL:       heldOutCacheTTL,
		QueueHeldCacheTTL:     queueHeldCacheTTL,
		NotFoundTTL:           notFoundTTL,
		RPDBMaxSize:           rpdbMaxSize,
		CacheMaxEntries:       cacheMaxEntries,
		CacheDiskMaxFiles:     cacheDiskMaxFiles,
		CacheDiskMaxBytes:     cacheDiskMaxBytes,
		CacheMaxBytes:         cacheMaxBytes,
		TMDBAPIKey:            credential("XRDB_TMDB_API_KEY", "TMDB_API_KEY"),
		TMDBReadToken:         credential("XRDB_TMDB_READ_TOKEN", "TMDB_READ_TOKEN"),
		MDBListAPIKey:         credential("XRDB_MDBLIST_API_KEY", "MDBLIST_API_KEY"),
		MediuxAPIKey:          credential("XRDB_MEDIUX_API_KEY", "MEDIUX_API_KEY"),
		OMDBAPIKey:            credential("XRDB_OMDB_API_KEY", "OMDB_API_KEY", "OMDB_KEY"),
		FanartAPIKey:          credential("XRDB_FANART_API_KEY", "FANART_API_KEY"),
		TraktClientID:         credential("XRDB_TRAKT_CLIENT_ID", "TRAKT_CLIENT_ID"),
		TraktClientSecret:     credential("XRDB_TRAKT_CLIENT_SECRET"),
		TraktRedirectURI:      strings.TrimSpace(os.Getenv("XRDB_TRAKT_REDIRECT_URI")),
		SIMKLClientID:         credential("XRDB_SIMKL_CLIENT_ID", "SIMKL_CLIENT_ID"),
		SIMKLV2ClientID:       credential("XRDB_SIMKL_V2_CLIENT_ID"),
		SIMKLV2Secret:         credential("XRDB_SIMKL_V2_CLIENT_SECRET"),
		PMDBAPIKey:            credential("XRDB_PMDB_API_KEY"),
		IMDbDatasetDir:        os.Getenv("XRDB_IMDB_DATASET_DIR"),
		IMDbTopRated:          boolEnv("XRDB_IMDB_TOP_RATED"),
		TrendingWindow:        os.Getenv("XRDB_TRENDING_WINDOW"),
		TrendingDepth:         trendingDepth,
		JikanURL:              os.Getenv("XRDB_JIKAN_URL"),
		AnimeMapURL:           os.Getenv("XRDB_ANIME_MAP_URL"),
		AnimeMapFallbackURL:   os.Getenv("XRDB_ANIME_MAP_FALLBACK_URL"),
		AnimeMapSupplementURL: os.Getenv("XRDB_ANIME_MAP_SUPPLEMENT_URL"),
		AnimeMapRefresh:       animeMapRefresh,
		IMDbRefresh:           imdbRefresh,
		ProviderTTLs:          loadProviderTTLs(cacheTTL),
		SurfaceTTLs:           loadSurfaceTTLs(),
		AdminKey:              os.Getenv("XRDB_ADMIN_KEY"),
		APIKey:                os.Getenv("XRDB_API_KEY"),
		ConfigEncryptionKey:   os.Getenv("XRDB_CONFIG_ENCRYPTION_KEY"),
		RenderConcurrency:     renderConcurrency,
		RenderQueueWait:       renderQueueWait,
		RenderQueueWaitBulk:   renderQueueWaitBulk,

		RenderBulkConfigSharePercent: renderBulkConfigSharePercent,

		RenderQueueWaitHeavy:  renderQueueWaitHeavy,
		RenderCapPerMinute:    renderCapPerMinute,
		SharedProfileAliases:  sharedProfileAliases,
		ArtFetchTimeout:       artFetchTimeout,
		SourceArtCacheBytes:   sourceArtCacheBytes,
		SourceArtCacheTTL:     sourceArtCacheTTL,
		MemoryLimitBytes:      memoryLimitBytes,
		LogLevel:              logLevel,
		TrustedProxies:        os.Getenv("XRDB_TRUSTED_PROXIES"),
		TrustProxyHeaders:     boolEnv("XRDB_TRUST_PROXY_HEADERS"),
		AIOMAllowPrivate:      boolEnv("XRDB_AIOM_ALLOW_PRIVATE"),
		FolderWriter:          boolEnv("XRDB_FOLDER_WRITER"),
		RecordScoreMovement:   boolEnv("XRDB_RECORD_SCORE_MOVEMENT"),
		LibraryRoots:          listEnv("XRDB_LIBRARY_ROOTS"),
		FolderWriterSurfaces:  listEnv("XRDB_FOLDER_WRITER_SURFACES"),
		FolderWriterProfile:   os.Getenv("XRDB_FOLDER_WRITER_PROFILE"),
		DefaultProfile:        strings.TrimSpace(os.Getenv("XRDB_DEFAULT_PROFILE")),
		FolderWriterOverwrite: boolEnv("XRDB_FOLDER_WRITER_OVERWRITE"),
		FolderWriterPace:      durationEnv("XRDB_FOLDER_WRITER_PACE_MS", time.Millisecond, 250*time.Millisecond),
		FolderWriterInterval:  durationEnv("XRDB_FOLDER_WRITER_INTERVAL_H", time.Hour, 0),
	}
}

// boolEnv reads a boolean environment variable, accepting the spellings people
// actually write in a compose file. Anything unrecognised is false.
func boolEnv(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// listEnv reads a comma-separated environment variable into a trimmed slice.
func listEnv(name string) []string {
	var out []string
	for _, part := range strings.Split(os.Getenv(name), ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// durationEnv reads a numeric environment variable in the given unit. An unset
// or unparseable value takes the fallback, so a typo does not turn a paced
// scan into an unpaced one.
func durationEnv(name string, unit time.Duration, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || n < 0 {
		return fallback
	}
	return time.Duration(n * float64(unit))
}
