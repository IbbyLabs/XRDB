package profile

import (
	"encoding/json"
	"errors"
	"strconv"
	"testing"
)

func dunePoster() ArtworkPick {
	return ArtworkPick{
		Kind: "movie", TMDBID: "693134", IMDbID: "tt15239678", Title: "Dune: Part Two",
		Surface: "poster", Source: "tmdb", URL: "https://image.tmdb.org/t/p/original/1pdfLvkbY9ohJlCjQH2CZjjYVvJ.jpg",
		Language: "en",
	}
}

func TestArtworkPicksSurviveASaveAndAnUpdate(t *testing.T) {
	s := previewStore(t)
	p := &Profile{ID: "p1", Type: "poster", Config: json.RawMessage(`{}`), ArtworkPicks: []ArtworkPick{dunePoster()}}
	if err := s.Save(p); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := s.Get("p1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.ArtworkPicks) != 1 || got.ArtworkPicks[0] != dunePoster() {
		t.Fatalf("picks %+v, want the one saved", got.ArtworkPicks)
	}
	token := got.VersionToken

	got.ArtworkPicks = nil
	if err := s.Update(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	again, err := s.Get("p1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(again.ArtworkPicks) != 0 {
		t.Errorf("picks %+v after clearing, want none", again.ArtworkPicks)
	}
	if again.VersionToken == token {
		t.Error("changing picks kept the version token, so media apps would keep the old artwork")
	}
}

func TestArtworkPicksRefuseURLsOffTheSourceHost(t *testing.T) {
	cases := map[string]ArtworkPick{}
	bad := dunePoster()
	bad.URL = "https://evil.example/x.jpg"
	cases["other host"] = bad
	bad = dunePoster()
	bad.URL = "http://image.tmdb.org/t/p/original/x.jpg"
	cases["plain http"] = bad
	bad = dunePoster()
	bad.Source = "fanart"
	cases["wrong source for the host"] = bad
	bad = dunePoster()
	bad.URL = "https://user@image.tmdb.org/t/p/original/x.jpg"
	cases["userinfo"] = bad
	bad = dunePoster()
	bad.TMDBID = "../1"
	cases["tmdb id"] = bad
	bad = dunePoster()
	bad.Surface = "thumbnail"
	cases["surface"] = bad
	for name, pick := range cases {
		if _, err := ValidateArtworkPicks([]ArtworkPick{pick}); !errors.Is(err, ErrInvalidProfile) {
			t.Errorf("%s: err %v, want ErrInvalidProfile", name, err)
		}
	}
}

func TestArtworkPicksKeepOnePerTitleAndSurface(t *testing.T) {
	first, second := dunePoster(), dunePoster()
	second.URL = "https://image.tmdb.org/t/p/original/other.jpg"
	logo := dunePoster()
	logo.Surface = "logo"
	got, err := ValidateArtworkPicks([]ArtworkPick{first, logo, second})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(got) != 2 || got[0].URL != second.URL || got[1].Surface != "logo" {
		t.Errorf("got %+v, want the later poster and the logo", got)
	}
}

func TestArtworkPicksAreCapped(t *testing.T) {
	picks := make([]ArtworkPick, MaxArtworkPicks+1)
	for i := range picks {
		picks[i] = dunePoster()
	}
	if _, err := ValidateArtworkPicks(picks); !errors.Is(err, ErrInvalidProfile) {
		t.Errorf("err %v, want ErrInvalidProfile", err)
	}
}

func TestPickForMatchesEveryIDForm(t *testing.T) {
	p := &Profile{ArtworkPicks: []ArtworkPick{dunePoster()}}
	for _, id := range []string{"tt15239678", "693134", "tmdb:693134", "tmdb:movie:693134", "movie:tmdb:693134"} {
		if p.PickFor(id, "poster", "") == nil {
			t.Errorf("%s: no pick, want the poster", id)
		}
	}
	misses := []struct{ id, surface, kind string }{
		{"tt15239678", "backdrop", ""},
		{"tt15239678", "thumbnail", ""},
		{"tt15239678:1:2", "poster", ""},
		{"693134", "poster", "series"},
		{"tmdb:series:693134", "poster", ""},
		{"tt0000001", "poster", ""},
	}
	for _, m := range misses {
		if p.PickFor(m.id, m.surface, m.kind) != nil {
			t.Errorf("%+v matched, want no pick", m)
		}
	}
	var none *Profile
	if none.PickFor("tt15239678", "poster", "") != nil {
		t.Error("a nil profile returned a pick")
	}
}

func TestAPickCanBeReplacedWhenTheListIsFull(t *testing.T) {
	s := previewStore(t)
	full := make([]ArtworkPick, MaxArtworkPicks)
	for i := range full {
		full[i] = dunePoster()
		full[i].TMDBID = strconv.Itoa(i + 1)
	}
	if err := s.Save(&Profile{ID: "p1", Type: "poster", Config: json.RawMessage(`{}`), ArtworkPicks: full}); err != nil {
		t.Fatalf("save: %v", err)
	}
	other := full[0]
	other.URL = "https://image.tmdb.org/t/p/original/other.jpg"
	if err := s.ChangeArtworkPicks("p1", []ArtworkPick{other}, nil); err != nil {
		t.Fatalf("replace: %v", err)
	}
	got, err := s.Get("p1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if n := len(got.ArtworkPicks); n != MaxArtworkPicks || got.ArtworkPicks[n-1] != other {
		t.Errorf("%d picks, last %+v", n, got.ArtworkPicks[n-1])
	}
	extra := dunePoster()
	if err := s.ChangeArtworkPicks("p1", []ArtworkPick{extra}, nil); !errors.Is(err, ErrInvalidProfile) {
		t.Errorf("err %v for one pick too many, want ErrInvalidProfile", err)
	}
}
