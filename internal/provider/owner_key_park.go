package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// ownerKeyParkThreshold is the Retry-After past which an owner's key is parked.
const ownerKeyParkThreshold = time.Hour

// ErrOwnerKeyParked reports a render skipped because the owner's own key was
// refused until its allowance resets. The source did not refuse this request.
var ErrOwnerKeyParked = fmt.Errorf("owner key parked until its allowance resets: %w", ErrCoolingOff)

// pacedByOwnerKeyParked is the hold-out reason for a parked owner key.
const pacedByOwnerKeyParked pacedBy = "owner_key_parked"

// ownerKeyParking holds owner keys a source refused for longer than
// ownerKeyParkThreshold. Entries are keyed by source and key fingerprint, never
// the key, and live in memory only.
type ownerKeyParking struct {
	mu    sync.Mutex
	until map[string]time.Time
	now   func() time.Time
}

func newOwnerKeyParking() *ownerKeyParking {
	return &ownerKeyParking{until: map[string]time.Time{}, now: time.Now}
}

var ownerParks = newOwnerKeyParking()

func parkID(source, key string) string { return source + "|" + keyFingerprint(key) }

// park records key as refused until until, and reports whether this call parked
// it rather than finding it already parked.
func (k *ownerKeyParking) park(source, key string, until time.Time) bool {
	if key == "" {
		return false
	}
	id := parkID(source, key)
	now := k.now()
	k.mu.Lock()
	defer k.mu.Unlock()
	for other, u := range k.until {
		if !now.Before(u) {
			delete(k.until, other)
		}
	}
	if u, ok := k.until[id]; ok {
		if until.After(u) {
			k.until[id] = until
		}
		return false
	}
	k.until[id] = until
	return true
}

// parkedUntil reports when a parked key may be used again.
func (k *ownerKeyParking) parkedUntil(source, key string) (time.Time, bool) {
	if key == "" {
		return time.Time{}, false
	}
	id := parkID(source, key)
	k.mu.Lock()
	defer k.mu.Unlock()
	u, ok := k.until[id]
	if !ok {
		return time.Time{}, false
	}
	if !k.now().Before(u) {
		delete(k.until, id)
		return time.Time{}, false
	}
	return u, true
}

// ownerKeySent is the owner credential a request carries. A rotating list puts
// the chosen key in the query; every other source sends the single owner key.
func ownerKeySent(ctx context.Context, source string, u *url.URL) string {
	if rotatesForOwner(source) && u != nil {
		if k := u.Query().Get("apikey"); k != "" {
			return k
		}
	}
	return keyFrom(ctx, source)
}

func ownerKeyParkedError(source, key string, until time.Time) error {
	return &backlogReason{
		err: fmt.Errorf("%s: owner key %s parked until %s: %w", source, keyFingerprint(key),
			until.UTC().Format(time.RFC3339), ErrOwnerKeyParked),
		paced: pacedByOwnerKeyParked,
	}
}

// parkOwnerKey parks an owner key a source refused for longer than the
// threshold, logging the first refusal that parks it.
func (t *throttledTransport) parkOwnerKey(ctx context.Context, key string, status int, retryAfter time.Duration) {
	if key == "" || status != http.StatusTooManyRequests || retryAfter <= ownerKeyParkThreshold {
		return
	}
	until := ownerParks.now().Add(retryAfter)
	if !ownerParks.park(t.source, key, until) {
		return
	}
	noteOwnerKeySpent(ctx, t.source, key)
	t.log().WarnContext(ctx, "An owner's own key was refused until its allowance resets, so it is parked until then",
		"source", t.source, "key_fingerprint", keyFingerprint(key),
		"until", until.UTC().Format(time.RFC3339), "retry_after", retryAfter.String(),
		"effect", "renders carrying this key skip the source until it resets")
}
