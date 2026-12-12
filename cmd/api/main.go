package main

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	// The runtime image is Alpine, which ships no zoneinfo database. Without it
	// TZ resolves to nothing and every timestamp falls back to UTC, an hour off
	// the host through summer. Embedding the database costs ~450KB and survives
	// a change of base image, which installing a package does not.
	_ "time/tzdata"

	"xrdb_rewrite/internal/cache"
	"xrdb_rewrite/internal/compose"
	"xrdb_rewrite/internal/config"
	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/profile"
	"xrdb_rewrite/internal/provider"
	"xrdb_rewrite/internal/provider/animemap"
	"xrdb_rewrite/internal/server"
	"xrdb_rewrite/internal/settings"
	"xrdb_rewrite/internal/ui"
)

// applySettingsOverrides reads persisted API keys from the settings store and
// overlays them onto cfg, so keys saved via the UI take effect on (re)start.
func applySettingsOverrides(cfg *config.Config, s *settings.Store) {
	type mapping struct {
		key  string
		dest *string
	}
	mappings := []mapping{
		{"tmdb_read_token", &cfg.TMDBReadToken},
		{"tmdb_api_key", &cfg.TMDBAPIKey},
		{"mdblist_api_key", &cfg.MDBListAPIKey},
		{"omdb_api_key", &cfg.OMDBAPIKey},
		{"fanart_api_key", &cfg.FanartAPIKey},
		{"trakt_client_id", &cfg.TraktClientID},
		{"simkl_client_id", &cfg.SIMKLClientID},
		{"pmdb_api_key", &cfg.PMDBAPIKey},
	}
	for _, m := range mappings {
		if v, err := s.Get(m.key); err == nil && v != "" {
			*m.dest = v
		}
	}
	// A level chosen through the admin API outlives the restart that would
	// otherwise drop it back to XRDB_LOG_LEVEL. Reject a stored value that no
	// longer parses rather than starting up quieter than the operator expects.
	if v, err := s.Get(settings.LogLevelKey); err == nil && v != "" {
		if logging.SetLevel(v) {
			cfg.LogLevel = v
		} else {
			slog.Warn("Ignored an unrecognised stored log level", "stored", v, "level", logging.LevelName())
		}
	}
	// A memory limit chosen through the admin API likewise wins over the env var
	// on restart. Stored as whole MiB; 0 means the operator turned the limit off.
	if v, err := s.Get(settings.MemoryLimitKey); err == nil && v != "" {
		if mb, perr := strconv.ParseInt(v, 10, 64); perr == nil && mb >= 0 && mb <= math.MaxInt64>>20 {
			cfg.MemoryLimitBytes = mb << 20
		} else {
			slog.Warn("Ignored an unparseable stored memory limit", "stored", v)
		}
	}
	// Per-provider TTLs chosen through the admin API win over the env defaults on
	// restart. Stored as hours under "ttl_<provider>".
	for name := range cfg.ProviderTTLs {
		v, err := s.Get(settings.TTLKey(name))
		if err != nil || v == "" {
			continue
		}
		if h, perr := strconv.ParseFloat(v, 64); perr == nil && h >= 0 {
			cfg.ProviderTTLs[name] = time.Duration(h * float64(time.Hour))
		} else {
			slog.Warn("Ignored an unparseable stored provider TTL", "provider", name, "stored", v)
		}
	}
}

