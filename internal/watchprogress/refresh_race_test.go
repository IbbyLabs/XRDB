package watchprogress

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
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
