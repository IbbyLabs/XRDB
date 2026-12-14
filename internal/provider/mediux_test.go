package provider

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func mediuxServer(t *testing.T, routes map[string]func(http.ResponseWriter)) (*MediUX, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.RawQuery != "" {
			t.Errorf("query string sent: %s", r.URL)
		}
		if h, ok := routes[r.URL.Path]; ok {
			h(w)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"data":null,"error":{"code":"route.invalid","message":"The requested API route is not valid."}}`))
	}))
	t.Cleanup(srv.Close)
	m := NewMediUX()
	m.baseURL = srv.URL
	m.imageBase = "https://img.test"
	return m, &calls
}

func redirectTo(loc string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Location", loc)
		w.WriteHeader(http.StatusFound)
	}
}

func body(s string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) { _, _ = w.Write([]byte(s)) }
}

const mediuxSets = `{"data":[{"id":1,"downloadCount":3},{"id":2,"downloadCount":40},{"id":3,"downloadCount":9}]}`

const mediuxAssetList = `{"data":{
	"posters":[{"id":"p1","extension":"png","set":{"kind":"movieSet","id":1}},{"id":"p2","extension":"jpg","set":{"kind":"movieSet","id":2}}],
	"backdrops":[{"id":"b3","extension":"jpg","set":{"kind":"movieSet","id":3}},{"id":"b0","extension":"jpg","set":null}]}}`

func TestMediUXPicksTheMostDownloadedSetPerImage(t *testing.T) {
	m, _ := mediuxServer(t, map[string]func(http.ResponseWriter){
		"/movies/tmdb/603":   redirectTo("/movies/603"),
		"/movies/603/sets":   body(mediuxSets),
		"/movies/603/assets": body(mediuxAssetList),
	})
	meta, err := m.FetchArtwork(context.Background(), "movie", "603", ArtworkOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if meta.PosterURL != "https://img.test/assets/jpg/p2.jpg" {
		t.Errorf("poster = %q", meta.PosterURL)
	}
	if meta.BackdropURL != "https://img.test/assets/jpg/b3.jpg" {
		t.Errorf("backdrop = %q", meta.BackdropURL)
	}
}

func TestMediUXFollowsTheLookupToItsOwnID(t *testing.T) {
	m, _ := mediuxServer(t, map[string]func(http.ResponseWriter){
		"/shows/tmdb/1396":    redirectTo("https://api.example/shows/77"),
		"/shows/77/sets":      body(mediuxSets),
		"/shows/77/assets":    body(mediuxAssetList),
		"/movies/tmdb/1396":   redirectTo("/movies/1396"),
		"/movies/1396/sets":   body(`{"data":[]}`),
		"/movies/1396/assets": body(`{"data":{"posters":[],"backdrops":[]}}`),
	})
	meta, err := m.FetchArtwork(context.Background(), "series", "1396", ArtworkOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if meta.PosterURL != "https://img.test/assets/jpg/p2.jpg" {
		t.Errorf("poster = %q", meta.PosterURL)
	}
}

func TestMediUXHoldsAnswersSoRepeatsStayOffTheAPI(t *testing.T) {
	m, calls := mediuxServer(t, map[string]func(http.ResponseWriter){
		"/movies/tmdb/603":   redirectTo("/movies/603"),
		"/movies/603/sets":   body(mediuxSets),
		"/movies/603/assets": body(mediuxAssetList),
	})
	for i := 0; i < 4; i++ {
		meta, err := m.FetchArtwork(context.Background(), "movie", "603", ArtworkOptions{})
		if err != nil {
			t.Fatal(err)
		}
		meta.PosterURL = "changed"
	}
	if got := calls.Load(); got != 3 {
		t.Errorf("requests = %d, want 3", got)
	}
}

func TestMediUXUnknownTitleIsNotFoundAndHeld(t *testing.T) {
	m, calls := mediuxServer(t, map[string]func(http.ResponseWriter){
		"/movies/tmdb/9": func(w http.ResponseWriter) { w.WriteHeader(http.StatusNotFound) },
	})
	for i := 0; i < 2; i++ {
		_, err := m.FetchArtwork(context.Background(), "movie", "9", ArtworkOptions{})
		if !IsNotFound(err) || RecordsAgainstHealth(err) {
			t.Fatalf("err = %v, want a not-found that spares health", err)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestMediUXRateLimitCarriesRetryAfter(t *testing.T) {
	m, _ := mediuxServer(t, map[string]func(http.ResponseWriter){
		"/movies/tmdb/603": func(w http.ResponseWriter) {
			w.Header().Set("Retry-After", "10")
			w.WriteHeader(http.StatusTooManyRequests)
		},
	})
	_, err := m.FetchArtwork(context.Background(), "movie", "603", ArtworkOptions{})
	var rl *RateLimitError
	if !errors.As(err, &rl) || rl.RetryAfter.Seconds() != 10 {
		t.Fatalf("err = %v, want a rate limit with a 10s wait", err)
	}
}

func TestMediUXServerFaultCounts(t *testing.T) {
	m, _ := mediuxServer(t, map[string]func(http.ResponseWriter){
		"/movies/tmdb/603": redirectTo("/movies/603"),
		"/movies/603/sets": func(w http.ResponseWriter) { w.WriteHeader(http.StatusInternalServerError) },
	})
	_, err := m.FetchArtwork(context.Background(), "movie", "603", ArtworkOptions{})
	if err == nil || !RecordsAgainstHealth(err) {
		t.Fatalf("err = %v, want a fault that counts against health", err)
	}
}

func TestMediUXNeedsANumericID(t *testing.T) {
	m, calls := mediuxServer(t, nil)
	if _, err := m.FetchArtwork(context.Background(), "movie", "tt0133093", ArtworkOptions{}); !IsNotFound(err) {
		t.Errorf("err = %v, want not-found", err)
	}
	if calls.Load() != 0 {
		t.Error("a tt-id reached MediUX")
	}
}
