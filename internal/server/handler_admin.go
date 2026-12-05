package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"xrdb_rewrite/internal/cache"
	"xrdb_rewrite/internal/compose"
	"xrdb_rewrite/internal/config"
	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/metrics"
	"xrdb_rewrite/internal/profile"
	"xrdb_rewrite/internal/provider"
	"xrdb_rewrite/internal/settings"
)

// refreshProviderCredentials pushes the effective credential for every keyed
// provider into its live client, so a key saved or cleared through the settings
// API takes effect without a restart. Effective value is the stored key, or the
// environment variable when none is stored — the same precedence as startup.
const (
	tmdbAPIKeySetting    = "tmdb_api_key"
	tmdbReadTokenSetting = "tmdb_read_token"
)

// Every provider credential and the environment variable it falls back to when
// nothing is stored. Both refreshProviderCredentials and the settings GET read
// this list, so a credential is applied and reported from one definition.
var providerCredentials = []struct{ Provider, SettingsKey, EnvVar string }{
	{"tmdb", tmdbAPIKeySetting, "XRDB_TMDB_API_KEY"},
	{"tmdb", tmdbReadTokenSetting, "XRDB_TMDB_READ_TOKEN"},
	{"mdblist", "mdblist_api_key", "XRDB_MDBLIST_API_KEY"},
	{"omdb", "omdb_api_key", "XRDB_OMDB_API_KEY"},
	{"fanart", "fanart_api_key", "XRDB_FANART_API_KEY"},
	{"trakt", "trakt_client_id", "XRDB_TRAKT_CLIENT_ID"},
	{"simkl", "simkl_client_id", "XRDB_SIMKL_CLIENT_ID"},
	{"pmdb", "pmdb_api_key", "XRDB_PMDB_API_KEY"},
}

func credentialEnvVar(settingsKey string) string {
	for _, c := range providerCredentials {
		if c.SettingsKey == settingsKey {
			return c.EnvVar
		}
	}
	return ""
}

func refreshProviderCredentials(pipeline *compose.Pipeline, settingsStore *settings.Store) {
	if pipeline == nil || settingsStore == nil {
		return
	}
	effective := func(settingsKey string) string {
		if v, err := settingsStore.Get(settingsKey); err == nil && v != "" {
			return v
		}
		return os.Getenv(credentialEnvVar(settingsKey))
	}

	// TMDB takes two credentials, so it does not fit the single-key shape below.
	if tmdb := pipeline.TMDBClient(); tmdb != nil {
		tmdb.UpdateCredentials(effective(tmdbAPIKeySetting), effective(tmdbReadTokenSetting))
	}

	// The remaining providers each take a single key or client id.
	type singleKeyed interface{ UpdateCredentials(string) }
	for _, c := range providerCredentials {
		if c.Provider == "tmdb" {
			continue
		}
		if kp, ok := pipeline.Provider(c.Provider).(singleKeyed); ok {
			kp.UpdateCredentials(effective(c.SettingsKey))
		}
	}
}

// applyMemoryLimit sets the runtime soft heap limit. A value of zero or less
// means "no limit" (the runtime spelling of that is math.MaxInt64).
func applyMemoryLimit(limitMB int64) {
	if limitMB <= 0 {
		debug.SetMemoryLimit(math.MaxInt64)
		return
	}
	debug.SetMemoryLimit(limitMB << 20)
}

