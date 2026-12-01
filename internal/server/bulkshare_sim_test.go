package server

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// cpuModel is a processor-sharing CPU: each admitted render needs a fixed
// amount of CPU time, and while n renders run each progresses at
// min(1, cores/n) of wall time. It advances every millisecond and on each new
// job, and records how long demand exceeded the cores.
type cpuModel struct {
	cores float64
	mu    sync.Mutex
	jobs  map[*cpuJob]struct{}
	last  time.Time
	total time.Duration
	over  time.Duration
	load  float64 // integral of n/cores over wall time, in seconds
	stop  chan struct{}
	done  chan struct{}
}

type cpuJob struct {
	remaining float64 // nanoseconds of CPU still needed
	finished  chan struct{}
}

func newCPUModel(cores int) *cpuModel {
	c := &cpuModel{cores: float64(cores), jobs: map[*cpuJob]struct{}{}, last: time.Now(),
		stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(c.done)
		tick := time.NewTicker(time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-c.stop:
				return
			case <-tick.C:
				c.mu.Lock()
				c.advanceLocked()
				c.mu.Unlock()
			}
		}
	}()
	return c
}

func (c *cpuModel) advanceLocked() {
	now := time.Now()
	dt := now.Sub(c.last)
	c.last = now
	n := float64(len(c.jobs))
	c.total += dt
	if n > c.cores {
		c.over += dt
	}
	c.load += n / c.cores * dt.Seconds()
	if n == 0 {
		return
	}
	rate := 1.0
	if n > c.cores {
		rate = c.cores / n
	}
	for j := range c.jobs {
		j.remaining -= float64(dt) * rate
		if j.remaining <= 0 {
			close(j.finished)
			delete(c.jobs, j)
		}
	}
}

func (c *cpuModel) run(work time.Duration) {
	j := &cpuJob{remaining: float64(work), finished: make(chan struct{})}
	c.mu.Lock()
	c.advanceLocked()
	c.jobs[j] = struct{}{}
	c.mu.Unlock()
	<-j.finished
}

func (c *cpuModel) close() (overFrac, meanLoad float64) {
	close(c.stop)
	<-c.done
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.total <= 0 {
		return 0, 0
	}
	return float64(c.over) / float64(c.total), c.load / c.total.Seconds()
}

// contentionGate reproduces the contention-only cap for comparison: a key past
// its share is held only while another key waits below its own share.
type contentionGate struct {
	lim      *concurrencyLimiter
	share    int64
	mu       sync.Mutex
	inFlight map[string]int64
	waiting  map[string]int
}

func (g *contentionGate) starvedOthers(key string) bool {
	for k, w := range g.waiting {
		if k != key && w > 0 && g.inFlight[k] < g.share {
			return true
		}
	}
	return false
}

func (g *contentionGate) acquire(ctx context.Context, wait time.Duration, w int64, key string) bool {
	waitCtx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	g.mu.Lock()
	g.waiting[key]++
	g.mu.Unlock()
	defer func() { g.mu.Lock(); g.waiting[key]--; g.mu.Unlock() }()
	tick := time.NewTicker(bulkPollInterval)
	defer tick.Stop()
	for {
		g.mu.Lock()
		held := g.inFlight[key]
		blocked := held > 0 && held+w > g.share && g.starvedOthers(key)
		if !blocked && g.lim.sem.TryAcquire(w) {
			g.lim.held.Add(w)
			g.inFlight[key] += w
			g.mu.Unlock()
			return true
		}
		g.mu.Unlock()
		select {
		case <-waitCtx.Done():
			return false
		case <-tick.C:
		}
	}
}

func (g *contentionGate) release(key string, w int64) {
	g.mu.Lock()
	g.inFlight[key] -= w
	g.mu.Unlock()
	g.lim.release(w)
}

type shareSimResult struct {
	floodDone, floodShed, floodPeak int
	floodTotal                      time.Duration
	peopleShed                      int
	peopleP50, peopleP95            time.Duration
	otherShed                       int
	otherWaitP50, otherWaitP95      time.Duration
	cpuOverFrac, cpuMeanLoad        float64
}

func pct(ds []time.Duration, p float64) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	return ds[int(float64(len(ds)-1)*p)]
}

type simMode int

const (
	simOff simMode = iota
	simContention
	simAlways
)

