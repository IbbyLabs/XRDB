package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// ArtworkChoice is one image a source offers for a title on one surface.
type ArtworkChoice struct {
	Source  string `json:"source"`
	Surface string `json:"surface"` // poster|backdrop|logo
	URL     string `json:"url"`
	Thumb   string `json:"thumb"`
	// Language is the image's language code; "" is textless.
	Language string  `json:"language"`
	Score    float64 `json:"score,omitempty"`
	Votes    int     `json:"votes,omitempty"`
	// Likes is Fanart's like count, or the downloads of the MediUX set.
	Likes  int `json:"likes,omitempty"`
	Width  int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
}

// TitleArtwork is what TMDB knows about a title, with every image it holds.
type TitleArtwork struct {
	Kind   string `json:"kind"` // movie|series
	TMDBID string `json:"tmdbId"`
	IMDbID string `json:"imdbId,omitempty"`
	TVDBID string `json:"tvdbId,omitempty"`
	Title  string `json:"title"`
	Year   int    `json:"year,omitempty"`
	// OriginalLanguage is the language the title was made in.
	OriginalLanguage string          `json:"originalLanguage,omitempty"`
	Choices          []ArtworkChoice `json:"choices"`
}

const tmdbOriginal = tmdbImageBase + "/original"

// ListArtwork returns every poster, backdrop and logo TMDB holds for a title,
// in all languages.
func (t *TMDB) ListArtwork(ctx context.Context, kind, id string) (*TitleArtwork, error) {
	apiKey, readToken := t.credentials(ctx)
	if apiKey == "" && readToken == "" {
		return nil, fmt.Errorf("tmdb: no api key or read token configured: %w", ErrNotConfigured)
	}
	tmdbID, resolvedType, _, _, err := t.resolveID(ctx, kind, id)
	if err != nil {
		return nil, fmt.Errorf("tmdb: resolve id %q: %w", id, err)
	}
	var result struct {
		Title            string `json:"title"`
		Name             string `json:"name"`
		ReleaseDate      string `json:"release_date"`
		FirstAirDate     string `json:"first_air_date"`
		OriginalLanguage string `json:"original_language"`
		IMDbID           string `json:"imdb_id"`
		ExternalIDs      struct {
			IMDbID string `json:"imdb_id"`
			TVDBID int    `json:"tvdb_id"`
		} `json:"external_ids"`
		Images struct {
			Posters   []tmdbImage `json:"posters"`
			Backdrops []tmdbImage `json:"backdrops"`
			Logos     []tmdbImage `json:"logos"`
		} `json:"images"`
	}
	path := t.base() + "/" + resolvedType + "/" + url.PathEscape(tmdbID) + "?append_to_response=images,external_ids"
	if err := t.get(ctx, path, &result); err != nil {
		return nil, err
	}
	out := &TitleArtwork{Kind: "movie", TMDBID: tmdbID, Title: result.Title, OriginalLanguage: result.OriginalLanguage}
	if resolvedType == "tv" {
		out.Kind = "series"
		out.Title = result.Name
	}
	out.IMDbID = result.IMDbID
	if out.IMDbID == "" {
		out.IMDbID = result.ExternalIDs.IMDbID
	}
	if result.ExternalIDs.TVDBID > 0 {
		out.TVDBID = strconv.Itoa(result.ExternalIDs.TVDBID)
	}
	date := result.ReleaseDate
	if date == "" {
		date = result.FirstAirDate
	}
	if len(date) >= 4 {
		out.Year, _ = strconv.Atoi(date[:4])
	}
	add := func(surface, thumbSize string, images []tmdbImage) {
		for _, img := range images {
			if img.FilePath == "" || strings.HasSuffix(strings.ToLower(img.FilePath), ".svg") {
				continue
			}
			lang := ""
			if img.Iso639 != nil {
				lang = *img.Iso639
			}
			out.Choices = append(out.Choices, ArtworkChoice{
				Source: "tmdb", Surface: surface, Language: lang,
				URL:   tmdbOriginal + img.FilePath,
				Thumb: tmdbImageBase + "/" + thumbSize + img.FilePath,
				Score: img.VoteAverage, Votes: img.VoteCount,
				Width: img.Width, Height: img.Height,
			})
		}
	}
	add("poster", "w342", result.Images.Posters)
	add("backdrop", "w300", result.Images.Backdrops)
	add("logo", "w300", result.Images.Logos)
	return out, nil
}

