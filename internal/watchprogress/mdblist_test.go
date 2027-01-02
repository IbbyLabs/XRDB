package watchprogress

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeMDBList struct {
	mu       sync.Mutex
	calls    map[string]int
	status   int
	activity string
}

func newFakeMDBList(t *testing.T) (*fakeMDBList, *httptest.Server) {
	f := &fakeMDBList{calls: map[string]int{}, status: http.StatusOK, activity: `{"watched_at":"2026-12-01T00:00:00Z"}`}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *fakeMDBList) count(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[path]
}

func (f *fakeMDBList) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	q := r.URL.Query()
	f.calls[r.URL.Path+" "+q.Get("mediatype")]++
	if q.Get("apikey") != "owner-key" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if f.status != http.StatusOK {
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(f.status)
		return
	}
	body := ""
	switch r.URL.Path + " " + q.Get("mediatype") + " " + q.Get("cursor") {
	case "/sync/last_activities  ":
		body = f.activity
	case "/sync/playback  ":
		body = `[{"id":1,"progress":"42.70","progress_at_update":"42.70","runtime":148,"paused_at":"2026-11-20T10:00:00.000Z","type":"movie",
				"movie":{"title":"A","year":2010,"ids":{"imdb":"tt0000042","tmdb":42,"trakt":1,"mdblist":"8n"}},"episode":null,"show":null,"tvdb":null},
			{"id":2,"progress":"50.00","paused_at":"2026-11-20T10:00:00.000Z","type":"episode","movie":null,
				"episode":{"season":1,"number":2,"ids":{"tmdb":1}},"show":{"ids":{"imdb":"tt0000200"}}},
			{"type":"movie","progress":33,"paused_at":"2026-11-20T10:00:00Z","movie":{"ids":{"imdbid":"tt0000043","tmdbid":43}}},
			{"type":"movie","progress":null,"paused_at":null,"movie":{"ids":{"imdb":"tt0000044"}}}]`
	case "/sync/watched movie ":
		body = `{"movies":[{"last_watched_at":"2026-10-01T10:00:00Z","movie":{"ids":{"imdb":"tt0000100","tmdb":"100"}}}],"pagination":{"next_cursor":"p2"}}`
	case "/sync/watched movie p2":
		body = `{"movies":[{"last_watched_at":null,"movie":{"ids":{"imdb":null,"tmdb":101}}}],"pagination":{"next_cursor":null}}`
	case "/sync/watched show ":
		body = `{"shows":[{"last_watched_at":"2026-10-01T10:00:00Z","show":{"ids":{"imdb":"tt0000200","tmdb":200,"tvdb":2000},"total_aired_episodes":8,"watched_episodes":2}},
			{"last_watched_at":"2026-10-01T10:00:00Z","total_aired_episodes":"10","watched_episodes":"10","show":{"ids":{"imdb":"tt0000201"}}},
			{"last_watched_at":"2026-10-01T10:00:00Z","show":{"ids":{"imdb":"tt0000202"},"total_aired_episodes":null,"watched_episodes":null}}],"pagination":{}}`
	default:
		http.NotFound(w, r)
		return
	}
	_, _ = w.Write([]byte(body))
}

func mdblistService(t *testing.T, srv *httptest.Server) (*Service, *clock, *lockedBuffer) {
	t.Helper()
	s, c, logs := newTestService(t, srv, newMemStore())
	s.client.ClientID = ""
	s.mdblist.APIBase = srv.URL
	return s, c, logs
}

var mdblistOwner = Owner{ProfileID: "owner", Source: SourceMDBList, MDBListKey: "owner-key"}

