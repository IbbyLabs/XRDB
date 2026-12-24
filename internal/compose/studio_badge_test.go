package compose

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"net/http"
	"testing"

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/provider"
)

// wordmark is a stand-in logo: solid bars on a transparent ground.
func wordmark(w, h int, col color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			if x/10%2 == 0 {
				img.SetNRGBA(x, y, col)
			}
		}
	}
	return img
}

func seedLogo(size, path string, img *image.NRGBA) {
	logoCache.Store(size+path, logoCacheEntry{img: img})
}

func studioNames(meta provider.MediaMeta, limit int) []string {
	var out []string
	for _, s := range titleStudios(&meta, limit) {
		out = append(out, s.Name)
	}
	return out
}

func TestTitleStudiosPicksTheNamePeopleKnow(t *testing.T) {
	marvel := provider.Studio{ID: 420, Name: "Marvel Studios", LogoPath: "/m.png"}
	columbia := provider.Studio{ID: 5, Name: "Columbia Pictures", LogoPath: "/c.png"}
	financier := provider.Studio{ID: 999999, Name: "Some Fund", LogoPath: "/f.png"}
	netflix := provider.Studio{ID: 213, Name: "Netflix", LogoPath: "/n.png"}
	hbo := provider.Studio{ID: 3268, Name: "HBO", LogoPath: "/h.png"}
	hboNet := provider.Studio{ID: 49, Name: "HBO", LogoPath: "/hn.png"}

	for name, tc := range map[string]struct {
		meta  provider.MediaMeta
		limit int
		want  []string
	}{
		"best known first":                {provider.MediaMeta{Companies: []provider.Studio{financier, columbia, marvel}}, 1, []string{"Marvel Studios"}},
		"two when asked":                  {provider.MediaMeta{Companies: []provider.Studio{financier, columbia, marvel}}, 2, []string{"Marvel Studios", "Columbia Pictures"}},
		"network when none known":         {provider.MediaMeta{Companies: []provider.Studio{financier}, Networks: []provider.Studio{netflix}}, 1, []string{"Netflix"}},
		"one name once":                   {provider.MediaMeta{Companies: []provider.Studio{hbo}, Networks: []provider.Studio{hboNet}}, 2, []string{"HBO"}},
		"a show leads with its network":   {provider.MediaMeta{Companies: []provider.Studio{columbia}, Networks: []provider.Studio{netflix}}, 2, []string{"Netflix", "Columbia Pictures"}},
		"anime leads with its studio":     {provider.MediaMeta{IsAnime: true, Companies: []provider.Studio{columbia}, Networks: []provider.Studio{netflix}}, 1, []string{"Columbia Pictures"}},
		"two names with no latin letters": {provider.MediaMeta{Networks: []provider.Studio{{ID: 1, Name: "テレビ東京", LogoPath: "/t.png"}, {ID: 2, Name: "フジテレビ", LogoPath: "/j.png"}}}, 2, []string{"テレビ東京", "フジテレビ"}},
		"a Marvel show leads with Marvel": {provider.MediaMeta{Companies: []provider.Studio{columbia, marvel}, Networks: []provider.Studio{netflix}}, 1, []string{"Marvel Studios"}},
		"nothing for an unknown":          {provider.MediaMeta{Companies: []provider.Studio{financier}}, 2, nil},
		"a studio without artwork":        {provider.MediaMeta{Companies: []provider.Studio{{ID: 3, Name: "Pixar"}, columbia}}, 1, []string{"Columbia Pictures"}},
	} {
		if got := studioNames(tc.meta, tc.limit); !equalStrings(got, tc.want) {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

func TestMarkForDarkMakesDarkInkReadable(t *testing.T) {
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	red := color.NRGBA{R: 229, G: 9, B: 20, A: 255}
	for name, tc := range map[string]struct {
		in   color.NRGBA
		bare bool
		want color.NRGBA
	}{
		"black turns white":       {color.NRGBA{A: 255}, false, white},
		"navy turns white":        {color.NRGBA{R: 10, G: 20, B: 70, A: 255}, false, white},
		"red stays red":           {red, false, red},
		"red stays red, no tile":  {red, true, red},
		"light grey is untouched": {color.NRGBA{R: 200, G: 200, B: 200, A: 255}, false, color.NRGBA{R: 200, G: 200, B: 200, A: 255}},
	} {
		if got := markForDark(wordmark(20, 10, tc.in), tc.bare).NRGBAAt(0, 0); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
	purple := color.NRGBA{R: 114, G: 9, B: 255, A: 255}
	if got := markForDark(wordmark(20, 10, purple), false).NRGBAAt(0, 0); got != purple {
		t.Errorf("a bright purple changed to %v on a tile", got)
	}
	if got := markForDark(wordmark(20, 10, purple), true).NRGBAAt(0, 0); got.R <= purple.R || got.G <= purple.G {
		t.Errorf("a bright purple was not lightened with no tile: %v", got)
	}
}

func TestFillCutoutsWhitensLetteringInsideTheBlockOnly(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 60, 20))
	for y := range 20 {
		for x := range 40 {
			if x < 15 || x > 24 || y < 5 || y > 14 {
				img.SetNRGBA(x, y, color.NRGBA{R: 230, A: 255})
			}
		}
	}
	out := fillCutouts(img)
	if got := out.NRGBAAt(20, 10); got != (color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Errorf("the cut-out letter is %v, want white", got)
	}
	if got := out.NRGBAAt(50, 10); got.A != 0 {
		t.Errorf("the space beside the block was filled: %v", got)
	}
}

func TestLogoStripStaysOnThePoster(t *testing.T) {
	five := make([]logoMark, 5)
	for i := range five {
		five[i] = logoMark{img: wordmark(400, 60, color.NRGBA{R: 220, A: 255})}
	}
	ground := color.NRGBA{R: 90, G: 90, B: 90, A: 255}
	for _, style := range []string{"", "glass", "plain"} {
		for _, column := range []bool{false, true} {
			base := image.NewNRGBA(image.Rect(0, 0, 400, 600))
			for i := 0; i < len(base.Pix); i += 4 {
				copy(base.Pix[i:], []byte{ground.R, ground.G, ground.B, 255})
			}
			drawLogoStrip(base, five, 1, newOccupancy(base.Bounds()), logoStripOpts{size: serviceWordmarkSize, style: style, column: column, noShadow: true})
			drawn := false
			for y := range 600 {
				if base.NRGBAAt(0, y) != ground || base.NRGBAAt(399, y) != ground {
					t.Fatalf("style %q column %v reached the poster's side edge at y=%d", style, column, y)
				}
				drawn = drawn || base.NRGBAAt(200, y) != ground
			}
			if !drawn {
				t.Errorf("style %q column %v drew nothing", style, column)
			}
		}
	}
}

// Every service the settings page offers has a wordmark, under the name TMDB uses.
func TestEveryOfferedServiceHasAWordmark(t *testing.T) {
	for _, name := range []string{
		"Netflix", "Amazon Prime Video", "Disney Plus", "HBO Max", "Max", "Hulu", "Apple TV Plus", "Apple TV+",
		"Paramount Plus", "Peacock Premium", "Peacock", "Crunchyroll", "Starz", "MGM Plus", "AMC+", "Shudder", "MUBI",
		"BritBox", "Discovery+", "Now TV", "BBC iPlayer", "ITVX", "Channel 4", "Tubi TV", "Pluto TV",
		"Netflix Standard with Ads",
	} {
		if serviceWordmarks[providerMatchKey(name)] == "" {
			t.Errorf("%s has no wordmark (key %q)", name, providerMatchKey(name))
		}
	}
}

// With neither new setting chosen the strip is drawn by the original code.
func TestDefaultServicesIgnoreTheWordmarkPath(t *testing.T) {
	draw := func(o providerBadgeOpts) []byte {
		base := image.NewNRGBA(image.Rect(0, 0, 400, 600))
		drawProviderBadges(base, []provider.WatchProvider{{ID: 8, Name: "Netflix"}}, 1, newOccupancy(base.Bounds()), o)
		return base.Pix
	}
	seedLogo(wideLogoSize, serviceWordmarks["netflix"], wordmark(200, 60, color.NRGBA{R: 220, A: 255}))
	def := draw(providerOptsFromConfig(imageconfig.Default()))
	full := imageconfig.Default()
	full.ProvidersLogos = "full"
	if bytes.Equal(def, draw(providerOptsFromConfig(full))) {
		t.Error("full logos drew the same as the icons")
	}
}

func TestAStoreDoesNotRepeatItsServicesWordmark(t *testing.T) {
	got := names(oneWordmarkEach([]provider.WatchProvider{
		{Name: "Amazon Prime Video"}, {Name: "Google Play Movies"}, {Name: "Amazon Video"}, {Name: "Sky Store"},
	}))
	if want := []string{"Amazon Prime Video", "Google Play Movies", "Sky Store"}; !equalStrings(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCapStripScaleOnlyBitesOnSmallFrames(t *testing.T) {
	if got := capStripScale(1, 1170, studioStripSize); got != 1 {
		t.Errorf("a poster was scaled to %v", got)
	}
	if got := capStripScale(1, 180, studioStripSize) * studioStripSize.tileH; got > 180*maxBadgeHeightShare+0.01 {
		t.Errorf("the tile takes %v px of a 180 px thumbnail", got)
	}
}

// renderStudioPoster renders a fanart poster whose studio comes from TMDB.
func renderStudioPoster(t *testing.T, logoPath string, change func(*imageconfig.Config)) *Result {
	t.Helper()
	reg := provider.NewRegistry()
	reg.Register(&provider.StubProvider{ProviderName: "fanart", Meta: &provider.MediaMeta{Title: "T", PosterURL: "http://fanart/poster.png"}})
	reg.Register(&provider.StubProvider{ProviderName: "tmdb", Meta: &provider.MediaMeta{
		Title: "T", Companies: []provider.Studio{{ID: 3, Name: "Pixar", LogoPath: logoPath}},
	}})
	p := &Pipeline{
		providers: reg,
		fetcher:   &stubImageFetcher{data: makeTestPNG(600, 900, color.NRGBA{20, 20, 20, 255})},
	}
	cfg := imageconfig.Default()
	cfg.ArtworkSource = "fanart"
	cfg.Ratings = nil
	change(&cfg)
	res, err := p.Render(context.Background(), Request{MediaType: "poster", ContentType: "movie", MediaID: "tt1", Config: cfg})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	return res
}

func TestRenderDrawsTheStudioWhenTheArtworkIsNotFromTMDB(t *testing.T) {
	seedLogo(wideLogoSize, "/render-studio.png", wordmark(300, 100, color.NRGBA{R: 255, G: 255, B: 255, A: 255}))
	off := renderStudioPoster(t, "/render-studio.png", func(*imageconfig.Config) {})
	on := renderStudioPoster(t, "/render-studio.png", func(c *imageconfig.Config) { c.Studio = true })
	if bytes.Equal(off.ImageBytes, on.ImageBytes) {
		t.Error("the studio badge was not drawn")
	}
	if on.Degraded {
		t.Error("a complete render was marked degraded")
	}
}

func TestAnOutageMarksTheRenderDegraded(t *testing.T) {
	status := http.StatusBadGateway
	old := logoClient
	logoClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Body: http.NoBody, Header: http.Header{}}, nil
	})}
	t.Cleanup(func() { logoClient = old })

	studio := func(c *imageconfig.Config) { c.Studio = true }
	for range 2 {
		if !renderStudioPoster(t, "/outage-studio.png", studio).Degraded {
			t.Error("a poster missing its studio to an outage was not marked degraded")
		}
	}
	status = http.StatusNotFound
	if renderStudioPoster(t, "/gone-studio.png", studio).Degraded {
		t.Error("a logo TMDB does not have marked the poster degraded")
	}
}

func TestWideLogosAreEvictedOldestFirst(t *testing.T) {
	entry := logoCacheEntry{img: image.NewNRGBA(image.Rect(0, 0, 1, 1))}
	for i := range maxWideLogos + 1 {
		storeLogo(wideLogoSize, fmt.Sprintf("/evict-%d.png", i), entry)
	}
	if _, ok := logoCache.Load(wideLogoSize + "/evict-0.png"); ok {
		t.Error("the oldest wide logo is still held")
	}
	if _, ok := logoCache.Load(fmt.Sprintf("%s/evict-%d.png", wideLogoSize, maxWideLogos)); !ok {
		t.Error("the newest wide logo is gone")
	}
}
