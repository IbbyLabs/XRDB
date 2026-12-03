package provider

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestIsNotFound(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"http 404", HTTPFault("mdblist", 404), true},
		{"http 410", HTTPFault("mdblist", 410), true},
		{"http 500", HTTPFault("mdblist", 500), false},
		{"wrapped sentinel", fmt.Errorf("mediux: no set for %q: %w", "1", errNotFound), true},
		{"tmdb 404", fmt.Errorf("tmdb: %w", &tmdbStatusError{Code: 404, Path: "/movie/1"}), true},
		{"tmdb 401", &tmdbStatusError{Code: 401, Path: "/movie/1"}, false},
		{"episode", ErrEpisodeNotFound, true},
		{"not configured", fmt.Errorf("x: %w", ErrNotConfigured), false},
		{"rate limited", &RateLimitError{Source: "x", Status: 429}, false},
		{"plain", errors.New("boom"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsNotFound(tc.err); got != tc.want {
				t.Errorf("IsNotFound(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestMissingCredentialIsNotConfigured(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		fetch func() error
	}{
		{"mediux", func() error { _, err := NewMediUX("").Fetch(ctx, "movie", "603"); return err }},
		{"mdblist", func() error { _, err := (&MDBList{}).Fetch(ctx, "movie", "tt1"); return err }},
		{"omdb", func() error { _, err := (&OMDB{}).Fetch(ctx, "movie", "tt1"); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.fetch()
			if !errors.Is(err, ErrNotConfigured) {
				t.Errorf("err = %v, want ErrNotConfigured", err)
			}
			if IsNotFound(err) || RecordsAgainstHealth(err) {
				t.Errorf("a missing credential classified as not-found or a fault: %v", err)
			}
		})
	}
}

func TestErrorSummary(t *testing.T) {
	long := errors.New(strings.Repeat("x", 500))
	cases := []struct {
		name    string
		err     error
		want    string
		absent  []string
		maxRune int
	}{
		{"nil", nil, "", nil, 0},
		{"plain", errors.New("mediux: decode: unexpected EOF"), "mediux: decode: unexpected EOF", nil, 0},
		{"url error", &url.Error{Op: "Get", URL: "https://api.example.com/v1/title?apikey=s3cret&i=tt1", Err: errors.New("dial tcp: refused")},
			"", []string{"s3cret", "apikey", "tt1"}, 0},
		{"wrapped url", fmt.Errorf("omdb: request: %w", errors.New(`Get "https://api.example.com/k3y/path?token=s3cret": timeout`)),
			"", []string{"s3cret", "k3y"}, 0},
		{"bearer", errors.New("upstream said: Authorization: Bearer abc.def.ghi rejected"), "", []string{"abc.def.ghi"}, 0},
		{"key value", errors.New("bad request api_key=s3cret, token: t0k"), "", []string{"s3cret", "t0k"}, 0},
		{"multiline", errors.New("first\nsecond\tthird"), "first second third", nil, 0},
		{"long", long, "", nil, errorSummaryMax},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ErrorSummary(tc.err)
			if tc.want != "" && got != tc.want {
				t.Errorf("ErrorSummary = %q, want %q", got, tc.want)
			}
			for _, s := range tc.absent {
				if strings.Contains(got, s) {
					t.Errorf("ErrorSummary = %q still carries %q", got, s)
				}
			}
			if tc.maxRune > 0 && len([]rune(got)) > tc.maxRune {
				t.Errorf("ErrorSummary is %d runes, cap %d", len([]rune(got)), tc.maxRune)
			}
			if strings.ContainsAny(got, "\n\r") {
				t.Errorf("ErrorSummary = %q spans lines", got)
			}
		})
	}
}