func TestMDBListGivesMoviesAndSeries(t *testing.T) {
	_, srv := newFakeMDBList(t)
	s, _, _ := mdblistService(t, srv)
	for _, c := range []struct {
		id, ct string
		want   int
	}{
		{"tt0000042", "movie", 42}, {"tmdb:movie:42", "", 42}, {"tt0000043", "movie", 33}, {"tt0000044", "movie", 0}, {"tt0000100", "movie", 100}, {"tmdb:100", "movie", 100},
		{"tmdb:movie:101", "", 100}, {"tt0000200", "series", 25}, {"tvdb:2000", "", 25}, {"tt0000201", "series", 100},
		{"tt0000202", "series", 0}, {"tt0000999", "", 0},
	} {
		if got := s.Percent(context.Background(), mdblistOwner, c.id, c.ct); got != c.want {
			t.Errorf("Percent(%q, %q) = %d, want %d", c.id, c.ct, got, c.want)
		}
	}
}

func TestMDBListNeedsTheOwnersKeyAndNoTraktSetup(t *testing.T) {
	f, srv := newFakeMDBList(t)
	s, _, _ := mdblistService(t, srv)
	if got := s.Percent(context.Background(), Owner{ProfileID: "owner", Source: SourceMDBList}, "tt0000042", ""); got != 0 {
		t.Errorf("a profile with no key reads %d", got)
	}
	if n := f.count("/sync/last_activities "); n != 0 {
		t.Errorf("asked MDBList %d times with no key", n)
	}
}

func TestMDBListSpendsOneRequestWhenNothingChanged(t *testing.T) {
	f, srv := newFakeMDBList(t)
	s, c, _ := mdblistService(t, srv)
	s.Percent(context.Background(), mdblistOwner, "tt0000042", "")
	c.advance(mdblistCacheTTL + time.Second)
	if got := s.Percent(context.Background(), mdblistOwner, "tt0000042", ""); got != 42 {
		t.Errorf("got %d, want 42", got)
	}
	if a, p := f.count("/sync/last_activities "), f.count("/sync/playback "); a != 2 || p != 1 {
		t.Errorf("activity read %d times and playback %d, want 2 and 1", a, p)
	}
}

func TestARefusedMDBListKeyDrawsNoBarAndLeaksNothing(t *testing.T) {
	f, srv := newFakeMDBList(t)
	s, _, logs := mdblistService(t, srv)
	bad := Owner{ProfileID: "owner", Source: SourceMDBList, MDBListKey: "wrong-key"}
	for i := 0; i < 3; i++ {
		if got := s.Percent(context.Background(), bad, "tt0000042", ""); got != 0 {
			t.Fatalf("got %d", got)
		}
	}
	if n := f.count("/sync/last_activities "); n != 1 {
		t.Errorf("a refused key was tried %d times", n)
	}
	if out := logs.String(); !strings.Contains(out, "MDBList refused a profile's API key") || strings.Contains(out, "wrong-key") {
		t.Errorf("logs: %s", out)
	}
	// A corrected key is a new owner key, so it is read at once.
	if got := s.Percent(context.Background(), mdblistOwner, "tt0000042", ""); got != 42 {
		t.Errorf("a corrected key reads %d, want 42", got)
	}
}

func TestMDBListRateLimitIsWaitedOutAndTheKeyStaysOutOfErrors(t *testing.T) {
	f, srv := newFakeMDBList(t)
	s, c, logs := mdblistService(t, srv)
	s.Percent(context.Background(), mdblistOwner, "tt0000042", "")
	f.mu.Lock()
	f.status = http.StatusTooManyRequests
	f.mu.Unlock()
	c.advance(mdblistCacheTTL + time.Second)
	for i := 0; i < 3; i++ {
		if got := s.Percent(context.Background(), mdblistOwner, "tt0000042", ""); got != 42 {
			t.Fatalf("while limited the bar reads %d, want the last 42", got)
		}
	}
	c.advance(50 * time.Minute)
	s.Percent(context.Background(), mdblistOwner, "tt0000042", "")
	if n := f.count("/sync/last_activities "); n != 2 {
		t.Errorf("asked %d times inside Retry-After, want 2", n)
	}
	srv.Close()
	c.advance(time.Hour)
	s.Percent(context.Background(), mdblistOwner, "tt0000042", "")
	if strings.Contains(logs.String(), "owner-key") {
		t.Errorf("the key reached the logs: %s", logs.String())
	}
}
