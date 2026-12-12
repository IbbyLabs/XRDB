package provider

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestABackgroundFetchWaitsWhileAPersonIsQueued(t *testing.T) {
	p := &pacer{interval: time.Second, maxWait: 4 * time.Second}
	first, _, _, err := p.reserve(CallerInteractive, 0, false, p.maxWait)
	if err != nil {
		t.Fatal(err)
	}
	second, _, _, err := p.reserve(CallerInteractive, 0, false, p.maxWait)
	if err != nil {
		t.Fatal(err)
	}

	_, _, _, err = p.reserveFor(CallerBulk, true, 0, false, p.maxWait)
	if !errors.Is(err, ErrPacerBacklog) {
		t.Fatalf("background reservation with people queued = %v, want ErrPacerBacklog", err)
	}
	if reason := HoldOutReason(err); reason != string(pacedByInteractiveWaiting) {
		t.Errorf("reason = %q, want %q", reason, pacedByInteractiveWaiting)
	}

	ctx := WithBackground(context.Background())
	if err := p.wait(ctx); !errors.Is(err, ErrPacerBacklog) {
		t.Fatalf("background wait with people queued = %v, want ErrPacerBacklog", err)
	}

	p.release(first)
	p.release(second)
	p.next = time.Time{}
	if _, _, _, err := p.reserveFor(CallerBulk, true, 0, false, p.maxWait); err != nil {
		t.Fatalf("background reservation with nobody queued = %v, want a slot", err)
	}
}

func TestABackgroundSlotGoesToAPersonEveryTime(t *testing.T) {
	p := &pacer{interval: time.Second, maxWait: time.Hour}
	if _, _, _, err := p.reserve(CallerBulk, 0, false, p.maxWait); err != nil {
		t.Fatal(err)
	}
	bg, _, _, err := p.reserveFor(CallerBulk, true, 0, false, p.maxWait)
	if err != nil {
		t.Fatal(err)
	}
	people := maxSlotYields + 2
	for i := 0; i < people; i++ {
		_, _, yielded, err := p.reserve(CallerInteractive, 0, false, p.maxWait)
		if err != nil {
			t.Fatalf("person %d: %v", i, err)
		}
		if !yielded {
			t.Fatalf("person %d queued behind a background fetch", i)
		}
	}
	if bg.yields != people {
		t.Errorf("background fetch yielded %d times, want %d", bg.yields, people)
	}
}

func TestABackgroundCallerNeverTakesASweepsSlot(t *testing.T) {
	p := &pacer{interval: time.Second, maxWait: time.Hour}
	for i := 0; i < 2; i++ {
		if _, _, _, err := p.reserve(CallerBulk, 0, false, p.maxWait); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, yielded, err := p.reserveFor(CallerBulk, true, 0, false, p.maxWait); err != nil || yielded {
		t.Errorf("background reservation yielded=%v err=%v, want the back of the queue", yielded, err)
	}
}

func TestTheBackgroundMarkGivesWayToALaterClass(t *testing.T) {
	ctx := WithBackground(context.Background())
	if !IsBackground(ctx) || CallerClassFrom(ctx) != CallerBulk {
		t.Fatal("WithBackground did not mark a bulk caller")
	}
	if IsBackground(WithCallerClass(ctx, CallerInteractive)) {
		t.Error("a batch carried for a person still read as background")
	}
	if IsBackground(context.Background()) {
		t.Error("an unmarked context read as background")
	}
}
