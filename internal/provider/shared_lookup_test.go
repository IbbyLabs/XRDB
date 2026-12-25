package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOneCallerLeavingDoesNotFailASharedMediUXLookup(t *testing.T) {
	for _, stage := range []string{"/movies/tmdb/603", "/movies/603/sets", "/movies/603/assets"} {
		in, gate := make(chan struct{}, 9), make(chan struct{})
		r := map[string]func(http.ResponseWriter){"/movies/tmdb/603": redirectTo("/movies/603"), "/movies/603/sets": body(mediuxSets), "/movies/603/assets": body(mediuxAssetList)}
		inner := r[stage]
		r[stage] = func(w http.ResponseWriter) { in <- struct{}{}; <-gate; inner(w) }
		m, _ := mediuxServer(t, r)
		lead, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
		go func() { _, _ = m.FetchArtwork(lead, "movie", "603", ArtworkOptions{}) }()
		<-in
		res := make(chan error, 2)
		for range 2 {
			go func() { _, err := m.FetchArtwork(context.Background(), "movie", "603", ArtworkOptions{}); res <- err }()
		}
		time.Sleep(150 * time.Millisecond)
		cancel()
		close(gate)
		for range 2 {
			if err := <-res; err != nil {
				t.Errorf("%s: %v", stage, err)
			}
		}
	}
}

func TestAMediUXCallerIsNotHeldPastItsDeadline(t *testing.T) {
	gate := make(chan struct{})
	m, _ := mediuxServer(t, map[string]func(http.ResponseWriter){
		"/movies/tmdb/603":   func(w http.ResponseWriter) { <-gate; redirectTo("/movies/603")(w) },
		"/movies/603/sets":   body(mediuxSets),
		"/movies/603/assets": body(mediuxAssetList),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := m.FetchArtwork(ctx, "movie", "603", ArtworkOptions{}); done <- err }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v, want the caller's deadline", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("the caller waited past its deadline")
	}
	close(gate)
	if _, err := m.FetchArtwork(context.Background(), "movie", "603", ArtworkOptions{}); err != nil {
		t.Errorf("the lookup the first caller started was lost: %v", err)
	}
}

func TestTheMediUXCacheIsBounded(t *testing.T) {
	m := NewMediUX()
	for i := range 9000 {
		m.store(fmt.Sprint(i), &MediaMeta{}, mediuxFoundTTL)
		if len(m.cache) > mediuxSweepAt+1 {
			t.Fatal(len(m.cache))
		}
	}
	if _, ok := m.cached("8999"); !ok {
		t.Error("the newest entry was dropped")
	}
}

func TestSVGLogosAreNotOffered(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"title":"T","images":{"logos":[{"file_path":"/x.svg"},{"file_path":"/y.png"}]}}`))
	}))
	defer srv.Close()
	art, err := NewTMDBAt("k", "", srv.URL).ListArtwork(context.Background(), "movie", "603")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range art.Choices {
		if strings.HasSuffix(c.URL, ".svg") {
			t.Errorf("offered %s", c.URL)
		}
	}
}
