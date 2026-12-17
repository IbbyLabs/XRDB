package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"xrdb_rewrite/internal/config"
	"xrdb_rewrite/internal/imageconfig"
)

const dunePick = `{"kind":"movie","tmdbId":"693134","imdbId":"tt15239678","surface":"poster","source":"tmdb","url":"https://image.tmdb.org/t/p/original/a.jpg"}`

// FR-250. Autosaves send the config alone, so an update without picks keeps them.
func TestAnUpdateOmittingArtworkPicksKeepsThem(t *testing.T) {
	h := NewHandler("test", openTestStore(t), nil, nil, nil, config.Config{})
	id := postProfile(t, h, `{"id":"ap1","type":"poster","config":{"v":1},"artworkPicks":[`+dunePick+`]}`)

	got := updateProfileBody(t, h, id, `{"config":{"v":2}}`)
	if len(got.ArtworkPicks) != 1 || got.ArtworkPicks[0].TMDBID != "693134" {
		t.Fatalf("picks %+v, want the stored one", got.ArtworkPicks)
	}
	if got := updateProfileBody(t, h, id, `{"config":{"v":2},"artworkPicks":[]}`); len(got.ArtworkPicks) != 0 {
		t.Errorf("picks %+v, want none after an explicit clear", got.ArtworkPicks)
	}
}

func TestAnArtworkPickOffTheSourceHostIsRefused(t *testing.T) {
	h := NewHandler("test", openTestStore(t), nil, nil, nil, config.Config{})
	id := postProfile(t, h, `{"id":"ap2","type":"poster","config":{"v":1}}`)
	body := `{"config":{"v":1},"artworkPicks":[` + strings.Replace(dunePick, "image.tmdb.org", "evil.example", 1) + `]}`
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPut, "/profile/"+id, strings.NewReader(body)))
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400: %s", rr.Code, rr.Body.String())
	}
}

// A chosen image changes the render, so it changes the cache key.
func TestAnArtworkPickJoinsTheRenderKey(t *testing.T) {
	cfg := imageconfig.Default()
	base := renderKeyParts{id: "tt15239678", configParam: "p", profileLoaded: true}
	with := base
	with.pick = "https://image.tmdb.org/t/p/original/a.jpg"
	if renderKeyInput(cfg, base) == renderKeyInput(cfg, with) {
		t.Error("a pick left the render key unchanged")
	}
}

// The picker saves picks on their own route, leaving the config as stored.
func TestTheArtworkPicksRouteChangesOnlyThePicks(t *testing.T) {
	h := NewHandler("test", openTestStore(t), nil, nil, nil, config.Config{})
	id := postProfile(t, h, `{"id":"ap3","type":"poster","config":{"v":7}}`)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPut, "/profile/"+id+"/artwork-picks",
		strings.NewReader(`{"artworkPicks":[`+dunePick+`]}`)))
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"versionToken"`) {
		t.Errorf("response %s carries no version token", rr.Body.String())
	}
	got := updateProfileBody(t, h, id, `{"name":"n","config":{"v":7}}`)
	if len(got.ArtworkPicks) != 1 {
		t.Errorf("picks %+v, want the one saved", got.ArtworkPicks)
	}
	if string(got.Config) == "" || !strings.Contains(string(got.Config), `"v":7`) {
		t.Errorf("config %s, want it untouched", got.Config)
	}
}
