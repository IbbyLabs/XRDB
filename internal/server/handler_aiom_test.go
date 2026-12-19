package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"xrdb_rewrite/internal/config"
)

func fakeAIOM(t *testing.T, hits *atomic.Int32, loadError string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case loadError != "":
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error": loadError})
		case strings.HasPrefix(r.URL.Path, "/api/config/load/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "config": map[string]any{"language": "en"}})
		case strings.HasPrefix(r.URL.Path, "/api/config/update/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "installUrl": "https://aiom.example/manifest.json"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func postAIOMInstall(h http.Handler, base string) *httptest.ResponseRecorder {
	body := `{"baseUrl":"` + base + `","userUUID":"u","password":"p","posterUrlPattern":"https://xrdb.example/poster/{imdb_id}"}`
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/aiometadata/install", strings.NewReader(body)))
	return rr
}

func TestAIOMInstallRefusesPrivateAddressesByDefault(t *testing.T) {
	var hits atomic.Int32
	srv := fakeAIOM(t, &hits, "INTERNAL BANNER")
	h := NewHandler("test", nil, nil, nil, nil, config.Config{})

	rr := postAIOMInstall(h, srv.URL)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", rr.Code)
	}
	if hits.Load() != 0 {
		t.Errorf("the private address was reached %d times", hits.Load())
	}
	if strings.Contains(rr.Body.String(), "INTERNAL BANNER") {
		t.Errorf("a private service's answer was returned: %s", rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "XRDB_AIOM_ALLOW_PRIVATE") {
		t.Errorf("the refusal does not name the setting that lifts it: %s", rr.Body.String())
	}
}

func TestAIOMClientRefusesEveryPrivateDial(t *testing.T) {
	client := newAIOMClient(false)
	for _, target := range []string{"http://127.0.0.1:1/", "http://[::1]:1/", "http://10.0.0.1:1/", "http://169.254.169.254/"} {
		_, err := client.Get(target)
		if !errors.Is(err, errAIOMBlockedAddress) {
			t.Errorf("GET %s: err %v, want the private-address refusal", target, err)
		}
	}
}

func TestAIOMInstallReachesAPrivateInstanceWhenAllowed(t *testing.T) {
	var hits atomic.Int32
	srv := fakeAIOM(t, &hits, "")
	h := NewHandler("test", nil, nil, nil, nil, config.Config{AIOMAllowPrivate: true})

	rr := postAIOMInstall(h, srv.URL)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "aiom.example/manifest.json") {
		t.Fatalf("status %d body %s, want 200 with the install URL", rr.Code, rr.Body.String())
	}
	if hits.Load() != 2 {
		t.Errorf("AIOMetadata saw %d requests, want load and update", hits.Load())
	}
}

func TestAIOMInstallSetsTheLandscapePatternOnlyWhenSent(t *testing.T) {
	const kept = "https://mine.example/landscape/{imdb_id}"
	for sent, want := range map[string]string{"https://xrdb.example/backdrop/{imdb_id}": "https://xrdb.example/backdrop/{imdb_id}", "": kept} {
		var saved struct {
			Config map[string]any `json:"config"`
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/config/load/") {
				_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "config": map[string]any{"customLandscapeUrlPattern": kept}})
				return
			}
			if err := json.NewDecoder(r.Body).Decode(&saved); err != nil {
				t.Error(err)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "installUrl": "https://aiom.example/manifest.json"})
		}))
		h := NewHandler("test", nil, nil, nil, nil, config.Config{AIOMAllowPrivate: true})
		body, _ := json.Marshal(map[string]string{"baseUrl": srv.URL, "userUUID": "u", "password": "p",
			"posterUrlPattern": "https://xrdb.example/poster/{imdb_id}", "landscapeUrlPattern": sent})
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/aiometadata/install", strings.NewReader(string(body))))
		srv.Close()
		if rr.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
		}
		if got := saved.Config["customLandscapeUrlPattern"]; got != want {
			t.Errorf("sent %q: saved landscape pattern %v, want %q", sent, got, want)
		}
	}
}

