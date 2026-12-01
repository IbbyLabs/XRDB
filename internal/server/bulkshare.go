package server

import (
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// bulkShareLogEvery bounds the held-at-share log line to one per key per window.
const bulkShareLogEvery = 30 * time.Second

// bulkShareLogKeys bounds the per-key log timestamps kept between sweeps.
const bulkShareLogKeys = 1024

// bulkShare caps how much of the render budget one bulk caller key holds at a
// time, whether or not anyone else is waiting.
type bulkShare struct {
	share  int64
	logger *slog.Logger

	mu       sync.Mutex
	inFlight map[string]int64
	renders  map[string]int
	waiting  map[string]int
	lastHeld map[string]time.Time
	now      func() time.Time

	heldEvents atomic.Int64
}

// newBulkShare returns a gate holding each key to percent of capacity, or nil
// when percent leaves nothing to cap.
func newBulkShare(capacity int64, percent int, logger *slog.Logger) *bulkShare {
	if capacity <= 0 || percent <= 0 || percent >= 100 {
		return nil
	}
	share := capacity * int64(percent) / 100
	if share < 1 {
		share = 1
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &bulkShare{
		share:    share,
		logger:   logger,
		inFlight: map[string]int64{},
		renders:  map[string]int{},
		waiting:  map[string]int{},
		lastHeld: map[string]time.Time{},
		now:      time.Now,
	}
}

func (s *bulkShare) join(key string) {
	s.mu.Lock()
	s.waiting[key]++
	s.mu.Unlock()
}

func (s *bulkShare) leave(key string) {
	s.mu.Lock()
	if s.waiting[key]--; s.waiting[key] <= 0 {
		delete(s.waiting, key)
	}
	s.mu.Unlock()
}

// tryTake admits key's render of weight when the key stays within its share
// and the limiter has room. A key with nothing in flight is always let through
// the share, so a share smaller than one render cannot shut it out.
func (s *bulkShare) tryTake(l *concurrencyLimiter, key string, weight int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	held := s.inFlight[key]
	if held > 0 && held+weight > s.share {
		s.noteHeldLocked(key, held)
		return false
	}
	if !l.sem.TryAcquire(weight) {
		return false
	}
	l.held.Add(weight)
	s.inFlight[key] += weight
	s.renders[key]++
	return true
}

func (s *bulkShare) give(key string, weight int64) {
	s.mu.Lock()
	s.inFlight[key] -= weight
	s.renders[key]--
	if s.inFlight[key] <= 0 {
		delete(s.inFlight, key)
		delete(s.renders, key)
	}
	s.mu.Unlock()
}

func (s *bulkShare) noteHeldLocked(key string, held int64) {
	s.heldEvents.Add(1)
	now := s.now()
	if last, ok := s.lastHeld[key]; ok && now.Sub(last) < bulkShareLogEvery {
		return
	}
	if len(s.lastHeld) >= bulkShareLogKeys {
		for k, t := range s.lastHeld {
			if now.Sub(t) >= bulkShareLogEvery {
				delete(s.lastHeld, k)
			}
		}
	}
	s.lastHeld[key] = now
	s.logger.Info("Held a bulk caller at its share of the render slots",
		"config", truncateLogged(key, 64),
		"in_flight_weight", held, "in_flight_renders", s.renders[key],
		"share_weight", s.share, "waiters", s.waiting[key])
}

// snapshot reports key's in-flight weight and waiter count.
func (s *bulkShare) snapshot(key string) (inFlight int64, waiting int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inFlight[key], s.waiting[key]
}
