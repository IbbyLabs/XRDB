// Package quiethours holds heavy background jobs to a daily window of local time.
package quiethours

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

// Window is a daily span of wall-clock time. The zero value is unset and lets
// every job start whenever it falls due.
type Window struct {
	start, end int // minutes after midnight
	set        bool
}

// Parse reads HH:MM-HH:MM. An end earlier than the start wraps past midnight.
// Empty or blank input is the unset window.
func Parse(raw string) (Window, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Window{}, nil
	}
	from, to, ok := strings.Cut(raw, "-")
	if !ok {
		return Window{}, errors.New("want HH:MM-HH:MM")
	}
	start, err := parseClock(from)
	if err != nil {
		return Window{}, fmt.Errorf("start: %w", err)
	}
	end, err := parseClock(to)
	if err != nil {
		return Window{}, fmt.Errorf("end: %w", err)
	}
	if start == end {
		return Window{}, errors.New("the start and end are the same time")
	}
	return Window{start: start, end: end, set: true}, nil
}

func parseClock(s string) (int, error) {
	s = strings.TrimSpace(s)
	h, m, ok := strings.Cut(s, ":")
	if !ok || len(h) != 2 || len(m) != 2 || !digits(h) || !digits(m) {
		return 0, fmt.Errorf("%q is not HH:MM", s)
	}
	hh, _ := strconv.Atoi(h)
	mm, _ := strconv.Atoi(m)
	if hh > 23 || mm > 59 {
		return 0, fmt.Errorf("%q is not a time of day", s)
	}
	return hh*60 + mm, nil
}

func digits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// IsSet reports whether a window was configured.
func (w Window) IsSet() bool { return w.set }

// String is the window as HH:MM-HH:MM, or "off" when unset.
func (w Window) String() string {
	if !w.set {
		return "off"
	}
	return fmt.Sprintf("%02d:%02d-%02d:%02d", w.start/60, w.start%60, w.end/60, w.end%60)
}

// Contains reports whether t's wall-clock time falls inside the window. The
// start is inclusive and the end exclusive. An unset window contains every time.
func (w Window) Contains(t time.Time) bool {
	if !w.set {
		return true
	}
	m := t.Hour()*60 + t.Minute()
	if w.start < w.end {
		return m >= w.start && m < w.end
	}
	return m >= w.start || m < w.end
}

// NextStart is the first window start at or after t, in t's location. It is
// built from the calendar date rather than by adding 24 hours, so it stays on
// the wall-clock start across a daylight saving change. An unset window
// returns t.
func (w Window) NextStart(t time.Time) time.Time {
	if !w.set {
		return t
	}
	y, mo, d := t.Date()
	for i := 0; ; i++ {
		c := time.Date(y, mo, d+i, w.start/60, w.start%60, 0, 0, t.Location())
		if !c.Before(t) {
			return c
		}
	}
}

// Gate holds job starts to a window. The clock fields are optional and default
// to the real clock.
type Gate struct {
	Window    Window
	Logger    *slog.Logger
	Now       func() time.Time
	After     func(time.Duration) <-chan time.Time
	NewTicker func(time.Duration) (<-chan time.Time, func())
}

func (g Gate) now() time.Time {
	if g.Now != nil {
		return g.Now()
	}
	return time.Now()
}

func (g Gate) after(d time.Duration) <-chan time.Time {
	if g.After != nil {
		return g.After(d)
	}
	return time.After(d)
}

func (g Gate) ticker(d time.Duration) (<-chan time.Time, func()) {
	if g.NewTicker != nil {
		return g.NewTicker(d)
	}
	t := time.NewTicker(d)
	return t.C, t.Stop
}

func (g Gate) logger() *slog.Logger {
	if g.Logger != nil {
		return g.Logger
	}
	return slog.Default()
}

// Wait returns at once when the window is unset or open, otherwise at the next
// window start. waited reports a hold; ok is false when ctx ended first.
func (g Gate) Wait(ctx context.Context, job string) (waited, ok bool) {
	if !g.Window.set {
		return false, true
	}
	now := g.now()
	if g.Window.Contains(now) {
		return false, true
	}
	next := g.Window.NextStart(now)
	wait := next.Sub(now)
	g.logger().InfoContext(ctx, "Holding a background job until quiet hours begin",
		"job", job, "quiet_hours", g.Window.String(),
		"starts_at", next.Format(time.RFC3339), "wait", wait.Round(time.Second).String())
	select {
	case <-ctx.Done():
		return true, false
	case <-g.after(wait):
		return true, true
	}
}

// Every runs run each interval until ctx ends, and once first when atStart is
// set. Each run starts only inside the window; a run is never cut short at the
// window's end. The ticker starts after the first run, as an unset window
// always has.
func (g Gate) Every(ctx context.Context, every time.Duration, atStart bool, job string, run func()) {
	if atStart {
		if _, ok := g.Wait(ctx, job); !ok {
			return
		}
		if !g.Window.set {
			run()
		}
	}
	tick, stop := g.ticker(every)
	defer stop()
	if atStart && g.Window.set {
		run()
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick:
			waited, ok := g.Wait(ctx, job)
			if !ok {
				return
			}
			run()
			if waited {
				// A tick buffered during the hold would start a second run at once.
				select {
				case <-tick:
				default:
				}
			}
		}
	}
}