func main() {
	cfg := config.Load()

	logger := logging.New(cfg.LogLevel)
	slog.SetDefault(logger)

	if cfg.DBPath == "" {
		logger.Error("Database path is empty; set XRDB_DB")
		os.Exit(1)
	}

	store, err := profile.Open(cfg.DBPath)
	if err != nil {
		logger.Error("Failed to open the profile store", "error", err)
		os.Exit(1)
	}
	defer func() { _ = store.Close() }()
	// Owner-supplied provider credentials are encrypted at rest. Without a key
	// the store refuses to hold them rather than writing them in the clear.
	if err := store.SetEncryptionKey(cfg.ConfigEncryptionKey); err != nil {
		logger.Error("Failed to install the config encryption key", "error", err)
		os.Exit(1)
	}
	if !store.CanStoreSecrets() {
		logger.Warn("No XRDB_CONFIG_ENCRYPTION_KEY is set, so profiles cannot store their own provider API keys",
			"effect", "requests to save a key are refused; every render uses the server's keys")
	}
	if os.Getenv("XRDB_RENDER_QUEUE_WAIT_BURST_SECONDS") != "" {
		logger.Warn("XRDB_RENDER_QUEUE_WAIT_BURST_SECONDS is set but no longer read",
			"effect", "an over-cap caller waits the ordinary XRDB_RENDER_QUEUE_WAIT_SECONDS")
	}
	if unknown := config.UnknownTTLEnvVars(); len(unknown) > 0 {
		logger.Warn("A TTL variable is set that nothing reads",
			"variables", strings.Join(unknown, ", "),
			"tunable_providers", strings.Join(config.TTLProviders, ", "),
			"tunable_surfaces", strings.Join(config.TTLSurfaces, ", "),
			"effect", "the cache TTL it names keeps its default")
	}

	settingsStore, err := settings.Open(cfg.DBPath + ".settings")
	if err != nil {
		logger.Warn("Could not open the settings store", "error", err)
	}
	if settingsStore != nil {
		defer func() { _ = settingsStore.Close() }()
		// Overlay settings-store keys on top of env vars so UI-configured keys
		// take precedence without requiring an env change.
		applySettingsOverrides(&cfg, settingsStore)
	}

	// Apply the effective memory limit after the settings overlay, so a value
	// saved through the admin API wins over XRDB_MEMORY_LIMIT_MB. Keeping the Go
	// heap under the container cap makes GC run before a kernel OOM-kill;
	// GOMEMLIMIT is also honoured natively.
	if cfg.MemoryLimitBytes > 0 {
		debug.SetMemoryLimit(cfg.MemoryLimitBytes)
	}

	provider.LogMinIntervalOverrides(logger)
	provider.LogProxyOverrides(logger)

	reg := provider.NewRegistry()
	// Register every keyed provider unconditionally, even without a key at boot.
	// Each stays dormant until it has a credential (the render path skips a
	// provider whose HasCredentials is false), so a key added through the admin
	// UI activates its provider live without a restart or re-registration.
	tmdbClient := provider.NewTMDB(cfg.TMDBAPIKey, cfg.TMDBReadToken)
	reg.Register(tmdbClient)
	reg.Register(provider.NewMDBList(cfg.MDBListAPIKey))
	reg.Register(provider.NewOMDB(cfg.OMDBAPIKey))
	reg.Register(provider.NewCustomRating())
	reg.Register(provider.NewFanart(cfg.FanartAPIKey))
	reg.Register(provider.NewTrakt(cfg.TraktClientID))
	// SIMKL asks every request to carry the application name, its version and a
	// user agent alongside the client id.
	provider.SetAppVersion(cfg.Version)
	reg.Register(provider.NewSIMKL(cfg.SIMKLClientID))
	reg.Register(provider.NewMediUX(cfg.MediuxAPIKey))
	reg.Register(provider.NewPMDB(cfg.PMDBAPIKey, tmdbClient))
	// IMDb local dataset — enabled when XRDB_IMDB_DATASET_DIR is set.
	var imdbRefresher *provider.IMDbDataset
	if cfg.IMDbDatasetDir != "" {
		imdbDataset := provider.NewIMDbDataset(cfg.IMDbDatasetDir)
		if cfg.IMDbTopRated {
			imdbDataset.EnableTopRated()
		}
		reg.Register(imdbDataset)
		imdbRefresher = imdbDataset
	}
	// Anime providers — public APIs, no key required. Wrapped with the anime
	// ID mapper so IMDb/TMDB render IDs resolve to MAL/AniList/Kitsu IDs.
	animeMapper := animemap.New(animemap.Options{
		CacheDir:      cfg.CacheDir,
		DatasetURL:    cfg.AnimeMapURL,
		FallbackURL:   cfg.AnimeMapFallbackURL,
		SupplementURL: cfg.AnimeMapSupplementURL,
		TTL:           cfg.AnimeMapRefresh,
	})
	// The episode source shares MAL's client, so one pacer covers both.
	malProvider := provider.NewMALWithURL(cfg.JikanURL)
	reg.Register(provider.NewAnimeMapped(malProvider, animeMapper))
	reg.Register(provider.NewMALEpisodes(malProvider, animeMapper))
	reg.Register(provider.NewAnimeMapped(provider.NewAniList(), animeMapper))
	reg.Register(provider.NewAnimeMapped(provider.NewKitsu(), animeMapper))
	// Cinemeta (Stremio) — public artwork/metadata, no key required.
	reg.Register(provider.NewCinemeta())
	// AlloCiné and Filmweb publish no API, so both are matched by title on their
	// own sites. Each declares the sources it serves and is only called when one
	// of them is selected, so an unused source costs nothing.
	reg.Register(provider.NewAlloCine())
	reg.Register(provider.NewFilmweb())
	// Rotten Tomatoes and Metacritic have no free API between them, so Wikidata
	// is the only source for either that costs nothing and needs no key. Its
	// values are hand-edited snapshots, so it fills a gap a metered source did
	// not answer rather than standing in front of one that did.
	reg.Register(provider.NewWikidata())

	logProviderReadiness(reg, cfg.JikanURL)

	var simklProvider *provider.SIMKL
	var pipeline *compose.Pipeline
	if len(reg.Names()) > 0 {
		pipeline = compose.New(reg)
		pipeline.SetArtFetchTimeout(cfg.ArtFetchTimeout)
		// The artwork stage has to finish inside the window the queue is willing
		// to wait, or a slot is still held when everyone behind it is refused.
		pipeline.SetRenderQueueWait(cfg.RenderQueueWait)
		pipeline.SetRenderQueueWaitBulk(cfg.RenderQueueWaitBulk)
		pipeline.SetMediuxKey(cfg.MediuxAPIKey)
		pipeline.SetSourceArtCache(cfg.CacheDir, cfg.SourceArtCacheBytes, cfg.SourceArtCacheTTL, logger)
		pipeline.SetRatingsCacheTTL(cfg.RatingsCacheTTL)
		// Ratings are metered by the request upstream, and one source meters by the
		// day, so what was already fetched is kept across restarts.
		pipeline.SetRatingsCachePath(cfg.CacheDir, logger)
		// A metered source's day is counted per application upstream, so the
		// count has to survive a restart or every deploy hands bulk callers a
		// fresh allowance against a pool that has not refilled.
		provider.SetDailyBudgetPath(cfg.CacheDir, logger)
		if mdb, ok := reg.Get("mdblist").(*provider.MDBList); ok && mdb != nil {
			mdb.StartKeyProbe()
		}
		// FR-210. The age multipliers deciding how long a rating is kept are not
		// anchored to how fast a score moves, and the sample that would anchor
		// them is discarded on every refetch. This records it, on an instance
		// that asked to: the file answers a question about the project rather
		// than about the instance, and it goes nowhere on its own.
		compose.SetScoreMovementPath(cfg.CacheDir, cfg.RecordScoreMovement, logger)
		// SIMKL's search endpoint is not cached upstream and a resolved id never
		// changes, so the mappings are kept permanently rather than re-searched
		// on every restart.
		if simkl, ok := reg.Get("simkl").(*provider.SIMKL); ok && simkl != nil {
			simkl.SetIDCachePath(cfg.CacheDir, logger)
			// A V2 client id answers nothing without a linked user token. Left
			// unset, SIMKL keeps using the V1 client id.
			simkl.ConfigureV2(cfg.SIMKLV2ClientID, cfg.SIMKLV2Secret, cfg.CacheDir, logger)
			server.SetSIMKLLinker(simkl)
			if simkl.V2Enabled() && !simkl.LinkStatus().Linked {
				logger.Warn("Simkl V2 is configured but not linked; Simkl is skipped until it is linked through the admin API")
			}
			simklProvider = simkl
		}
		// Lets the genre badge tell anime apart from animation generally. The
		// mapper answers from an in-memory index, so this costs no request time.
		pipeline.SetAnimeResolver(animeMapper)
		if tmdb, ok := reg.Get("tmdb").(*provider.TMDB); ok && tmdb != nil {
			// A bare TMDB id carries no kind and a per-type override needs one.
			// The record answers it, and the answer never changes, so it is
			// kept across restarts.
			tmdb.SetKindCachePath(cfg.CacheDir, logger)
			pipeline.SetTrendingResolver(provider.NewTrendingIndex(tmdb, provider.TrendingOptions{
				Window: cfg.TrendingWindow,
				Depth:  cfg.TrendingDepth,
			}))
			ranks := provider.NewTrendingRankIndex(tmdb)
			pipeline.SetTrendingRankResolver(ranks)
			imageconfig.SetTrendingRankDay(ranks.Day)
		}
		// Keeps the last good answer per source, so a source that breaks or gets
		// throttled falls back instead of quietly dropping its badge.
		pipeline.SetHealthTracker(provider.NewHealthTracker(0, 0))
		compose.SetRenderTimingSample(cfg.RenderTimingSample)
		if cfg.RenderTimingSample > 1 {
			logger.Info("Render phase timings will be reported for a sample of renders",
				"one_render_in", cfg.RenderTimingSample)
		}
		// Lets a quality badge stand for a release that exists rather than a
		// label that was picked.
		if cfg.StreamAddonURL != "" {
			sq := provider.NewStreamQuality(cfg.StreamAddonURL, cfg.StreamTimeout)
			pipeline.SetQualityDetector(sq, cfg.StreamCacheTTL)
			pipeline.SetStreamBudgets(cfg.StreamBudget, cfg.StreamTimeout)
			logger.Info("Quality badges will be checked against a stream addon",
				"addon", logging.RedactURL(sq.BaseURL()),
				"render_budget", cfg.StreamBudget, "call_timeout", cfg.StreamTimeout,
				"cache_ttl", cfg.StreamCacheTTL)
		}
	}

	renderCache, err := cache.New(cfg.CacheDir, cfg.CacheTTL, cfg.CacheMaxEntries, cfg.CacheMaxBytes)
	if err != nil {
		logger.Error("Failed to open the render cache", "error", err)
		os.Exit(1)
	}
	renderCache.SetDiskBounds(cfg.CacheDiskMaxFiles, cfg.CacheDiskMaxBytes)
	defer renderCache.Close()

	logger.Info("Starting XRDB",
		"version", cfg.Version,
		"addr", cfg.Address,
		"log_level", cfg.LogLevel,
		"render_concurrency", cfg.RenderConcurrency,
		"art_fetch_timeout", cfg.ArtFetchTimeout,
		"memory_limit_mb", cfg.MemoryLimitBytes>>20,
		"cache_max_entries", cfg.CacheMaxEntries,
		"cache_max_mb", cfg.CacheMaxBytes>>20,
		// The disk tier is the one a catalogue re-read hits, so an operator
		// tuning it needs to see which bound actually took effect.
		"cache_disk_max_files", renderCache.DiskBounds().Files,
		"cache_disk_max_mb", renderCache.DiskBounds().Bytes>>20,
		"providers", reg.Names(),
		// Two bounds decide when a caller's renders are shed rather than
		// queued, so a shed render is unexplainable without them.
		"render_queue_wait", cfg.RenderQueueWait,
		"render_queue_wait_bulk", cfg.RenderQueueWaitBulk,
		"render_bulk_config_share_percent", cfg.RenderBulkConfigSharePercent,
		"render_queue_wait_heavy", cfg.RenderQueueWaitHeavy,
		"imdb_dataset", cfg.IMDbDatasetDir != "",
		"imdb_top_rated", cfg.IMDbTopRated,
		"aiom_allow_private", cfg.AIOMAllowPrivate,
		"quiet_hours", cfg.QuietHours.String(),
		"time_zone", time.Now().Format("MST -07:00"),
	)
	if cfg.QuietHoursErr != nil {
		logger.Warn("XRDB_QUIET_HOURS is not a valid HH:MM-HH:MM window, so background jobs keep their usual timing",
			"value", cfg.QuietHoursRaw, "error", cfg.QuietHoursErr)
	}

	// Admin routes refuse when no key is set, so an operator who never set one
	// meets a 401 rather than an open door. Said at startup so the reason is in
	// the log before the first request rather than inferred from a dashboard.
	if cfg.AdminKey == "" {
		logger.Warn("XRDB_ADMIN_KEY is not set, so every /api/admin route will refuse")
	}

	handler := server.NewHandler(cfg.Version, store, settingsStore, pipeline, renderCache, cfg, ui.FS())

	// Re-render library artwork on a schedule, so a profile edit reaches the
	// files on disk without anyone triggering it. No-ops unless the folder
	// writer is enabled and an interval is set.
	scheduleCtx, stopSchedule := context.WithCancel(context.Background())
	defer stopSchedule()
	// Started before anything renders, so no render reads it half set up.
	pipeline.StartRatingsBackfill(scheduleCtx, cfg.RatingsBackfillQueue, logger)
	server.StartFolderWriterSchedule(scheduleCtx, cfg, pipeline, store, logger)
	server.StartCacheWarmSchedule(scheduleCtx, cfg, store, handler, pipeline, renderCache, logger)
	server.StartStatusPanel(scheduleCtx, cfg, pipeline, logger)
	server.StartRatingsCacheSnapshots(scheduleCtx, pipeline, logger)
	server.StartSIMKLIDCacheSnapshots(scheduleCtx, simklProvider, logger)
	server.StartDailyBudgetSnapshots(scheduleCtx, logger)
	server.StartMemoryReports(scheduleCtx, pipeline, renderCache, logger)
	server.StartAbsenceReports(scheduleCtx, pipeline, logger)
	server.StartRatingsCacheReports(scheduleCtx, pipeline, logger)
	// The dataset's own age check only ever runs on the first Fetch, so without
	// this a long-running container serves what it downloaded at startup.
	imdbRefresher.SetQuietHours(cfg.QuietHours)
	imdbRefresher.StartRefresh(scheduleCtx, cfg.IMDbRefresh, logger)

	srv := &http.Server{
		Addr:              cfg.Address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	go func() {
		logger.Info("HTTP server listening", "addr", cfg.Address)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	if cfg.Drain > 0 {
		server.BeginDrain()
		logger.Info("Reporting not ready before shutting down", "drain_ms", cfg.Drain.Milliseconds())
		time.Sleep(cfg.Drain)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	logger.Info("Shutting down")
	// Before the drain rather than after it. The drain and the container's stop
	// grace are the same ten seconds, so a save queued behind a slow drain is
	// reachable only in the time the drain does not use — and a drain is slowest
	// exactly when a sweep is in flight. The answers arriving during the drain
	// are worth less than the whole snapshot.
	//
	// Written here rather than left to the snapshot goroutine: cancelling the
	// schedule races the process exiting, and a lost snapshot costs a full
	// repopulation of metered lookups on the next start.
	if err := pipeline.SaveRatingsCache(); err != nil {
		logger.Error("Could not write the remembered ratings at shutdown", "error", err)
	}
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Graceful shutdown failed", "error", err)
	}
	pipeline.StopRatingsBackfill()
}

// logProviderReadiness reports which providers hold credentials. Keyless
// providers are always ready.
func logProviderReadiness(reg *provider.Registry, jikanURL string) {
	var ready, waiting []string
	for _, name := range reg.Names() {
		p := reg.Get(name)
		if p == nil {
			continue
		}
		hc, keyed := p.(interface{ HasCredentials() bool })
		switch {
		case !keyed:
			ready = append(ready, name)
		case hc.HasCredentials():
			ready = append(ready, name)
		default:
			waiting = append(waiting, name)
		}
	}
	slog.Info("Registered the rating providers",
		"ready", strings.Join(ready, ","),
		"waiting_for_a_key", strings.Join(waiting, ","),
		// Host only: an override may carry a credential in its path or query,
		// and the host is what a check of which instance is in use needs.
		"jikan_host", provider.JikanHost(jikanURL))
	// The host above is visible either way, but nothing marks it as a default the
	// operator inherited rather than a choice they made. It is somebody else's
	// donated instance, so an operator with real traffic should know they are
	// leaning on a favour rather than on us.
	if jikanURL == "" {
		slog.Warn("No Jikan instance is configured, so anime ratings use a public one donated for the purpose",
			"host", provider.JikanHost(""),
			"set", "XRDB_JIKAN_URL")
	}
	// Only sources nothing else supplies. A source a ready provider also
	// declares still renders without the missing key, so naming it here sends
	// an operator after a credential that changes nothing.
	if lost := sourcesOnlyWaitingProvidersServe(reg, ready, waiting); len(lost) > 0 {
		slog.Warn("Some sources have no provider with credentials, so they will not appear",
			"sources", strings.Join(lost, ","),
			"providers", strings.Join(waiting, ","))
	}
}

// sourcesOnlyWaitingProvidersServe lists the rating sources declared by
// providers without credentials and by no provider that has them.
func sourcesOnlyWaitingProvidersServe(reg *provider.Registry, ready, waiting []string) []string {
	declares := func(name string) []string {
		p := reg.Get(name)
		if p == nil {
			return nil
		}
		rs, ok := p.(interface{ RatingSources() []string })
		if !ok {
			return nil
		}
		return rs.RatingSources()
	}
	covered := map[string]bool{}
	for _, name := range ready {
		for _, source := range declares(name) {
			covered[source] = true
		}
	}
	var lost []string
	seen := map[string]bool{}
	for _, name := range waiting {
		for _, source := range declares(name) {
			if covered[source] || seen[source] {
				continue
			}
			seen[source] = true
			lost = append(lost, source)
		}
	}
	sort.Strings(lost)
	return lost
}