// runShareSim drives a flood, four other configs and a stream of people through
// the limiter with renders run on cpuModel.
func runShareSim(t *testing.T, mode simMode) shareSimResult {
	t.Helper()
	const (
		capacity    = 32 * weightUnit // 32 posters
		percent     = 25
		cores       = 4
		work        = 10 * time.Millisecond // CPU per render
		floodN      = 1200
		floodSpread = 2 * time.Second
		otherKeys   = 4
		otherN      = 15
		peopleN     = 60
		bulkWait    = 1500 * time.Millisecond
		peopleWait  = 400 * time.Millisecond
		requestCap  = 15 * time.Second
	)
	lim := newConcurrencyLimiter(capacity)
	acquire := lim.acquireBulkFor
	release := lim.releaseFor
	switch mode {
	case simAlways:
		lim.setBulkShare(percent, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	case simContention:
		g := &contentionGate{lim: lim, share: capacity * percent / 100,
			inFlight: map[string]int64{}, waiting: map[string]int{}}
		acquire, release = g.acquire, g.release
	}
	cpu := newCPUModel(cores)

	var mu sync.Mutex
	var res shareSimResult
	var floodLive atomic.Int64
	var peopleLat, otherWaits []time.Duration
	var floodEnd time.Time

	bulk := func(key string, flood bool) {
		ctx, cancel := context.WithTimeout(context.Background(), requestCap)
		defer cancel()
		start := time.Now()
		ok := acquire(ctx, bulkWait, weightUnit, key)
		waited := time.Since(start)
		if ok {
			if flood {
				n := int(floodLive.Add(1))
				mu.Lock()
				res.floodPeak = max(res.floodPeak, n)
				mu.Unlock()
			}
			cpu.run(work)
			if flood {
				floodLive.Add(-1)
			}
			release(key, weightUnit)
		}
		mu.Lock()
		defer mu.Unlock()
		switch {
		case flood && ok:
			res.floodDone++
		case flood:
			res.floodShed++
		case ok:
			otherWaits = append(otherWaits, waited)
		default:
			res.otherShed++
		}
		if flood && time.Now().After(floodEnd) {
			floodEnd = time.Now()
		}
	}
	person := func() {
		ctx, cancel := context.WithTimeout(context.Background(), requestCap)
		defer cancel()
		start := time.Now()
		ok := lim.acquireWithin(ctx, peopleWait, weightUnit)
		if ok {
			cpu.run(work)
			lim.release(weightUnit)
		}
		mu.Lock()
		defer mu.Unlock()
		if ok {
			peopleLat = append(peopleLat, time.Since(start))
		} else {
			res.peopleShed++
		}
	}

	start := time.Now()
	var wg sync.WaitGroup
	for i := range floodN {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(floodSpread * time.Duration(i) / floodN)
			bulk("profile:flood", true)
		}()
	}
	for k := range otherKeys {
		for i := range otherN {
			wg.Add(1)
			go func() {
				defer wg.Done()
				time.Sleep(300*time.Millisecond + time.Duration(i*otherKeys+k)*25*time.Millisecond)
				bulk(fmt.Sprintf("profile:other%d", k), false)
			}()
		}
	}
	for i := range peopleN {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(200*time.Millisecond + time.Duration(i)*35*time.Millisecond)
			person()
		}()
	}
	wg.Wait()
	res.cpuOverFrac, res.cpuMeanLoad = cpu.close()
	res.floodTotal = floodEnd.Sub(start)
	res.peopleP50, res.peopleP95 = pct(peopleLat, 0.5), pct(peopleLat, 0.95)
	res.otherWaitP50, res.otherWaitP95 = pct(otherWaits, 0.5), pct(otherWaits, 0.95)
	if held, _ := lim.occupancy(); held != 0 {
		t.Errorf("budget still holds %d after the run", held)
	}
	return res
}

// One config floods the bulk queue while four others and a stream of people use
// a modelled 4-core box. Run with no share, a contention-only share and the
// always-on share.
func TestABulkFloodIsHeldToItsShare(t *testing.T) {
	if testing.Short() {
		t.Skip("simulates several seconds of a flood")
	}
	names := []string{"no share", "contention-only 25%", "always-on 25%"}
	var results [3]shareSimResult
	for m := range results {
		results[m] = runShareSim(t, simMode(m))
	}
	for m, r := range results {
		t.Logf("%-20s flood total %v done %d shed %d peak %d | people p50 %v p95 %v shed %d | others shed %d wait p50 %v p95 %v | cpu over 100%% %.0f%% of time, mean load %.0f%%",
			names[m], r.floodTotal.Round(time.Millisecond), r.floodDone, r.floodShed, r.floodPeak,
			r.peopleP50.Round(time.Millisecond), r.peopleP95.Round(time.Millisecond), r.peopleShed,
			r.otherShed, r.otherWaitP50.Round(time.Millisecond), r.otherWaitP95.Round(time.Millisecond),
			100*r.cpuOverFrac, 100*r.cpuMeanLoad)
	}
	always := results[simAlways]
	if always.floodPeak > 8 {
		t.Errorf("the flood peaked at %d renders with the share always on, want at most 8", always.floodPeak)
	}
	if always.peopleShed != 0 || always.otherShed != 0 {
		t.Errorf("with the share always on, %d people and %d other-config renders were shed", always.peopleShed, always.otherShed)
	}
	if always.peopleP95 >= results[simOff].peopleP95 {
		t.Errorf("people's p95 %v with the share always on is no better than %v without it", always.peopleP95, results[simOff].peopleP95)
	}
}
