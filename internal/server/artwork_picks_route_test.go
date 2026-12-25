package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"xrdb_rewrite/internal/config"
	"xrdb_rewrite/internal/profile"
)

const secondPick = `{"kind":"movie","tmdbId":"603","surface":"poster","source":"tmdb","url":"https://image.tmdb.org/t/p/original/b.jpg"}`

func send(h http.Handler, method, url, body, key string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	if key != "" {
		r.Header.Set("Authorization", key)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, r)
	return rr
}

func TestArtworkPicksNeedTheAPIKey(t *testing.T) {
	h := NewHandler("test", openTestStore(t), nil, nil, nil, config.Config{APIKey: "operator-key"})
	id := postProfile(t, h, `{"id":"v1","type":"poster","alias":"myalias","config":{"v":1}}`)
	body := `{"artworkPicks":[` + dunePick + `]}`
	for name, c := range map[string]struct {
		id, key string
		want    int
	}{
		"no key":          {id, "", http.StatusUnauthorized},
		"wrong key":       {id, "Bearer nope", http.StatusUnauthorized},
		"alias":           {"myalias", "", http.StatusUnauthorized},
		"no such profile": {"none", "", http.StatusUnauthorized},
		"right key":       {id, "Bearer operator-key", http.StatusOK},
	} {
		if got := send(h, "PUT", "/profile/"+c.id+"/artwork-picks", body, c.key).Code; got != c.want {
			t.Errorf("%s: status %d, want %d", name, got, c.want)
		}
	}
}

func TestChangingOnePickLeavesTheOthers(t *testing.T) {
	h := NewHandler("test", openTestStore(t), nil, nil, nil, config.Config{})
	id := postProfile(t, h, `{"id":"v4","type":"poster","config":{"v":1},"artworkPicks":[`+dunePick+`]}`)
	url := "/profile/" + id + "/artwork-picks"
	got := send(h, "PATCH", url, `{"set":[`+secondPick+`]}`, "")
	if body := got.Body.String(); got.Code != http.StatusOK || !strings.Contains(body, "693134") || !strings.Contains(body, `"603"`) {
		t.Errorf("adding: %d %s", got.Code, body)
	}
	got = send(h, "PATCH", url, `{"set":[`+strings.Replace(secondPick, "b.jpg", "c.jpg", 1)+`]}`, "")
	if body := got.Body.String(); strings.Contains(body, "b.jpg") || !strings.Contains(body, "c.jpg") || !strings.Contains(body, "693134") {
		t.Errorf("replacing: %s", body)
	}
	got = send(h, "PATCH", url, `{"remove":[{"kind":"movie","tmdbId":"693134","surface":"poster"}]}`, "")
	if body := got.Body.String(); strings.Contains(body, "693134") || !strings.Contains(body, "c.jpg") {
		t.Errorf("removing: %s", body)
	}
	if code := send(h, "PATCH", url, `{"set":[{"kind":"x"}]}`, "").Code; code != http.StatusBadRequest {
		t.Errorf("an invalid pick: %d", code)
	}
	if code := send(h, "PATCH", "/profile/none/artwork-picks", `{}`, "").Code; code != http.StatusNotFound {
		t.Errorf("no such profile: %d", code)
	}
	if code := send(h, "POST", url, `{}`, "").Code; code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d", code)
	}
}

func TestPicksChangedAtOnceAllStay(t *testing.T) {
	store := openTestStore(t)
	h := NewHandler("test", store, nil, nil, nil, config.Config{})
	id := postProfile(t, h, `{"id":"v5","type":"poster","config":{"v":1}}`)
	const tabs = 12
	var wg sync.WaitGroup
	for i := range tabs {
		wg.Go(func() {
			pick := strings.Replace(secondPick, `"603"`, `"`+strconv.Itoa(1000+i)+`"`, 1)
			if code := send(h, "PATCH", "/profile/"+id+"/artwork-picks", `{"set":[`+pick+`]}`, "").Code; code != http.StatusOK {
				t.Errorf("tab %d: status %d", i, code)
			}
		})
	}
	wg.Wait()
	p, err := store.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.ArtworkPicks) != tabs {
		t.Errorf("%d picks stayed, want %d", len(p.ArtworkPicks), tabs)
	}
}

