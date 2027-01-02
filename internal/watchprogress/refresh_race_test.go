package watchprogress

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"xrdb_rewrite/internal/profile"
)

func replica(st TokenStore, url string) *Service {
	return New(st, Options{ClientID: "client-id", ClientSecret: "s", RedirectURI: "r", APIBase: url, AuthBase: url, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

func dueStore() *memStore {
	st := newMemStore()
	st.auths["owner"] = &profile.TraktAuth{AccessToken: "access-1", RefreshToken: "refresh-1", ExpiresAt: time.Now().Add(time.Hour).Unix()}
	return st
}

func TestAServerCredentialErrorKeepsTheLink(t *testing.T) {
	for _, code := range []int{400, 401} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
			_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
		}))
		st := dueStore()
		s := replica(st, srv.URL)
		a, _ := st.TraktAuth("owner")
		_, _ = s.freshAuth(context.Background(), "owner", a, false)
		a, _ = st.TraktAuth("owner")
		if a.NeedsRelink {
			t.Errorf("%d invalid_client unlinked the profile", code)
		}
		srv.Close()
	}
}

func TestALostRefreshRaceKeepsTheLink(t *testing.T) {
	for name, c := range map[string]struct {
		n                    int
		okDelay, refuseDelay time.Duration
		never                bool
		wantRelink           bool
	}{"three replicas": {3, 50, 150, false, false}, "refusal first": {2, 150, 50, false, false}, "genuine refusal": {1, 0, 0, true, true}, "genuine, two": {2, 0, 0, true, true}} {
		var mu sync.Mutex
		used := c.never
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			first := !used
			used = true
			mu.Unlock()
			if first {
				time.Sleep(c.okDelay * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "access-2", "refresh_token": "refresh-2", "expires_in": 604800, "created_at": time.Now().Unix()})
				return
			}
			time.Sleep(c.refuseDelay * time.Millisecond)
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
		}))
		st := dueStore()
		a, _ := st.TraktAuth("owner")
		var wg sync.WaitGroup
		for range c.n {
			wg.Add(1)
			s := replica(st, srv.URL)
			go func() { defer wg.Done(); _, _ = s.freshAuth(context.Background(), "owner", a, false) }()
		}
		wg.Wait()
		if got, _ := st.TraktAuth("owner"); got.NeedsRelink != c.wantRelink {
			t.Errorf("%s: needsRelink=%v", name, got.NeedsRelink)
		}
		srv.Close()
	}
}

// changedFirst makes another writer's change just before the first edit lands.
type changedFirst struct {
	*memStore
	to   *profile.TraktAuth
	done bool
}

func (s *changedFirst) ChangeTraktAuth(id string, change func(*profile.TraktAuth) (*profile.TraktAuth, bool)) error {
	if !s.done {
		s.done = true
		_ = s.SetTraktAuth(id, s.to)
	}
	return s.memStore.ChangeTraktAuth(id, change)
}

func TestARefreshNeverUndoesAChangeMadeWhileItRan(t *testing.T) {
	refused := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
	}
	granted := func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "access-2", "refresh_token": "refresh-2", "expires_in": 604800, "created_at": time.Now().Unix()})
	}
	week := time.Now().Add(7 * 24 * time.Hour).Unix()
	relinked := &profile.TraktAuth{AccessToken: "access-9", RefreshToken: "refresh-9", ExpiresAt: week}
	linking := &profile.TraktAuth{AccessToken: "access-1", RefreshToken: "refresh-1", ExpiresAt: 1, DeviceCode: "device-1"}
	for name, c := range map[string]struct {
		trakt       http.HandlerFunc
		to          *profile.TraktAuth
		wantRefresh string
		wantRelink  bool
		wantDevice  string
		wantErr     bool
	}{
		"refused, another replica refreshed": {refused, relinked, "refresh-9", false, "", false},
		"refused, unlinked":                  {refused, nil, "", false, "", true},
		"refused, a new link was started":    {refused, linking, "", true, "device-1", true},
		"granted, linked again":              {granted, relinked, "refresh-9", false, "", false},
		"granted, unlinked":                  {granted, nil, "", false, "", true},
		"granted, a new link was started":    {granted, linking, "refresh-2", false, "device-1", false},
		"granted, another was refused":       {granted, &profile.TraktAuth{NeedsRelink: true}, "refresh-2", false, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			var revoked atomic.Int64
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/oauth/revoke" {
					revoked.Add(1)
					return
				}
				c.trakt(w, r)
			}))
			defer srv.Close()
			st := &changedFirst{memStore: dueStore(), to: c.to}
			a, _ := st.TraktAuth("owner")
			used, err := replica(st, srv.URL).freshAuth(context.Background(), "owner", a, false)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, want one: %v", err, c.wantErr)
			}
			if want := name == "granted, linked again" || name == "granted, unlinked"; (revoked.Load() == 1) != want {
				t.Errorf("revoked %d tokens, want the unused one given back: %v", revoked.Load(), want)
			}
			if err == nil && used.RefreshToken != c.wantRefresh {
				t.Errorf("used %q, want %q", used.RefreshToken, c.wantRefresh)
			}
			got, _ := st.TraktAuth("owner")
			if got == nil {
				got = &profile.TraktAuth{}
			}
			if got.RefreshToken != c.wantRefresh || got.NeedsRelink != c.wantRelink || got.DeviceCode != c.wantDevice {
				t.Errorf("stored %+v", *got)
			}
		})
	}
}

