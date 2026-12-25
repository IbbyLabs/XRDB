package compose

import (
	"context"
	"fmt"
	"image/color"
	"testing"
	"time"

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/provider"
)

type pickFetcher struct {
	files map[string][]byte
	fail  map[string]bool
}

func (f *pickFetcher) Fetch(_ context.Context, u string) ([]byte, error) {
	if f.fail[u] {
		return nil, fmt.Errorf("502")
	}
	if b, ok := f.files[u]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("404")
}

func pickRender(t *testing.T, mediaType, pick string, f *pickFetcher) *Result {
	t.Helper()
	reg := provider.NewRegistry()
	reg.Register(&provider.StubProvider{ProviderName: "tmdb", Meta: &provider.MediaMeta{Title: "T", PosterURL: "https://a/usual.png", LogoURL: "https://a/usual-logo.png"}})
	p := &Pipeline{providers: reg, fetcher: f}
	cfg := imageconfig.Default()
	cfg.ArtworkSource = "tmdb"
	cfg.Ratings = nil
	res, err := p.Render(context.Background(), Request{MediaType: mediaType, ContentType: "movie", MediaID: "tt1", Config: cfg, ArtworkURL: pick})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestAPickThatIsNotAnImageFallsBack(t *testing.T) {
	png := makeTestPNG(500, 200, color.NRGBA{255, 0, 0, 255})
	for name, body := range map[string][]byte{"html error page": []byte("<html>gone</html>"), "text": []byte("x"), "xml svg": []byte("<?xml version='1.0'?><svg/>"), "short png": png[:12]} {
		u := "https://assets.fanart.tv/fanart/x.PNG"
		f := &pickFetcher{files: map[string][]byte{u: body, "https://a/usual-logo.png": png}}
		if r := pickRender(t, "logo", u, f); r.Placeholder || !r.Degraded {
			t.Errorf("%s: placeholder=%v degraded=%v", name, r.Placeholder, r.Degraded)
		}
	}
}

func TestAFailedPickIsNotCachedForTheFullLifetime(t *testing.T) {
	art := makeTestPNG(600, 900, color.NRGBA{255, 0, 0, 255})
	wide := makeTestPNG(500, 200, color.NRGBA{255, 0, 0, 255})
	for name, c := range map[string]struct{ surface, pick string }{
		"fanart poster": {"poster", "https://assets.fanart.tv/fanart/a.jpg"}, "mediux poster": {"poster", "https://img.mediux.io/assets/jpg/a.jpg"},
		"logo": {"logo", "https://image.tmdb.org/t/p/original/l.png"},
	} {
		f := &pickFetcher{files: map[string][]byte{"https://a/usual.png": art, "https://a/usual-logo.png": wide}}
		if r := pickRender(t, c.surface, c.pick, f); !r.Degraded || !r.DegradedByUs || r.Placeholder {
			t.Errorf("%s: %+v %v %v", name, r.Degraded, r.DegradedByUs, r.Placeholder)
		}
		f.files[c.pick] = map[string][]byte{"poster": art, "logo": wide}[c.surface]
		f.files[provider.TMDBImageAt(c.pick, c.surface, "normal")] = f.files[c.pick]
		if r := pickRender(t, c.surface, c.pick, f); r.Degraded {
			t.Errorf("%s: a working pick is marked degraded", name)
		}
	}
}

func TestTheChoicesCacheStaysSmall(t *testing.T) {
	var c choicesCache
	for i := range 1000 {
		c.put(fmt.Sprint(i), &provider.TitleArtwork{}, time.Hour)
	}
	if len(c.entries) > choicesLimit {
		t.Errorf("%d entries", len(c.entries))
	}
	for k, e := range c.entries {
		e.expires = time.Now().Add(-time.Second)
		c.entries[k] = e
	}
	c.put("fresh", &provider.TitleArtwork{}, time.Hour)
	if len(c.entries) != 1 {
		t.Errorf("%d entries after expiry, want 1", len(c.entries))
	}
	c.put("fresh", &provider.TitleArtwork{}, time.Hour)
	if _, ok := c.get("fresh"); !ok || len(c.entries) != 1 {
		t.Error("replacing an entry lost it")
	}
}
