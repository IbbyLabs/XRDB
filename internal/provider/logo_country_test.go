package provider

import (
	"context"
	"strings"
	"testing"
)

func selectLogo(logos []tmdbImage, opts ArtworkOptions) string {
	return selectImagePath(logos, "", imageLanguageOf(opts.Language), logoSelectionOptions(opts))
}

func TestLogoSelectionPrefersTheRequestedCountry(t *testing.T) {
	logos := []tmdbImage{
		img("/fr-ca.png", "fr", "CA", 9),
		img("/fr-fr.png", "fr", "FR", 2),
		img("/en.png", "en", "US", 9),
	}
	if got := selectLogo(logos, ArtworkOptions{Language: "fr-FR"}); got != "/fr-fr.png" {
		t.Errorf("fr-FR selected %q, want /fr-fr.png", got)
	}
	if got := selectLogo(logos, ArtworkOptions{Language: "fr", WatchProvidersCountry: "FR"}); got != "/fr-fr.png" {
		t.Errorf("fr with country FR selected %q, want /fr-fr.png", got)
	}
	if got := selectLogo(logos, ArtworkOptions{Language: "fr"}); got != "/fr-ca.png" {
		t.Errorf("fr with no country selected %q, want the top-voted /fr-ca.png", got)
	}
}

func TestEnglishLogoSelectionPrefersTheRequestedCountry(t *testing.T) {
	logos := []tmdbImage{
		img("/en-us.png", "en", "US", 9),
		img("/en-gb.png", "en", "GB", 1),
	}
	if got := selectLogo(logos, ArtworkOptions{Language: "en-GB"}); got != "/en-gb.png" {
		t.Errorf("en-GB selected %q, want /en-gb.png", got)
	}
	if got := selectLogo(logos, ArtworkOptions{Language: "en"}); got != "/en-us.png" {
		t.Errorf("en selected %q, want /en-us.png", got)
	}
}

func TestLogoCountryPreferenceKeepsTheLanguageWhenTheCountryHasNone(t *testing.T) {
	logos := []tmdbImage{
		img("/fr-ca.png", "fr", "CA", 1),
		img("/en.png", "en", "US", 9),
	}
	if got := selectLogo(logos, ArtworkOptions{Language: "fr-FR"}); got != "/fr-ca.png" {
		t.Errorf("selected %q, want /fr-ca.png with the option off", got)
	}
}