// memoryLimitMBFromEnv reads XRDB_MEMORY_LIMIT_MB, returning 0 (no limit) when
// unset or unparseable.
func memoryLimitMBFromEnv() int64 {
	raw := os.Getenv("XRDB_MEMORY_LIMIT_MB")
	if raw == "" {
		return 0
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// degradedSources counts the sources a live render cannot currently reach.
//
// Counted from Failing rather than from Healthy. Healthy means the last event
// was not a failure, so a source that failed once and has answered since still
// reads unhealthy, and one that has never produced a rating reads healthy
// because it has never failed. Failing covers the hold and the gaps between
// holds, which a source refusing every call spends half its time in.
func degradedSources(snapshot []provider.SourceHealth) int {
	n := 0
	for _, s := range snapshot {
		if s.Failing {
			n++
		}
	}
	return n
}

// registerAdminRoutes mounts all /api/admin/* handlers onto mux.
func registerAdminRoutes(
	mux *http.ServeMux,
	ms *metrics.Store,
	cfg config.Config,
	store *profile.Store,
	settingsStore *settings.Store,
	pipeline *compose.Pipeline,
	renderCache *cache.Cache,
	ttls *ttlStore,
) {
	registerSIMKLLinkRoute(mux, cfg)

	mux.HandleFunc("/api/admin/metrics", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		writeJSON(w, http.StatusOK, ms.Snapshot())
	})

	mux.HandleFunc("/api/admin/cache", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if renderCache == nil {
			type cacheInfo struct {
				Status string `json:"status"`
			}
			writeJSON(w, http.StatusOK, cacheInfo{Status: "cache not configured"})
			return
		}
		if r.Method == http.MethodDelete {
			// DELETE /api/admin/cache                 — drop every render
			// DELETE /api/admin/cache?surface=poster  — drop one surface
			// DELETE /api/admin/cache?key=<key>       — drop one, by the
			//                                           X-Cache-Key a render carries
			if surface := strings.TrimSpace(r.URL.Query().Get("surface")); surface != "" {
				removed := renderCache.DeleteSurface(surface)
				slog.InfoContext(r.Context(), "Dropped one surface from the render cache",
					"id", logging.RequestID(r.Context()), "surface", surface, "entries_removed", removed)
				writeJSON(w, http.StatusOK, map[string]any{"surface": surface, "removed": removed})
				return
			}
			if key := strings.TrimSpace(r.URL.Query().Get("key")); key != "" {
				removed := renderCache.Delete(key)
				slog.InfoContext(r.Context(), "Dropped a single render from the cache",
					"id", logging.RequestID(r.Context()), "found", removed)
				writeJSON(w, http.StatusOK, map[string]any{"removed": removed})
				return
			}
			removed := renderCache.Purge()
			slog.InfoContext(r.Context(), "Purged the render cache",
				"id", logging.RequestID(r.Context()), "entries_removed", removed)
			writeJSON(w, http.StatusOK, map[string]any{"purged": removed})
			return
		}
		writeJSON(w, http.StatusOK, renderCache.Stats())
	})

	// Per-source health. Five rating sources are scraped rather than fetched
	// from an API, so a markup change on any of them shows up as an empty
	// result, not an error. This is where that becomes visible: a source with a
	// rising staleServes count is broken even though renders still look right.
	mux.HandleFunc("/api/admin/sources", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		// scoreMovementCounts is what FR-210's recorder wrote and dropped, so a
		// reading of its file can say what share of the truth it holds.
		type scoreMovementCounts struct {
			Written int64 `json:"written"`
			Dropped int64 `json:"dropped"`
		}
		type sourcesResponse struct {
			Sources           []provider.SourceHealth `json:"sources"`
			RememberedResults int                     `json:"rememberedResults"`
			Degraded          int                     `json:"degraded"`
			ScoreMovement     scoreMovementCounts     `json:"scoreMovement"`
		}
		var health *provider.HealthTracker
		if pipeline != nil {
			health = pipeline.Health()
		}
		snapshot := health.Snapshot()
		degraded := degradedSources(snapshot)
		written, dropped := compose.ScoreMovementCounts()
		writeJSON(w, http.StatusOK, sourcesResponse{
			Sources:           snapshot,
			RememberedResults: health.RememberedResults(),
			Degraded:          degraded,
			ScoreMovement:     scoreMovementCounts{Written: written, Dropped: dropped},
		})
	})

	// Log level: GET reports the level in force and where it came from, PUT
	// changes it on the running process. A level saved here is persisted and
	// wins over XRDB_LOG_LEVEL on the next start; DELETE drops back to the
	// environment. Verbosity is deliberately changeable without a restart —
	// restarting to debug a live problem discards the state being debugged.
	mux.HandleFunc("/api/admin/log-level", func(w http.ResponseWriter, r *http.Request) {
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		// source describes which layer supplied the level in force, so an
		// operator can tell why a value they set elsewhere is not winning.
		source := func() string {
			if settingsStore != nil {
				if v, err := settingsStore.Get(settings.LogLevelKey); err == nil && v != "" {
					return "stored"
				}
			}
			if os.Getenv("XRDB_LOG_LEVEL") != "" {
				return "environment"
			}
			return "default"
		}
		type levelState struct {
			Level     string   `json:"level"`
			Source    string   `json:"source"`
			Levels    []string `json:"levels"`
			Env       string   `json:"env"`
			Persisted bool     `json:"persisted"`
		}
		respond := func() {
			writeJSON(w, http.StatusOK, levelState{
				Level:     logging.LevelName(),
				Source:    source(),
				Levels:    logging.Levels,
				Env:       os.Getenv("XRDB_LOG_LEVEL"),
				Persisted: settingsStore != nil,
			})
		}

		switch r.Method {
		case http.MethodGet:
			respond()
		case http.MethodPut:
			var body struct {
				Level string `json:"level"`
			}
			if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			previous := logging.LevelName()
			if !logging.SetLevel(body.Level) {
				http.Error(w, "unsupported level", http.StatusBadRequest)
				return
			}
			// Persist so the choice survives a restart. A store failure must not
			// undo the live change: the operator asked for this verbosity now.
			if settingsStore != nil {
				if err := settingsStore.Set(settings.LogLevelKey, logging.LevelName()); err != nil {
					slog.WarnContext(r.Context(), "Changed the log level but could not persist it; it will revert on restart",
						"error", err, "level", logging.LevelName())
				}
			}
			slog.InfoContext(r.Context(), "Changed the log level",
				"previous", previous, "level", logging.LevelName())
			respond()
		case http.MethodDelete:
			if settingsStore == nil {
				http.Error(w, "settings store unavailable", http.StatusServiceUnavailable)
				return
			}
			if err := settingsStore.Delete(settings.LogLevelKey); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			// Fall back to the environment, or the built-in default when unset.
			// Not cfg.LogLevel: startup folds a stored level into it, so it can
			// hold the very value being cleared.
			fallback := os.Getenv("XRDB_LOG_LEVEL")
			if fallback == "" {
				fallback = config.DefaultLogLevel
			}
			previous := logging.LevelName()
			logging.SetLevel(fallback)
			slog.InfoContext(r.Context(), "Cleared the stored log level",
				"previous", previous, "level", logging.LevelName())
			respond()
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Memory limit: GET reports the soft heap limit in force and where it came
	// from, PUT changes it on the running process (debug.SetMemoryLimit is safe
	// to call at any time), DELETE reverts to the environment. A value set here
	// persists and wins over XRDB_MEMORY_LIMIT_MB on the next start. Raising the
	// limit live lets an operator give a loaded instance headroom without the
	// restart that would drop its warm cache.
	mux.HandleFunc("/api/admin/memory-limit", func(w http.ResponseWriter, r *http.Request) {
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		source := func() string {
			if settingsStore != nil {
				if v, err := settingsStore.Get(settings.MemoryLimitKey); err == nil && v != "" {
					return "stored"
				}
			}
			if os.Getenv("XRDB_MEMORY_LIMIT_MB") != "" {
				return "environment"
			}
			return "default"
		}
		// currentLimitMB reports the live soft limit in MiB, or 0 when unset
		// (the runtime uses math.MaxInt64 to mean "no limit").
		currentLimitMB := func() int64 {
			cur := debug.SetMemoryLimit(-1)
			if cur == math.MaxInt64 {
				return 0
			}
			return cur >> 20
		}
		type limitState struct {
			LimitMB   int64  `json:"limitMb"`
			Source    string `json:"source"`
			Env       string `json:"env"`
			Persisted bool   `json:"persisted"`
		}
		respond := func() {
			writeJSON(w, http.StatusOK, limitState{
				LimitMB:   currentLimitMB(),
				Source:    source(),
				Env:       os.Getenv("XRDB_MEMORY_LIMIT_MB"),
				Persisted: settingsStore != nil,
			})
		}

		switch r.Method {
		case http.MethodGet:
			respond()
		case http.MethodPut:
			var body struct {
				LimitMB int64 `json:"limitMb"`
			}
			if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			// Negative is nonsense; an over-large value would overflow the byte
			// conversion. Zero is allowed and means "no soft limit".
			if body.LimitMB < 0 || body.LimitMB > math.MaxInt64>>20 {
				http.Error(w, "limitMb out of range", http.StatusBadRequest)
				return
			}
			previous := currentLimitMB()
			applyMemoryLimit(body.LimitMB)
			if settingsStore != nil {
				if err := settingsStore.Set(settings.MemoryLimitKey, strconv.FormatInt(body.LimitMB, 10)); err != nil {
					slog.WarnContext(r.Context(), "Changed the memory limit but could not persist it; it will revert on restart",
						"error", err, "limit_mb", body.LimitMB)
				}
			}
			slog.InfoContext(r.Context(), "Changed the memory limit",
				"previous_mb", previous, "limit_mb", body.LimitMB)
			respond()
		case http.MethodDelete:
			if settingsStore == nil {
				http.Error(w, "settings store unavailable", http.StatusServiceUnavailable)
				return
			}
			if err := settingsStore.Delete(settings.MemoryLimitKey); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			// Revert to the environment value, or no limit when it is unset. Not
			// cfg.MemoryLimitBytes: startup folds a stored value into it.
			previous := currentLimitMB()
			applyMemoryLimit(memoryLimitMBFromEnv())
			slog.InfoContext(r.Context(), "Cleared the stored memory limit",
				"previous_mb", previous, "limit_mb", currentLimitMB())
			respond()
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Provider cache TTLs: GET lists each provider's TTL in hours and its source,
	// PUT overrides one provider's TTL live, DELETE reverts one to the
	// environment default. A render caches for the shortest contributing
	// provider's TTL, so lowering one makes that source refresh sooner without a
	// restart. Stored values win over env defaults on the next start.
	mux.HandleFunc("/api/admin/ttls", func(w http.ResponseWriter, r *http.Request) {
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if ttls == nil {
			http.Error(w, "ttl store unavailable", http.StatusServiceUnavailable)
			return
		}
		sourceOf := func(provider string) string {
			if settingsStore != nil {
				if v, err := settingsStore.Get(settings.TTLKey(provider)); err == nil && v != "" {
					return "stored"
				}
			}
			if os.Getenv(config.ProviderTTLEnvVar(provider)) != "" {
				return "environment"
			}
			return "default"
		}
		type ttlEntry struct {
			Provider string  `json:"provider"`
			Hours    float64 `json:"hours"`
			Source   string  `json:"source"`
		}
		respond := func() {
			names := ttls.providers()
			out := make([]ttlEntry, 0, len(names))
			for _, name := range names {
				d, _ := ttls.get(name)
				out = append(out, ttlEntry{
					Provider: name,
					Hours:    d.Hours(),
					Source:   sourceOf(name),
				})
			}
			writeJSON(w, http.StatusOK, out)
		}

		switch r.Method {
		case http.MethodGet:
			respond()
		case http.MethodPut:
			var body struct {
				Provider string  `json:"provider"`
				Hours    float64 `json:"hours"`
			}
			if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			if _, known := ttls.get(body.Provider); !known {
				http.Error(w, "unknown provider", http.StatusBadRequest)
				return
			}
			// Guard against a NaN/Inf or absurd value overflowing the duration.
			if body.Hours < 0 || body.Hours != body.Hours || body.Hours > 24*365 {
				http.Error(w, "hours out of range", http.StatusBadRequest)
				return
			}
			ttls.set(body.Provider, time.Duration(body.Hours*float64(time.Hour)))
			if settingsStore != nil {
				if err := settingsStore.Set(settings.TTLKey(body.Provider), strconv.FormatFloat(body.Hours, 'g', -1, 64)); err != nil {
					slog.WarnContext(r.Context(), "Changed a provider TTL but could not persist it; it will revert on restart",
						"error", err, "provider", body.Provider, "hours", body.Hours)
				}
			}
			slog.InfoContext(r.Context(), "Changed a provider cache TTL",
				"provider", body.Provider, "hours", body.Hours)
			respond()
		case http.MethodDelete:
			provider := r.URL.Query().Get("provider")
			if _, known := ttls.get(provider); !known {
				http.Error(w, "unknown provider", http.StatusBadRequest)
				return
			}
			if settingsStore == nil {
				http.Error(w, "settings store unavailable", http.StatusServiceUnavailable)
				return
			}
			if err := settingsStore.Delete(settings.TTLKey(provider)); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			// Revert the live value to the environment default, past the stored
			// value we just removed.
			ttls.set(provider, config.ProviderEnvTTL(provider, cfg.CacheTTL))
			slog.InfoContext(r.Context(), "Cleared a stored provider TTL",
				"provider", provider)
			respond()
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Settings: GET returns all keys (values masked), PUT upserts a single key,
	// DELETE removes a key by ?key= query param.
	mux.HandleFunc("/api/admin/settings", func(w http.ResponseWriter, r *http.Request) {
		// Every method requires AdminKey to be configured and to match.
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if settingsStore == nil {
			http.Error(w, "settings store unavailable", http.StatusServiceUnavailable)
			return
		}
		switch r.Method {
		case http.MethodGet:
			all, err := settingsStore.All()
			if err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			// Mask values: return whether each key is set and where it came
			// from, never the value. A credential may be stored or supplied by
			// the environment, and refreshProviderCredentials honours both.
			type keyStatus struct {
				Key    string `json:"key"`
				Set    bool   `json:"set"`
				Source string `json:"source,omitempty"`
			}
			out := make([]keyStatus, 0, len(all)+len(providerCredentials))
			listed := make(map[string]bool, len(providerCredentials))
			for _, c := range providerCredentials {
				listed[c.SettingsKey] = true
				switch {
				case all[c.SettingsKey] != "":
					out = append(out, keyStatus{Key: c.SettingsKey, Set: true, Source: "stored"})
				case os.Getenv(c.EnvVar) != "":
					out = append(out, keyStatus{Key: c.SettingsKey, Set: true, Source: "environment"})
				default:
					out = append(out, keyStatus{Key: c.SettingsKey})
				}
			}
			for k, v := range all {
				if listed[k] {
					continue
				}
				status := keyStatus{Key: k, Set: v != ""}
				if status.Set {
					status.Source = "stored"
				}
				out = append(out, status)
			}
			writeJSON(w, http.StatusOK, out)
		case http.MethodPut:
			var body struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			}
			if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			if body.Key == "" {
				http.Error(w, "key required", http.StatusBadRequest)
				return
			}
			if err := settingsStore.Set(body.Key, body.Value); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			refreshProviderCredentials(pipeline, settingsStore)
			w.WriteHeader(http.StatusNoContent)
		case http.MethodDelete:
			key := r.URL.Query().Get("key")
			if key == "" {
				http.Error(w, "key required", http.StatusBadRequest)
				return
			}
			if err := settingsStore.Delete(key); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			refreshProviderCredentials(pipeline, settingsStore)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Poster warming: pre-renders a list of IDs into the cache in the background.
	// POST /api/admin/warm  { "ids": ["tt123","tt456"], "mediaType": "poster", "config": "..." }
	// Replaces a profile's password and clears its provider keys in one write, for
	// an owner locked out by a password someone else set.
	mux.HandleFunc("/api/admin/profile-password-reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if store == nil {
			http.Error(w, "profile store unavailable", http.StatusServiceUnavailable)
			return
		}
		var req struct {
			ID       string `json:"id"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil || strings.TrimSpace(req.ID) == "" || req.Password == "" {
			http.Error(w, `body must be {"id":"<profile id or alias>","password":"<new password>"}`, http.StatusBadRequest)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			slog.ErrorContext(r.Context(), "Failed to hash a reset profile password", "id", logging.RequestID(r.Context()), "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		p, err := store.Resolve(strings.TrimSpace(req.ID))
		if err != nil {
			if errors.Is(err, profile.ErrNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			slog.ErrorContext(r.Context(), "Failed to load a profile for a password reset", "id", logging.RequestID(r.Context()), "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		hadKeys := len(p.ProviderKeys)
		p.PasswordHash = string(hash)
		p.ProviderKeys = nil
		if err := store.Update(p); err != nil {
			slog.ErrorContext(r.Context(), "Failed to reset a profile password", "id", logging.RequestID(r.Context()), "profile_id", p.ID, "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		slog.WarnContext(r.Context(), "Reset a profile password from the admin API",
			"id", logging.RequestID(r.Context()), "profile_id", p.ID, "provider_keys_cleared", hadKeys)
		writeJSON(w, http.StatusOK, map[string]any{"id": p.ID, "passwordReplaced": true, "providerKeysCleared": hadKeys})
	})

	mux.HandleFunc("/api/admin/warm", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if cfg.AdminKey == "" || !bearerMatches(r, cfg.AdminKey) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if pipeline == nil || renderCache == nil {
			http.Error(w, "pipeline or cache not configured", http.StatusServiceUnavailable)
			return
		}

		var body struct {
			IDs       []string `json:"ids"`
			MediaType string   `json:"mediaType"`
			Config    string   `json:"config"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&body); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if len(body.IDs) == 0 {
			http.Error(w, "ids required", http.StatusBadRequest)
			return
		}
		if len(body.IDs) > 500 {
			http.Error(w, "too many ids (max 500)", http.StatusBadRequest)
			return
		}
		mediaType := body.MediaType
		if mediaType == "" {
			mediaType = "poster"
		}
		// ParseSurface resolves config per surface, so an unknown mediaType would
		// silently warm Default() instead of the requested surface. Reject it.
		if !imageconfig.IsSurface(mediaType) {
			http.Error(w, "unsupported mediaType", http.StatusBadRequest)
			return
		}

		var target warmTarget
		if body.Config != "" {
			// Unlike the public render path (which degrades gracefully), this is
			// an operator tool — surface a malformed config instead of silently
			// warming Default().
			if !json.Valid([]byte(body.Config)) {
				http.Error(w, "invalid config JSON", http.StatusBadRequest)
				return
			}
			target = warmTarget{cfg: imageconfig.ParseSurface(json.RawMessage(body.Config), mediaType),
				configParam: body.Config, profileLoaded: true}
		} else {
			t, err := resolveWarmTarget(store, cfg.DefaultProfile, "", mediaType)
			if err != nil {
				http.Error(w, "the default profile could not be resolved", http.StatusBadRequest)
				return
			}
			target = t
		}

		// Kick off warming in the background; respond immediately.
		ids := make([]string, len(body.IDs))
		copy(ids, body.IDs)
		go warmPosters(pipeline, renderCache, ids, mediaType, target, ttls, cfg.CacheWarm.Concurrency)

		type warmResponse struct {
			Accepted  int    `json:"accepted"`
			MediaType string `json:"mediaType"`
		}
		writeJSON(w, http.StatusAccepted, warmResponse{Accepted: len(ids), MediaType: mediaType})
	})
}

// warmPosters renders each id into the cache, concurrency at a time. Runs in a goroutine.
func warmPosters(
	pipeline *compose.Pipeline,
	renderCache *cache.Cache,
	ids []string,
	mediaType string,
	target warmTarget,
	ttls *ttlStore,
	concurrency int,
) {
	concurrency = max(concurrency, 1)
	sem := make(chan struct{}, concurrency)
	for _, id := range ids {
		sem <- struct{}{}
		go func(id string) {
			defer func() { <-sem }()
			req := compose.Request{MediaType: mediaType, MediaID: id, Config: target.cfg}
			cacheKey := target.cacheKey(mediaType, id)
			if _, ok := renderCache.Get(cacheKey); ok {
				return // already cached
			}
			ctx, cancel := context.WithTimeout(provider.WithCallerClass(context.Background(), provider.CallerBulk), 30*time.Second)
			defer cancel()
			if len(target.keys) > 0 {
				ctx = provider.WithKeys(ctx, target.keys)
			}
			result, err := pipeline.Render(ctx, req)
			if err != nil || result == nil || len(result.ImageBytes) == 0 {
				slog.Warn("Skipped warming an item", "media_type", mediaType, "media_id", id, "error", err)
				return
			}
			ttl := renderTTL(result, ttls, mediaType, renderCache.TTL())
			if err := renderCache.SetWithTTL(cacheKey, result.ImageBytes, ttl); err != nil {
				slog.Warn("Failed to cache a warmed render", "media_type", mediaType, "media_id", id, "error", err)
			}
		}(id)
	}
	// Drain the semaphore — wait for all goroutines to finish.
	for range concurrency {
		sem <- struct{}{}
	}
}

// renderTTL is effectiveTTL with the cache default filled in and the render's
// own cap applied, which effectiveTTL alone cannot see past a zero.
func renderTTL(result *compose.Result, ttls *ttlStore, surface string, def time.Duration) time.Duration {
	ttl := effectiveTTL(result, ttls, surface)
	if ttl <= 0 {
		ttl = def
	}
	if result != nil && result.FreshFor > 0 && ttl > 0 && result.FreshFor < ttl {
		ttl = result.FreshFor
	}
	return ttl
}

// effectiveTTL returns the minimum TTL across the rating sources that answered
// for a render. The artwork source is not one of them; a source that also
// appears in the ratings list counts there. A surface with a TTL of its own
// takes that instead of the minimum.
// Falls back to 0 (cache default) when result or the store is
// nil. Reading from the live store means a TTL changed at runtime applies to the
// next render without a restart.
// A render that lost a badge to a failing source is capped shorter still, so a
// cooldown costs one render rather than a catalogue held that way until the TTL
// runs out.
func effectiveTTL(result *compose.Result, ttls *ttlStore, surface string) time.Duration {
	if result == nil || ttls == nil {
		return 0
	}
	var min time.Duration
	for _, name := range result.RatingProviders {
		if t, ok := ttls.get(name); ok && t > 0 {
			if min == 0 || t < min {
				min = t
			}
		}
	}
	// A surface set on its own replaces that minimum rather than capping it, so
	// a thumbnail can be kept longer than the sources behind it would allow as
	// well as shorter. The caps below still apply: a render that lost a badge is
	// short-lived whatever surface it was.
	if t, ok := ttls.surfaceTTL(surface); ok && t > 0 {
		min = t
	}
	if result.Degraded {
		// A render held back by one of our own gates lost nothing to a failure,
		// so it takes the longer of the two caps.
		capTTL := ttls.degradedTTL()
		switch {
		case result.DegradedByQueue:
			capTTL = ttls.queueHeldTTL()
		case result.DegradedByUs:
			capTTL = ttls.heldOutTTL()
		case result.FaultRetryIn > 0 && result.FaultRetryIn < capTTL:
			capTTL = result.FaultRetryIn
		}
		if capTTL > 0 && (min == 0 || capTTL < min) {
			min = capTTL
		}
	}
	if result.StaleRatings {
		if capTTL := ttls.degradedTTL(); capTTL > 0 && (min == 0 || capTTL < min) {
			min = capTTL
		}
	}
	return min
}