func TestAIOMUpstreamErrorIsBounded(t *testing.T) {
	if got := upstreamError("", "fallback"); got != "fallback" {
		t.Errorf("empty message gave %q", got)
	}
	if got := upstreamError("bad\npassword\x00", "f"); got != "bad password" {
		t.Errorf("control characters kept: %q", got)
	}
	long := strings.Repeat("x", 500)
	if got := []rune(upstreamError(long, "f")); len(got) != aiomMaxErrorLength+1 {
		t.Errorf("long message is %d runes, want %d", len(got), aiomMaxErrorLength+1)
	}
}

func TestAIOMInstallRefusesPlainHTTPUnlessPrivateAllowed(t *testing.T) {
	h := NewHandler("test", nil, nil, nil, nil, config.Config{})
	rr := postAIOMInstall(h, "http://aiom.example.com")
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "https") {
		t.Errorf("status %d body %s, want 400 naming https", rr.Code, rr.Body.String())
	}
	if err := checkAIOMScheme("http://aiom.local:3232", true); err != nil {
		t.Errorf("plain http refused with private addresses allowed: %v", err)
	}
	if err := checkAIOMScheme("https://aiometadata.elfhosted.com", false); err != nil {
		t.Errorf("https refused: %v", err)
	}
}

func TestAIOMInstallIsRateLimitedPerClient(t *testing.T) {
	h := NewHandler("test", nil, nil, nil, nil, config.Config{})
	post := func(remote string) int {
		body := `{"baseUrl":"http://x.example","userUUID":"u","password":"p","posterUrlPattern":"p"}`
		req := httptest.NewRequest(http.MethodPost, "/api/aiometadata/install", strings.NewReader(body))
		req.RemoteAddr = remote
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr.Code
	}
	for i := 0; i < aiomInstallsPerWindow; i++ {
		if got := post("203.0.113.9:1000"); got == http.StatusTooManyRequests {
			t.Fatalf("request %d was limited early", i+1)
		}
	}
	if got := post("203.0.113.9:1001"); got != http.StatusTooManyRequests {
		t.Errorf("request over the limit got %d, want 429", got)
	}
	if got := post("203.0.113.10:1"); got == http.StatusTooManyRequests {
		t.Errorf("a different client was limited")
	}
}

// Every address in one IPv6 /64 shares an allowance, like the other caller limits.
func TestAIOMInstallLimitCoversTheWholeIPv6Slash64(t *testing.T) {
	h := NewHandler("test", nil, nil, nil, nil, config.Config{})
	post := func(remote string) int {
		body := `{"baseUrl":"http://x.example","userUUID":"u","password":"p","posterUrlPattern":"p"}`
		req := httptest.NewRequest(http.MethodPost, "/api/aiometadata/install", strings.NewReader(body))
		req.RemoteAddr = remote
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr.Code
	}
	for i := 0; i < aiomInstallsPerWindow; i++ {
		post("[2001:db8:1:2::" + strconv.FormatInt(int64(i+1), 16) + "]:1")
	}
	if got := post("[2001:db8:1:2::ffff]:1"); got != http.StatusTooManyRequests {
		t.Errorf("another address in the same /64 got %d, want 429", got)
	}
	if got := post("[2001:db8:1:3::1]:1"); got == http.StatusTooManyRequests {
		t.Errorf("an address in another /64 was limited")
	}
}

func TestAIOMClientRefusesAnHTTPRedirect(t *testing.T) {
	client := newAIOMClient(false)
	via := []*http.Request{httptest.NewRequest(http.MethodPost, "https://aiom.example/api/config/load", nil)}
	next := httptest.NewRequest(http.MethodPost, "http://aiom.example/api/config/load", nil)
	if err := client.CheckRedirect(next, via); err == nil {
		t.Errorf("an https to http redirect was followed")
	}
	next = httptest.NewRequest(http.MethodPost, "https://aiom2.example/api/config/load", nil)
	if err := client.CheckRedirect(next, via); err != nil {
		t.Errorf("an https redirect was refused: %v", err)
	}
	if err := newAIOMClient(true).CheckRedirect(httptest.NewRequest(http.MethodPost, "http://aiom.local/x", nil), via); err != nil {
		t.Errorf("with private addresses allowed, plain http stays allowed: %v", err)
	}
}
