package provider

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const parkTestSource = "parktest"
const parkTestKey = "fixture-owner-k-aaaa" // gitleaks:allow

type parkFixture struct {
	hits   atomic.Int64
	status atomic.Int64
	retry  atomic.Value
	srv    *httptest.Server
	client *http.Client
	logs   *syncBuffer
	now    time.Time
	nowMu  sync.Mutex
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func newParkFixture(t *testing.T) *parkFixture {
	t.Helper()
	f := &parkFixture{now: time.Date(2026, 12, 6, 11, 28, 0, 0, time.UTC)}
	f.status.Store(http.StatusTooManyRequests)
	f.retry.Store("45060")
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		if code := int(f.status.Load()); code != http.StatusOK {
			w.Header().Set("Retry-After", f.retry.Load().(string))
			w.WriteHeader(code)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(f.srv.Close)

	parks := newOwnerKeyParking()
	parks.now = func() time.Time {
		f.nowMu.Lock()
		defer f.nowMu.Unlock()
		return f.now
	}
	prev := ownerParks
	ownerParks = parks
	t.Cleanup(func() { ownerParks = prev })

	f.logs = &syncBuffer{}
	logger := slog.New(slog.NewJSONHandler(f.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	f.client = &http.Client{Transport: &throttledTransport{
		source: parkTestSource,
		policy: RateLimit{MaxRetries: 2, MaxRetryWait: time.Second},
		pacer:  &pacer{source: parkTestSource},
		logger: logger,
	}}
	return f
}

func (f *parkFixture) advance(d time.Duration) {
	f.nowMu.Lock()
	f.now = f.now.Add(d)
	f.nowMu.Unlock()
}

func (f *parkFixture) get(t *testing.T, ctx context.Context) error {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.srv.URL+"/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := f.client.Do(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	return err
}

func ownerCtx() context.Context {
	return WithKeys(WithCallerClass(context.Background(), CallerInteractive),
		map[string]string{parkTestSource: parkTestKey})
}

func TestAParkedOwnerKeyIsNotSentUpstream(t *testing.T) {
	f := newParkFixture(t)
	ctx := ownerCtx()

	var rl *RateLimitError
	if err := f.get(t, ctx); !errors.As(err, &rl) {
		t.Fatalf("first refusal = %v, want a RateLimitError", err)
	}
	for i := 0; i < 3; i++ {
		err := f.get(t, ctx)
		if !errors.Is(err, ErrOwnerKeyParked) {
			t.Fatalf("call %d on a parked key = %v, want ErrOwnerKeyParked", i, err)
		}
		if gate := HoldOutGate(err); gate != GateCooldown {
			t.Errorf("gate = %q, want %q", gate, GateCooldown)
		}
		if reason := HoldOutReason(err); reason != string(pacedByOwnerKeyParked) {
			t.Errorf("reason = %q, want %q", reason, pacedByOwnerKeyParked)
		}
		if RecordsAgainstHealth(err) {
			t.Error("a parked owner key counted against the source's health")
		}
	}
	if got := f.hits.Load(); got != 1 {
		t.Errorf("upstream saw %d requests, want 1: a parked key must not be sent", got)
	}
}

func TestAParkedOwnerKeyIsReleasedAtTheResetTime(t *testing.T) {
	f := newParkFixture(t)
	ctx := ownerCtx()

	_ = f.get(t, ctx)
	f.status.Store(http.StatusOK)

	f.advance(45060*time.Second - time.Second)
	if err := f.get(t, ctx); !errors.Is(err, ErrOwnerKeyParked) {
		t.Fatalf("a second before the reset = %v, want still parked", err)
	}
	f.advance(time.Second)
	if err := f.get(t, ctx); err != nil {
		t.Fatalf("at the reset = %v, want the key sent again", err)
	}
	if got := f.hits.Load(); got != 2 {
		t.Errorf("upstream saw %d requests, want 2", got)
	}
}

func TestASharedKeyIsNeverParked(t *testing.T) {
	f := newParkFixture(t)
	ctx := WithCallerClass(context.Background(), CallerInteractive)

	for i := 0; i < 3; i++ {
		if err := f.get(t, ctx); errors.Is(err, ErrOwnerKeyParked) {
			t.Fatalf("call %d on the shared key was parked", i)
		}
	}
	if got := f.hits.Load(); got != 3 {
		t.Errorf("upstream saw %d requests, want 3", got)
	}
	if n := len(ownerParks.until); n != 0 {
		t.Errorf("%d keys parked, want none", n)
	}
	if strings.Contains(f.logs.String(), "is parked") {
		t.Error("a shared key refusal logged a parking")
	}
}

func TestAShortRetryAfterDoesNotParkAnOwnerKey(t *testing.T) {
	f := newParkFixture(t)
	f.retry.Store("1800")
	ctx := ownerCtx()

	_ = f.get(t, ctx)
	if err := f.get(t, ctx); errors.Is(err, ErrOwnerKeyParked) {
		t.Fatal("a 30 minute Retry-After parked the key")
	}
	if got := f.hits.Load(); got != 2 {
		t.Errorf("upstream saw %d requests, want 2", got)
	}
}

func TestParkingIsLoggedOnceWithOnlyAFingerprint(t *testing.T) {
	f := newParkFixture(t)
	ctx := ownerCtx()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = f.get(t, ctx)
		}()
	}
	wg.Wait()
	_ = f.get(t, ctx)

	logs := f.logs.String()
	if n := strings.Count(logs, "is parked until then"); n != 1 {
		t.Errorf("parking logged %d times, want once:\n%s", n, logs)
	}
	if strings.Contains(logs, parkTestKey) {
		t.Error("the owner's key reached the log")
	}
	var line string
	for _, l := range strings.Split(logs, "\n") {
		if strings.Contains(l, "is parked until then") {
			line = l
		}
	}
	for _, want := range []string{`"level":"WARN"`, `"source":"` + parkTestSource + `"`,
		`"key_fingerprint":"` + keyFingerprint(parkTestKey) + `"`, `"until":"2026-12-06T23:59:00Z"`} {
		if !strings.Contains(line, want) {
			t.Errorf("parking line lacks %s:\n%s", want, line)
		}
	}
}

func TestOwnerKeyParkingIsKeyedByFingerprint(t *testing.T) {
	k := newOwnerKeyParking()
	until := time.Now().Add(2 * time.Hour)
	if !k.park("mdblist", parkTestKey, until) {
		t.Fatal("first park reported already parked")
	}
	if k.park("mdblist", parkTestKey, until) {
		t.Error("second park reported a new parking")
	}
	for id := range k.until {
		if strings.Contains(id, parkTestKey) {
			t.Errorf("parking id %q holds the key", id)
		}
	}
	if _, parked := k.parkedUntil("omdb", parkTestKey); parked {
		t.Error("parking one source parked the same key on another")
	}
	if _, parked := k.parkedUntil("mdblist", "another-key"); parked {
		t.Error("parking one key parked another")
	}
}
