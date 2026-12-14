package compose

import (
	"context"
	"testing"
)

func TestTMDBNumericIDCarriesTheKind(t *testing.T) {
	p := &Pipeline{}
	cases := []struct {
		mediaID, known, knownType string
		wantID, wantKind          string
	}{
		{"tt0903747", "1396", "series", "1396", "series"},
		{"tmdb:tv:1396", "", "", "1396", "tv"},
		{"tmdb:603", "", "", "603", ""},
	}
	for _, tc := range cases {
		id, kind, ok := p.tmdbNumericID(context.Background(), Request{MediaID: tc.mediaID}, tc.known, tc.knownType)
		if !ok || id != tc.wantID || kind != tc.wantKind {
			t.Errorf("%s: got (%q, %q, %v), want (%q, %q)", tc.mediaID, id, kind, ok, tc.wantID, tc.wantKind)
		}
	}
}
