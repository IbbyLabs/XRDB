package provider

import "context"

type backgroundKey struct{}

// pacedByInteractiveWaiting is the refusal reason for a background fetch that
// found a caller who is not a sweep already queued.
const pacedByInteractiveWaiting pacedBy = "interactive_waiting"

// WithBackground marks a fetch nobody is waiting on. It runs as a sweep, and the
// pacer gives it a slot only while no other caller is queued.
func WithBackground(ctx context.Context) context.Context {
	return context.WithValue(WithCallerClass(ctx, CallerBulk), backgroundKey{}, true)
}

// IsBackground reports whether ctx is a background fetch. A later caller class
// other than bulk overrides the mark.
func IsBackground(ctx context.Context) bool {
	marked, _ := ctx.Value(backgroundKey{}).(bool)
	return marked && CallerClassFrom(ctx) == CallerBulk
}

// interactiveWaitingLocked reports whether a caller who is not a sweep holds a
// place in the queue.
func (p *pacer) interactiveWaitingLocked() bool {
	for _, r := range p.pending {
		if !r.bulk {
			return true
		}
	}
	return false
}
