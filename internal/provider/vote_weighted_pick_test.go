package provider

import "testing"

// Shaped on Dune: Part Two's TMDB posters: a 10.0 from 4 votes and a 6.03 from 99.
func TestPickWeighsVoteCount(t *testing.T) {
	fr := "fr"
	images := []tmdbImage{
		{FilePath: "/few-votes.jpg", Iso639: &fr, VoteAverage: 10, VoteCount: 4},
		{FilePath: "/many-votes.jpg", Iso639: &fr, VoteAverage: 6.03, VoteCount: 99},
		{FilePath: "/unvoted.jpg", Iso639: &fr},
	}
	if got := selectImagePath(images, "/canonical-en.jpg", "fr", ArtworkOptions{}); got != "/many-votes.jpg" {
		t.Fatalf("want /many-votes.jpg, got %q", got)
	}
}

func TestPickStillPrefersHigherScoreAtEqualVotes(t *testing.T) {
	images := []tmdbImage{
		{FilePath: "/lower.jpg", VoteAverage: 5.3, VoteCount: 20},
		{FilePath: "/higher.jpg", VoteAverage: 6.1, VoteCount: 20},
	}
	if got := selectImagePath(images, "", "", ArtworkOptions{TextPreference: "textless"}); got != "/higher.jpg" {
		t.Fatalf("want /higher.jpg, got %q", got)
	}
}

func TestAlternativeRanksByWeightedScore(t *testing.T) {
	en := "en"
	images := []tmdbImage{
		{FilePath: "/canonical.jpg", Iso639: &en, VoteAverage: 6, VoteCount: 300},
		{FilePath: "/few-votes.jpg", Iso639: &en, VoteAverage: 10, VoteCount: 2},
		{FilePath: "/runner-up.jpg", Iso639: &en, VoteAverage: 5.8, VoteCount: 80},
		{FilePath: "/third.jpg", Iso639: &en, VoteAverage: 5.5, VoteCount: 60},
	}
	got := selectImagePath(images, "/canonical.jpg", "en", ArtworkOptions{TextPreference: "alternative"})
	if got != "/third.jpg" {
		t.Fatalf("alternative skips the top non-default candidate; want /third.jpg, got %q", got)
	}
}
