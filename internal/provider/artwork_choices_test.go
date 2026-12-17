package provider

import "testing"

func TestTMDBImageAtFollowsTheRenderSize(t *testing.T) {
	const orig = "https://image.tmdb.org/t/p/original/a.jpg"
	cases := []struct{ surface, size, want string }{
		{"poster", "", "https://image.tmdb.org/t/p/w780/a.jpg"},
		{"backdrop", "normal", "https://image.tmdb.org/t/p/w1280/a.jpg"},
		{"poster", "4k", orig},
		{"logo", "", orig},
	}
	for _, c := range cases {
		if got := TMDBImageAt(orig, c.surface, c.size); got != c.want {
			t.Errorf("%s/%s: %q, want %q", c.surface, c.size, got, c.want)
		}
	}
	const fanart = "https://assets.fanart.tv/fanart/a.jpg"
	if got := TMDBImageAt(fanart, "poster", ""); got != fanart {
		t.Errorf("a Fanart URL changed to %q", got)
	}
}

func TestFanartPreviewIsTheSmallCopy(t *testing.T) {
	if got := fanartPreview("https://assets.fanart.tv/fanart/dune-1.jpg"); got != "https://assets.fanart.tv/preview/dune-1.jpg" {
		t.Errorf("preview %q", got)
	}
}
