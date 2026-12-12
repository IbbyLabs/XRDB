package server

import (
	"hash/fnv"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// unnamedSweepDetector spots a caller with no user agent asking for titles at a
// catalogue sweep's rate. It only logs the crossing unless enforce is set, in
// which case that caller is paced as a sweep instead of keeping a person's place. Callers are keyed by capAddressKey, so a sweep cannot spread
// across the addresses of one IPv6 /64, and by the CF-Worker zone when Cloudflare names one, since many Workers share one egress /64.
type unnamedSweepDetector struct {
	logger  *slog.Logger
	titles  int
	window  time.Duration
	enforce bool
	now     func() time.Time
	mu      sync.Mutex
	callers map[string]*unnamedCaller
	pruned  time.Time
}

// unnamedCaller holds at most the detector's title threshold: past it the
// verdict is already "over", so a new title replaces the oldest one.
type unnamedCaller struct {
	// seen maps a title's hash to its latest sighting in unix nanoseconds.
	seen map[uint64]int64
	// order lists sightings oldest first; an entry is stale once seen holds a
	// later time for its title.
	order   []titleSighting
	last    int64
	flagged bool
}

type titleSighting struct {
	title uint64
	at    int64
}

// unnamedSweepMaxCallers bounds the detector's memory under an address flood.
const unnamedSweepMaxCallers = 20000

func newUnnamedSweepDetector(logger *slog.Logger) *unnamedSweepDetector {
	d := &unnamedSweepDetector{
		logger:  logger,
		titles:  envIntRange(logger, "XRDB_UNNAMED_SWEEP_TITLES", 120, 0, 10000),
		window:  time.Duration(envIntRange(logger, "XRDB_UNNAMED_SWEEP_WINDOW_MS", 60000, 1000, 600000)) * time.Millisecond,
		enforce: os.Getenv("XRDB_UNNAMED_SWEEP_ENFORCE") == "1",
		now:     time.Now,
		callers: map[string]*unnamedCaller{},
	}
	if d.titles > 0 {
		logger.Info("Watching callers with no user agent for a sweep's title rate",
			"titles", d.titles, "window_ms", d.window.Milliseconds(), "enforce", d.enforce)
	}
	return d
}

// workerZone is the CF-Worker header reduced to host-name characters, at most 100 of them.
func workerZone(header string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(header) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' {
			b.WriteRune(r)
			if b.Len() == 100 {
				break
			}
		}
	}
	return b.String()
}

// sweeping records one request for title from address (and the calling Worker's
// zone, if any) and reports whether that caller is past the sweep rate and should
// be paced as one.
func (d *unnamedSweepDetector) sweeping(address, worker, title string) bool {
	if d == nil || d.titles <= 0 || address == "" || title == "" {
		return false
	}
	worker = workerZone(worker)
	key := capAddressKey(address)
	if worker != "" {
		key += " worker=" + worker
	}
	now := d.now()
	at := now.UnixNano()
	h := fnv.New64a()
	h.Write([]byte(title))
	titleKey := h.Sum64()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pruneLocked(now)
	c := d.callers[key]
	if c == nil {
		if len(d.callers) >= unnamedSweepMaxCallers {
			return false
		}
		c = &unnamedCaller{seen: map[uint64]int64{}}
		d.callers[key] = c
	}
	c.last = at
	c.expire(at - d.window.Nanoseconds())
	prev, known := c.seen[titleKey]
	if !known && len(c.seen) >= d.titles {
		c.evictOldest()
	}
	c.seen[titleKey] = at
	if !known || prev != at {
		c.order = append(c.order, titleSighting{title: titleKey, at: at})
	}
	if len(c.order) > 2*d.titles {
		c.compact()
	}
	over := len(c.seen) >= d.titles
	if over && !c.flagged {
		d.logger.Warn("A caller with no user agent is asking at a sweep's rate",
			"address", capAddressKey(address), "worker", worker, "titles", len(c.seen), "window_ms", d.window.Milliseconds(), "paced_as_sweep", d.enforce)
	}
	if !over && c.flagged {
		d.logger.Info("A caller with no user agent dropped below the sweep rate", "address", capAddressKey(address), "worker", worker, "titles", len(c.seen))
	}
	c.flagged = over
	return over && d.enforce
}

// expire drops titles last seen before cutoff.
func (c *unnamedCaller) expire(cutoff int64) {
	for len(c.order) > 0 && c.order[0].at < cutoff {
		s := c.order[0]
		c.order = c.order[1:]
		if c.seen[s.title] == s.at {
			delete(c.seen, s.title)
		}
	}
}

// evictOldest drops the title whose latest sighting is the oldest.
func (c *unnamedCaller) evictOldest() {
	for len(c.order) > 0 {
		s := c.order[0]
		c.order = c.order[1:]
		if c.seen[s.title] == s.at {
			delete(c.seen, s.title)
			return
		}
	}
}

// compact drops stale sightings, leaving one entry per held title.
func (c *unnamedCaller) compact() {
	live := make([]titleSighting, 0, len(c.seen))
	for _, s := range c.order {
		if c.seen[s.title] == s.at {
			live = append(live, s)
		}
	}
	c.order = live
}

func (d *unnamedSweepDetector) pruneLocked(now time.Time) {
	if now.Sub(d.pruned) < d.window {
		return
	}
	d.pruned = now
	cutoff := now.UnixNano() - d.window.Nanoseconds()
	for key, c := range d.callers {
		if c.last < cutoff {
			delete(d.callers, key)
		}
	}
}

func envIntRange(logger *slog.Logger, name string, fallback, low, high int) int {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < low || v > high {
		logger.Warn("Ignored an out-of-range setting and used its default", "name", name, "value", raw, "default", fallback, "min", low, "max", high)
		return fallback
	}
	return v
}

// isTitleRender reports whether path asks for one title's image.
func isTitleRender(path string) bool {
	for _, prefix := range []string{"/poster/", "/backdrop/", "/logo/", "/thumbnail/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