func TestArtworkPicksWithoutAStoreAreUnavailable(t *testing.T) {
	h := NewHandler("test", nil, nil, nil, nil, config.Config{})
	if got := send(h, "PUT", "/profile/x/artwork-picks", `{}`, "").Code; got != http.StatusServiceUnavailable {
		t.Errorf("status %d", got)
	}
}

// gated holds its first Read until release closes.
type gated struct {
	r       io.Reader
	started chan struct{}
	release chan struct{}
	once    bool
}

func (g *gated) Read(p []byte) (int, error) {
	if !g.once {
		g.once = true
		close(g.started)
		<-g.release
	}
	return g.r.Read(p)
}

// picksAfterSlowUpdate saves picks while the body of a profile update is still arriving.
func picksAfterSlowUpdate(t *testing.T, start, during, update string) string {
	t.Helper()
	h := NewHandler("test", openTestStore(t), nil, nil, nil, config.Config{})
	id := postProfile(t, h, `{"id":"v2","type":"poster","config":{"v":1},"artworkPicks":`+start+`}`)
	g := &gated{r: strings.NewReader(update), started: make(chan struct{}), release: make(chan struct{})}
	done := make(chan struct{})
	go func() {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("PUT", "/profile/"+id, g))
		close(done)
	}()
	<-g.started
	send(h, "PUT", "/profile/"+id+"/artwork-picks", `{"artworkPicks":`+during+`}`, "")
	close(g.release)
	<-done
	return send(h, "GET", "/profile/"+id, "", "").Body.String()
}

func TestAProfileUpdateKeepsPicksSavedMeanwhile(t *testing.T) {
	one, two := "["+dunePick+"]", "["+dunePick+","+secondPick+"]"
	if got := picksAfterSlowUpdate(t, one, "[]", `{"config":{"v":2}}`); strings.Contains(got, "693134") {
		t.Errorf("a removed pick came back: %s", got)
	}
	if got := picksAfterSlowUpdate(t, one, two, `{"config":{"v":2}}`); !strings.Contains(got, "603") || !strings.Contains(got, `"v":2`) {
		t.Errorf("the second pick or the config is missing: %s", got)
	}
	if got := picksAfterSlowUpdate(t, "[]", one, `{"config":{"v":2},"artworkPicks":null}`); !strings.Contains(got, "693134") {
		t.Errorf("null cleared the picks: %s", got)
	}
	if got := picksAfterSlowUpdate(t, one, one, `{"config":{"v":2},"artworkPicks":[]}`); strings.Contains(got, "693134") {
		t.Errorf("an explicit clear was ignored: %s", got)
	}
}

func TestAnInvalidPickIsRefusedOnUpdate(t *testing.T) {
	store := openTestStore(t)
	h := NewHandler("test", store, nil, nil, nil, config.Config{})
	id := postProfile(t, h, `{"id":"v3","type":"poster","config":{"v":1}}`)
	pick := strings.Replace(dunePick, "image.tmdb.org", "evil.example", 1)
	if got := send(h, "PUT", "/profile/"+id, `{"config":{"v":2},"password":"long-enough-pass-1","artworkPicks":[`+pick+`]}`, "").Code; got != http.StatusBadRequest {
		t.Errorf("status %d", got)
	}
	p, err := store.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	p.ArtworkPicks = append(p.ArtworkPicks, profile.ArtworkPick{Kind: "x"})
	if err := store.ValidateUpdate(p); err == nil {
		t.Error("ValidateUpdate accepted an invalid pick")
	}
}

func TestCFWorkerIsReadOnlyFromCloudflare(t *testing.T) {
	for addr, want := range map[string]string{"203.0.113.1:1": "", "[2001:db8::1]:1": "", "172.64.0.9:1": "w.example"} {
		r := httptest.NewRequest("GET", "/poster/x.jpg", nil)
		r.RemoteAddr = addr
		r.Header.Set("CF-Worker", "w.example")
		r.Header.Set("X-Forwarded-For", "172.64.0.1")
		if got := callingWorker(r, proxyTrust{}); got != want {
			t.Errorf("%s: %q, want %q", addr, got, want)
		}
	}
}