// TMDBImageAt returns a TMDB image URL at the resolution a render of this size
// fetches. Other URLs come back unchanged.
func TMDBImageAt(raw, surface, size string) string {
	path, ok := strings.CutPrefix(raw, tmdbOriginal)
	if !ok || size == "large" || size == "4k" {
		return raw
	}
	switch surface {
	case "poster":
		return tmdbImageBase + "/w780" + path
	case "backdrop", "thumbnail":
		return tmdbImageBase + "/w1280" + path
	}
	return raw
}

type fanartListImage struct {
	URL   string     `json:"url"`
	Lang  fanartLang `json:"lang"`
	Likes string     `json:"likes"`
}

// ListArtwork returns every image Fanart.tv holds for a title. A movie is
// looked up by TMDB or IMDb id, a series by TVDB id.
func (f *Fanart) ListArtwork(ctx context.Context, kind, id string) ([]ArtworkChoice, error) {
	if f.cred(ctx) == "" {
		return nil, fmt.Errorf("fanart: no api key configured: %w", ErrNotConfigured)
	}
	raw, err := f.fetchRecord(ctx, kind, id)
	if err != nil {
		return nil, err
	}
	surfaces := []struct {
		surface string
		keys    []string
	}{
		{"poster", []string{"movieposter", "tvposter"}},
		{"backdrop", []string{"moviebackground", "showbackground"}},
		{"logo", []string{"hdmovielogo", "hdtvlogo", "movielogo", "clearlogo"}},
	}
	var out []ArtworkChoice
	for _, s := range surfaces {
		for _, key := range s.keys {
			data, ok := raw[key]
			if !ok {
				continue
			}
			var images []fanartListImage
			if err := json.Unmarshal(data, &images); err != nil {
				continue
			}
			for _, img := range images {
				if img.URL == "" {
					continue
				}
				lang := string(img.Lang)
				if lang == "00" {
					lang = ""
				}
				likes, _ := strconv.Atoi(img.Likes)
				out = append(out, ArtworkChoice{
					Source: "fanart", Surface: s.surface, Language: lang,
					URL: img.URL, Thumb: fanartPreview(img.URL), Likes: likes,
				})
			}
		}
	}
	return out, nil
}

// fanartPreview is the small copy Fanart.tv serves beside every image.
func fanartPreview(u string) string {
	return strings.Replace(u, "assets.fanart.tv/fanart/", "assets.fanart.tv/preview/", 1)
}

// ListArtwork returns every poster and backdrop MediUX holds for a numeric
// TMDB id, most downloaded set first.
func (m *MediUX) ListArtwork(ctx context.Context, kind, tmdbID string) ([]ArtworkChoice, error) {
	tmdbID = strings.TrimSpace(tmdbID)
	if !isNumericID(tmdbID) {
		return nil, fmt.Errorf("mediux: needs a numeric TMDB id, got %q: %w", tmdbID, errNotFound)
	}
	family := mediuxFamily(kind)
	mediuxID, err := m.resolve(ctx, family, tmdbID)
	if err != nil {
		return nil, err
	}
	var sets []mediuxSetSummary
	if err := m.get(ctx, "/"+family+"/"+mediuxID+"/sets", &sets); err != nil {
		return nil, err
	}
	var assets mediuxAssets
	if err := m.get(ctx, "/"+family+"/"+mediuxID+"/assets", &assets); err != nil {
		return nil, err
	}
	downloads := make(map[int]int, len(sets))
	for _, s := range sets {
		downloads[s.ID] = s.DownloadCount
	}
	var out []ArtworkChoice
	add := func(surface string, list []mediuxAsset) {
		start := len(out)
		for i := range list {
			a := &list[i]
			if a.ID == "" {
				continue
			}
			likes := 0
			if a.Set != nil {
				likes = downloads[a.Set.ID]
			}
			u := m.imageURL(a)
			out = append(out, ArtworkChoice{Source: "mediux", Surface: surface, URL: u, Thumb: u, Likes: likes})
		}
		sort.SliceStable(out[start:], func(i, j int) bool { return out[start+i].Likes > out[start+j].Likes })
	}
	add("poster", assets.Posters)
	add("backdrop", assets.Backdrops)
	return out, nil
}
