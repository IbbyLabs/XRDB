package provider

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// filmStub answers /find with a film numbered 155 and serves a series under the
// same number.
func filmStub(t *testing.T) *TMDB {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := `{"movie_results":[{"id":155,"title":"The Dark Knight"}]}`
		if strings.HasPrefix(r.URL.Path, "/tv/") {
			body = `{"name":"Pilot","still_path":"/wrong.jpg","number_of_seasons":1,` +
				`"seasons":[{"season_number":1,"episode_count":9}],"episodes":[{"episode_number":4}]}`
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	tm := NewTMDB("key", "")
	tm.httpClient = srv.Client()
	tm.baseURL = srv.URL
	return tm
}

func TestAFilmHasNoEpisodes(t *testing.T) {
	ctx := context.Background()
	for _, id := range []string{"tt0468569", "tvdb:468569", "movie:155"} {
		t.Run(id, func(t *testing.T) {
			tm := filmStub(t)
			if info, err := tm.FetchEpisode(ctx, id, 1, 1, ArtworkOptions{}); !errors.Is(err, ErrEpisodeNotFound) {
				t.Errorf("FetchEpisode = %+v, %v; want ErrEpisodeNotFound", info, err)
			}
			if n, ok := tm.SeasonCount(ctx, id); ok {
				t.Errorf("SeasonCount = %d, want none", n)
			}
			if n, ok := tm.OnlySeasonEpisodes(ctx, id); ok {
				t.Errorf("OnlySeasonEpisodes = %d, want none", n)
			}
			if s, e, ok := tm.LocateEpisode(ctx, id, 1, 1); ok {
				t.Errorf("LocateEpisode = %d, %d, want none", s, e)
			}
		})
	}
	if _, err := filmStub(t).FetchEpisode(ctx, "155", 1, 1, ArtworkOptions{}); err != nil {
		t.Errorf("a bare series number must still resolve: %v", err)
	}
}
