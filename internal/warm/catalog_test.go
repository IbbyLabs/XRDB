package warm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func addon(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	return s
}

func TestIDsReadsEveryCatalogue(t *testing.T) {
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"top"},{"type":"series","id":"new"}]}`))
		case "/catalog/movie/top.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt1"},{"id":"tt2"}]}`))
		case "/catalog/series/new.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt3"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ids, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 100)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"tt1", "tt2", "tt3"}
	if len(ids) != len(want) {
		t.Fatalf("got %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("position %d: got %q, want %q", i, ids[i], want[i])
		}
	}
}

// A title listed by two catalogues is one render, not two.
func TestIDsDeduplicatesAndRespectsTheLimit(t *testing.T) {
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"a"},{"type":"movie","id":"b"}]}`))
		case "/catalog/movie/a.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt1"},{"id":"tt2"},{"id":"tt1"}]}`))
		case "/catalog/movie/b.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt2"},{"id":"tt3"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	c := &Client{}

	all, err := c.IDs(context.Background(), s.URL+"/manifest.json", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Errorf("got %v, want three unique ids", all)
	}

	capped, err := c.IDs(context.Background(), s.URL+"/manifest.json", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(capped) != 2 {
		t.Errorf("limit ignored: got %v", capped)
	}
}

// One broken catalogue must not cost the run every other title.
func TestABrokenCatalogueIsSkipped(t *testing.T) {
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"broken"},{"type":"movie","id":"ok"}]}`))
		case "/catalog/movie/ok.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt9"}]}`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	})

	ids, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != "tt9" {
		t.Errorf("got %v, want just tt9", ids)
	}
}

func TestAnUnreachableManifestIsAnError(t *testing.T) {
	s := addon(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	if _, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 10); err == nil {
		t.Error("a missing manifest was not reported")
	}
	if _, err := (&Client{}).IDs(context.Background(), "", 10); err == nil {
		t.Error("an empty manifest URL was not reported")
	}
}

func TestBaseOfAcceptsEitherForm(t *testing.T) {
	for _, in := range []string{"https://x.dev/manifest.json", "https://x.dev", " https://x.dev/manifest.json "} {
		if got := baseOf(in); got != "https://x.dev" {
			t.Errorf("baseOf(%q) = %q", in, got)
		}
	}
}

func TestACatalogueThatDeclaresSkipIsPaged(t *testing.T) {
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"top","extra":[{"name":"skip"}]},{"type":"series","id":"old","extraSupported":["skip"]}]}`))
		case "/catalog/movie/top.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt1"},{"id":"tt2"}]}`))
		case "/catalog/movie/top/skip=2.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt3"},{"id":"tt4"}]}`))
		case "/catalog/movie/top/skip=4.json":
			_, _ = w.Write([]byte(`{"metas":[]}`))
		case "/catalog/series/old.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt5"}]}`))
		case "/catalog/series/old/skip=1.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt6"}]}`))
		case "/catalog/series/old/skip=2.json":
			_, _ = w.Write([]byte(`{"metas":[]}`))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ids, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 100)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"tt1", "tt2", "tt3", "tt4", "tt5", "tt6"}
	if len(ids) != len(want) {
		t.Fatalf("got %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("position %d: got %q, want %q", i, ids[i], want[i])
		}
	}
}

func TestPagingStopsAtTheLimit(t *testing.T) {
	requests := 0
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" {
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"top","extra":[{"name":"skip"}]}]}`))
			return
		}
		requests++
		_, _ = fmt.Fprintf(w, `{"metas":[{"id":"tt%da"},{"id":"tt%db"}]}`, requests, requests)
	})

	ids, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 5 || requests != 3 {
		t.Errorf("got %d ids over %d pages, want 5 over 3", len(ids), requests)
	}
}

func TestACatalogueWithoutSkipIsReadOnce(t *testing.T) {
	requests := 0
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" {
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"top"}]}`))
			return
		}
		requests++
		_, _ = w.Write([]byte(`{"metas":[{"id":"tt1"},{"id":"tt2"}]}`))
	})

	if _, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 100); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Errorf("read %d pages, want 1", requests)
	}
}

func TestAnAddonThatIgnoresSkipStopsPaging(t *testing.T) {
	requests := 0
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" {
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"top","extra":[{"name":"skip"}]}]}`))
			return
		}
		requests++
		_, _ = w.Write([]byte(`{"metas":[{"id":"tt1"},{"id":"tt2"}]}`))
	})

	ids, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || requests != 2 {
		t.Errorf("got %v over %d pages, want 2 ids over 2", ids, requests)
	}
}

func TestAPageOverlappingAnotherCatalogueKeepsPaging(t *testing.T) {
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"a"},{"type":"movie","id":"b","extra":[{"name":"skip"}]}]}`))
		case "/catalog/movie/a.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt1"},{"id":"tt2"}]}`))
		case "/catalog/movie/b.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt3"}]}`))
		case "/catalog/movie/b/skip=1.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt1"},{"id":"tt2"}]}`))
		case "/catalog/movie/b/skip=3.json":
			_, _ = w.Write([]byte(`{"metas":[{"id":"tt4"}]}`))
		case "/catalog/movie/b/skip=4.json":
			_, _ = w.Write([]byte(`{"metas":[]}`))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ids, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 100)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"tt1", "tt2", "tt3", "tt4"}
	if len(ids) != len(want) {
		t.Fatalf("got %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("position %d: got %q, want %q", i, ids[i], want[i])
		}
	}
}

func TestPagingIsBoundedPerCatalogue(t *testing.T) {
	requests := 0
	s := addon(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" {
			_, _ = w.Write([]byte(`{"catalogs":[{"type":"movie","id":"top","extra":[{"name":"skip"}]}]}`))
			return
		}
		requests++
		_, _ = fmt.Fprintf(w, `{"metas":[{"id":"tt%d"}]}`, requests)
	})

	if _, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 10000); err != nil {
		t.Fatal(err)
	}
	if requests != maxCataloguePages {
		t.Errorf("read %d pages, want %d", requests, maxCataloguePages)
	}
}

// A zero limit means no warming was asked for, not unlimited warming.
func TestAZeroLimitFetchesNothing(t *testing.T) {
	s := addon(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("the addon was called for a zero limit")
		w.WriteHeader(http.StatusOK)
	})
	ids, err := (&Client{}).IDs(context.Background(), s.URL+"/manifest.json", 0)
	if err != nil || len(ids) != 0 {
		t.Errorf("got %v, %v", ids, err)
	}
}