func TestMakingANewLinkKeepsATokenRefreshedMeanwhile(t *testing.T) {
	refreshed := &profile.TraktAuth{AccessToken: "access-2", RefreshToken: "refresh-2", DeviceCode: "device-1", DeviceExpiresAt: time.Now().Add(time.Hour).Unix()}
	for name, c := range map[string]struct {
		status     int
		body       string
		act        func(*Service) error
		wantDevice string
	}{
		"started": {200, `{"device_code":"device-2","user_code":"U","verification_url":"v","expires_in":600,"interval":5}`,
			func(s *Service) error { _, err := s.StartLink(context.Background(), "owner"); return err }, "device-2"},
		"slowed down": {429, `{}`, func(s *Service) error { _, err := s.PollLink(context.Background(), "owner"); return err }, "device-1"},
		"denied":      {418, `{}`, func(s *Service) error { _, err := s.PollLink(context.Background(), "owner"); return err }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(c.status)
				_, _ = w.Write([]byte(c.body))
			}))
			defer srv.Close()
			before := *refreshed
			before.AccessToken, before.RefreshToken = "access-1", "refresh-1"
			mem := newMemStore()
			mem.auths["owner"] = &before
			st := &changedFirst{memStore: mem, to: refreshed}
			if err := c.act(replica(st, srv.URL)); err != nil {
				t.Fatal(err)
			}
			if got, _ := st.TraktAuth("owner"); got.RefreshToken != "refresh-2" || got.DeviceCode != c.wantDevice {
				t.Errorf("stored %+v, want refresh-2 and device %q", *got, c.wantDevice)
			}
		})
	}
}

func TestAnApprovalIsStoredOnlyWhileItsCodeIsWaitedFor(t *testing.T) {
	hour := time.Now().Add(time.Hour).Unix()
	waiting := func(code string) *profile.TraktAuth {
		return &profile.TraktAuth{DeviceCode: code, DeviceExpiresAt: hour}
	}
	for name, c := range map[string]struct {
		to          *profile.TraktAuth
		wantState   string
		wantRefresh string
		wantDevice  string
		wantRevoked int64
	}{
		"still waiting":        {waiting("device-1"), LinkLinked, "refresh-2", "", 0},
		"unlinked":             {nil, LinkNone, "", "", 1},
		"a newer code started": {waiting("device-2"), LinkPending, "", "device-2", 1},
	} {
		t.Run(name, func(t *testing.T) {
			var revoked atomic.Int64
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/oauth/revoke" {
					revoked.Add(1)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "access-2", "refresh_token": "refresh-2", "expires_in": 604800, "created_at": time.Now().Unix()})
			}))
			defer srv.Close()
			mem := newMemStore()
			mem.auths["owner"] = waiting("device-1")
			st := &changedFirst{memStore: mem, to: c.to}
			state, err := replica(st, srv.URL).PollLink(context.Background(), "owner")
			if err != nil || state != c.wantState {
				t.Fatalf("state = %q, %v; want %q", state, err, c.wantState)
			}
			got, _ := st.TraktAuth("owner")
			if got == nil {
				got = &profile.TraktAuth{}
			}
			if got.RefreshToken != c.wantRefresh || got.DeviceCode != c.wantDevice || revoked.Load() != c.wantRevoked {
				t.Errorf("stored %+v with %d revoked", *got, revoked.Load())
			}
		})
	}
}

func TestACodeTradedInByAnotherReplicaIsStillWaitedFor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusConflict) }))
	defer srv.Close()
	st := newMemStore()
	st.auths["owner"] = &profile.TraktAuth{DeviceCode: "device-1", DeviceExpiresAt: time.Now().Add(time.Hour).Unix()}
	state, err := replica(st, srv.URL).PollLink(context.Background(), "owner")
	if got, _ := st.TraktAuth("owner"); err != nil || state != LinkPending || got.DeviceCode != "device-1" {
		t.Errorf("state = %q, %v, stored %+v; want the code kept for the replica that traded it in", state, err, got)
	}
}

// Two replicas refresh at once and Trakt gives both the same new pair.
func TestTheStoredTokenIsNeverRevoked(t *testing.T) {
	var revokedStored atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/revoke" {
			var b map[string]string
			_ = json.NewDecoder(r.Body).Decode(&b)
			if b["token"] == "access-2" {
				revokedStored.Add(1)
			}
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "access-2", "refresh_token": "refresh-2", "expires_in": 604800, "created_at": time.Now().Unix()})
	}))
	defer srv.Close()
	same := &profile.TraktAuth{AccessToken: "access-2", RefreshToken: "refresh-2", ExpiresAt: time.Now().Add(7 * 24 * time.Hour).Unix()}
	st := &changedFirst{memStore: dueStore(), to: same}
	a, _ := st.TraktAuth("owner")
	if _, err := replica(st, srv.URL).freshAuth(context.Background(), "owner", a, false); err != nil {
		t.Fatal(err)
	}
	if n := revokedStored.Load(); n != 0 {
		t.Errorf("revoked the token that is stored and in use, %d time(s)", n)
	}
}
