package compose

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"

	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/provider"
)

// Why a source left its badge empty on a render, logged as empty_reason.
const (
	emptyNoRating       = "no_rating"
	emptyNotConfigured  = "not_configured"
	emptyHeldOutExpired = "held_out_expired"
	emptyHeldOutNever   = "held_out_never"
	emptyError          = "error"
	emptyTimeout        = "timeout"
)

// outcomeEmpty marks the empty-badge line, which reports a reason rather than a hold-out.
const outcomeEmpty = "empty"

// emptyBadgeReason is why prov left its badge empty, or "" when it supplied a rating.
func (p *Pipeline) emptyBadgeReason(ctx context.Context, prov provider.Provider, req Request, meta *provider.MediaMeta, err error) string {
	if err == nil {
		if meta == nil || len(meta.Ratings) == 0 {
			return emptyNoRating
		}
		return ""
	}
	if isRatingsTimeout(err) {
		return emptyTimeout
	}
	if errors.Is(err, provider.ErrNotConfigured) {
		return emptyNotConfigured
	}
	if provider.IsNotFound(err) {
		return emptyNoRating
	}
	gate := provider.HoldOutGate(err)
	if gate == "" || gate == provider.GateUpstreamRefusal {
		return emptyError
	}
	key := ratingsKey(prov.Name(), req.ContentType, ratingsCacheID(ctx, prov, req.MediaID))
	return p.ratings.heldOutReason(key)
}

func isRatingsTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, errRatingsStageDeadline) {
		return true
	}
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// heldOutReason classifies a held-out key by what the cache remembers of it. A
// remembered absence, as an entry or a streak, means the source has no rating.
func (c *ratingsCache) heldOutReason(key string) string {
	if c == nil {
		return emptyHeldOutNever
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if ok && isAbsence(e.Meta) {
		return emptyNoRating
	}
	if ok && e.Meta != nil {
		return emptyHeldOutExpired
	}
	if rec, ok := c.streaks[key]; ok && time.Since(rec.At) < absentStreakMemory {
		return emptyNoRating
	}
	return emptyHeldOutNever
}

// logEmptyBadge writes the one line naming why a source's badge is empty.
func (p *Pipeline) logEmptyBadge(ctx context.Context, source, mediaID, reason string, err error) {
	// A title with no rating at a source is routine, so it logs at debug.
	level := slog.LevelInfo
	if reason == emptyNoRating {
		level = slog.LevelDebug
	}
	if reason == "" || !p.log().Enabled(ctx, level) {
		return
	}
	attrs := []any{"id", logging.RequestID(ctx), "source", source, "media_id", mediaID,
		"empty_reason", reason, "outcome", outcomeEmpty}
	if gate := provider.HoldOutGate(err); gate != "" {
		attrs = append(attrs, "gate", gate)
	}
	if reason == emptyError {
		attrs = append(attrs, "error", provider.ErrorSummary(err))
	}
	p.log().Log(ctx, level, "A rating badge is left empty", attrs...)
}