func TestLogoCountryOnlyFallbackOrder(t *testing.T) {
	frFR := img("/fr-fr.png", "fr", "FR", 1)
	frCA := img("/fr-ca.png", "fr", "CA", 9)
	deDE := img("/de-de.png", "de", "DE", 1)
	deAT := img("/de-at.png", "de", "AT", 9)
	en := img("/en.png", "en", "US", 9)
	neutral := img("/neutral.png", "", "", 9)
	ja := img("/ja.png", "ja", "JP", 9)

	for _, tc := range []struct {
		name  string
		logos []tmdbImage
		opts  ArtworkOptions
		want  string
	}{
		{"same language and country", []tmdbImage{frCA, frFR, en}, ArtworkOptions{Language: "fr-FR"}, "/fr-fr.png"},
		{"other country excluded for the fallback language", []tmdbImage{frCA, deDE, en}, ArtworkOptions{Language: "fr-FR", FallbackLanguage: "de"}, "/de-de.png"},
		{"fallback language prefers the country", []tmdbImage{frCA, deAT, en}, ArtworkOptions{Language: "fr-FR", FallbackLanguage: "de"}, "/de-at.png"},
		{"english when no fallback matches", []tmdbImage{frCA, en, neutral}, ArtworkOptions{Language: "fr-FR", FallbackLanguage: "de"}, "/en.png"},
		{"english with no fallback set", []tmdbImage{frCA, en}, ArtworkOptions{Language: "fr-FR"}, "/en.png"},
		{"textless when no english", []tmdbImage{frCA, neutral, ja}, ArtworkOptions{Language: "fr-FR"}, "/neutral.png"},
		{"none rather than another country or language", []tmdbImage{frCA, ja}, ArtworkOptions{Language: "fr-FR"}, ""},
		{"providers country names the country", []tmdbImage{frCA, frFR, en}, ArtworkOptions{Language: "fr", WatchProvidersCountry: "CA"}, "/fr-ca.png"},
		{"english request excludes other english countries", []tmdbImage{en, neutral}, ArtworkOptions{Language: "en-GB"}, "/neutral.png"},
		{"no country leaves the option inert", []tmdbImage{frCA, en}, ArtworkOptions{Language: "fr"}, "/fr-ca.png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := tc.opts
			opts.LogoCountryOnly = true
			if got := selectLogo(tc.logos, opts); got != tc.want {
				t.Errorf("selected %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLogoCountryOnlyLeavesPostersAlone(t *testing.T) {
	posters := []tmdbImage{img("/fr-ca.jpg", "fr", "CA", 9)}
	opts := ArtworkOptions{Language: "fr-FR", LogoCountryOnly: true}
	if got := selectImagePath(posters, "/default.jpg", "fr", opts); got != "/fr-ca.jpg" {
		t.Errorf("poster selected %q, want /fr-ca.jpg", got)
	}
}

// slowHorses is TMDB's logo set for tt5875444 (tv 95480) in fr, en and null, as
// served on 3 Dec 2026. It carries French logos for Canada and none for France.
func slowHorses() map[string]any {
	logo := func(path, lang, country string, votes float64) map[string]any {
		return map[string]any{"file_path": path, "iso_639_1": lang, "iso_3166_1": country, "vote_average": votes}
	}
	return map[string]any{
		"name":           "Slow Horses",
		"first_air_date": "2022-04-01",
		"poster_path":    "/poster.jpg",
		"images": map[string]any{
			"logos": []map[string]any{
				logo("/peE0Gab2MWjXPlAYhakxjHciNPr.png", "en", "US", 3.334),
				logo("/2zTYCYPEOck6BsFfjj7SDMBoCRJ.png", "en", "US", 3.334),
				logo("/bhBBW3g9xVBGsRd5tyAiaygiM5w.png", "en", "US", 3.334),
				logo("/c1Gcf12DFh4cEMShrYAjcu32GX4.png", "en", "US", 2.278),
				logo("/tJ4psZpNK2110gbw6ZHphqp1WTj.png", "en", "US", 0.166),
				logo("/uhlIJXzqpLB2zUxZAEdwfGRGR7U.png", "fr", "CA", 0.166),
				logo("/pg348MqgP7qvhVEfWWk7jRHPARf.png", "fr", "CA", 0.166),
				logo("/wmTdMKfsYWCPILmCQFNoCYyJjq2.png", "fr", "CA", 0.166),
				logo("/uxKCXfqYwgq7zKcXZSmpWkFesh0.png", "en", "US", 0),
				logo("/6lQj6ouGkKYJEHBo1k434Ipp85r.png", "en", "US", 0),
				logo("/xsavRWNYs1TnKQYQgQL7quAJV0m.png", "fr", "CA", 0),
			},
		},
	}
}

func TestSlowHorsesFrenchFranceLogo(t *testing.T) {
	tm, _ := tmdbStub(t, slowHorses())

	meta, err := tm.FetchArtwork(context.Background(), "tv", "95480", ArtworkOptions{Language: "fr-FR"})
	if err != nil {
		t.Fatalf("FetchArtwork: %v", err)
	}
	if !strings.HasSuffix(meta.LogoURL, "/uhlIJXzqpLB2zUxZAEdwfGRGR7U.png") {
		t.Errorf("option off: LogoURL = %q, want the fr-CA logo as the only French one", meta.LogoURL)
	}

	meta, err = tm.FetchArtwork(context.Background(), "tv", "95480", ArtworkOptions{Language: "fr-FR", LogoCountryOnly: true})
	if err != nil {
		t.Fatalf("FetchArtwork: %v", err)
	}
	if !strings.HasSuffix(meta.LogoURL, "/peE0Gab2MWjXPlAYhakxjHciNPr.png") {
		t.Errorf("option on: LogoURL = %q, want the top English logo", meta.LogoURL)
	}
}
