package provider

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// OutageChecker is a source that can be asked whether it is answering at all.
// Failures on it pause the source only once that check fails too.
type OutageChecker interface {
	CheckAnswering(ctx context.Context) error
}

const (
	outageCheckTimeout = 5 * time.Second
	// outageUnansweredMax is how many failures in a row, with no title answered
	// between them, pause a source without asking the check again.
	outageUnansweredMax = 20
)

type outageCheck struct {
	run     func(context.Context) error
	running bool
	// class is the widest caller class whose failures are waiting on the check.
	class CallerClass
}

// SetOutageCheck makes source's failure breaker wait for run to fail as well.
func (h *HealthTracker) SetOutageCheck(source string, run func(context.Context) error) {
	if h == nil || run == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.checks == nil {
		h.checks = map[string]*outageCheck{}
	}
	h.checks[source] = &outageCheck{run: run}
}

// countFailureLocked adds one failure to the source's runs of them.
func (st *sourceState) countFailureLocked(now time.Time) {
	if st.consecutiveFail == 0 {
		st.failStreakStart = now
	}
	if st.unanswered == 0 {
		st.unansweredSince = now
	}
	st.consecutiveFail++
	st.unanswered++
}

// settleStreakLocked holds the source out if its failures call for it, and
// reports whether it did. A source with an outage check waits for that instead
// when checkable. Called with h.mu held, and not while class is held out.
func (h *HealthTracker) settleStreakLocked(source string, st *sourceState, class CallerClass, checkable bool) bool {
	now, c := h.clock(), h.checks[source]
	if c != nil && st.unanswered >= outageUnansweredMax && now.Sub(st.unansweredSince) >= failureBreakerSpan {
		return h.tripLocked(st, class)
	}
	if !st.breakerDueLocked(now) {
		return false
	}
	if c == nil || !checkable {
		return h.tripLocked(st, class)
	}
	if c.running {
		if class == CallerInteractive {
			c.class = class
		}
		return false
	}
	c.running, c.class = true, class
	go h.settleCheck(source, c)
	return false
}

func (h *HealthTracker) settleCheck(source string, c *outageCheck) {
	ctx, cancel := context.WithTimeout(WithBackground(context.Background()), outageCheckTimeout)
	defer cancel()
	started := time.Now()
	err := runOutageCheck(ctx, c.run)
	took := time.Since(started).Milliseconds()

	h.mu.Lock()
	st, class := h.stateLocked(source), c.class
	c.running = false
	failures := st.consecutiveFail
	// Answered, held out while the check ran, or refused by our own queue: the
	// check decides nothing.
	if !st.breakerDueLocked(h.clock()) || h.clock().Before(st.cooldownUntil[class]) || GateIsOurOwn(HoldOutGate(err)) {
		h.mu.Unlock()
		return
	}
	held := false
	if err == nil {
		st.clearStreakLocked()
	} else {
		held = h.tripLocked(st, class)
	}
	h.mu.Unlock()

	switch {
	case err == nil:
		slog.Default().Info("A ratings source is answering, so its recent failures belong to slow titles and it is not paused",
			"source", source, "cause", "slow_titles", "failures", failures, "check_ms", took)
	case held:
		slog.Default().Warn("A ratings source is failing and is held out until it recovers",
			"source", source, "cause", "outage", "gate", GateFailureBreaker,
			"caller_class", class.String(), "failures", failures, "check_ms", took, "error", err)
	}
}

// runOutageCheck treats any answer about the title as the source answering.
func runOutageCheck(ctx context.Context, run func(context.Context) error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			slog.Default().Error("A ratings source's outage check panicked", "panic", v)
			err = errors.New("outage check panicked")
		}
	}()
	if err = run(ctx); IsNotFound(err) {
		return nil
	}
	return err
}

// tripLocked holds the source out for class and reports whether that lengthened
// a hold. Called with h.mu held.
func (h *HealthTracker) tripLocked(st *sourceState, class CallerClass) bool {
	// Each hold that ends in another round of failures doubles the next one, up
	// to maxCooldown. An answer resets it.
	wait := min(failureCooldown<<min(st.breakerTrips, failureBackoffShifts), maxCooldown)
	if !st.holdLocked(class, h.clock().Add(wait), CooldownFailureBreaker) {
		return false
	}
	st.cooldowns++
	st.breakerTrips++
	return true
}

// holdLocked holds the source out until until. A refusal a sweep provoked holds
// sweeps; one a person hit holds everyone. TreatedAsBulk decides which classes
// count as a sweep.
func (st *sourceState) holdLocked(class CallerClass, until time.Time, reason string) bool {
	set := false
	for c := CallerClass(0); int(c) < callerClassCount; c++ {
		if class != CallerInteractive && !TreatedAsBulk(c) {
			continue
		}
		if until.After(st.cooldownUntil[c]) {
			st.cooldownUntil[c] = until
			st.cooldownReason[c] = reason
			set = true
		}
	}
	return set
}

// clearStreakLocked forgets the current run of failures. Holds in force stand.
func (st *sourceState) clearStreakLocked() {
	st.consecutiveFail = 0
	st.failStreakStart = time.Time{}
	st.breakerTrips = 0
}
