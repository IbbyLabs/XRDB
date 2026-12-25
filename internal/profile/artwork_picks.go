package profile

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// MaxArtworkPicks bounds how many titles one profile can choose artwork for.
const MaxArtworkPicks = 500

// ArtworkPick is an image the owner chose for one title on one surface. Picks
// sit beside the config like the preview, so they never travel in a URL.
type ArtworkPick struct {
	Kind    string `json:"kind"` // movie|series
	TMDBID  string `json:"tmdbId"`
	IMDbID  string `json:"imdbId,omitempty"`
	Title   string `json:"title,omitempty"`
	Year    int    `json:"year,omitempty"`
	Surface string `json:"surface"` // poster|backdrop|logo
	Source  string `json:"source"`  // tmdb|fanart|mediux
	URL     string `json:"url"`
	Thumb   string `json:"thumb,omitempty"`
	// Language is the image's language code; "" is textless.
	Language string `json:"language,omitempty"`
}

var pickHosts = map[string]string{
	"tmdb":   "image.tmdb.org",
	"fanart": "assets.fanart.tv",
	"mediux": "img.mediux.io",
}

// pickURLAllowed reports whether u is an https URL on the source's own image
// host, which is all a pick may ever point at.
func pickURLAllowed(source, raw string) bool {
	host, ok := pickHosts[source]
	if !ok || raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "https" && strings.EqualFold(u.Host, host) && u.User == nil
}

func isDigits(s string) bool {
	if s == "" || len(s) > 12 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ValidateArtworkPicks checks every pick and drops duplicates of the same title
// and surface, keeping the last.
func ValidateArtworkPicks(picks []ArtworkPick) ([]ArtworkPick, error) {
	if len(picks) > MaxArtworkPicks {
		return nil, fmt.Errorf("%w: at most %d artwork picks", ErrInvalidProfile, MaxArtworkPicks)
	}
	seen := map[string]int{}
	out := make([]ArtworkPick, 0, len(picks))
	for _, p := range picks {
		p.Kind = strings.ToLower(strings.TrimSpace(p.Kind))
		p.Surface = strings.ToLower(strings.TrimSpace(p.Surface))
		p.Source = strings.ToLower(strings.TrimSpace(p.Source))
		p.IMDbID = strings.TrimSpace(p.IMDbID)
		if p.Kind != "movie" && p.Kind != "series" {
			return nil, fmt.Errorf("%w: artwork pick kind must be movie or series", ErrInvalidProfile)
		}
		if p.Surface != "poster" && p.Surface != "backdrop" && p.Surface != "logo" {
			return nil, fmt.Errorf("%w: artwork pick surface must be poster, backdrop or logo", ErrInvalidProfile)
		}
		if !isDigits(p.TMDBID) {
			return nil, fmt.Errorf("%w: artwork pick needs a numeric TMDB id", ErrInvalidProfile)
		}
		if p.IMDbID != "" && (!strings.HasPrefix(p.IMDbID, "tt") || !isDigits(p.IMDbID[2:])) {
			return nil, fmt.Errorf("%w: artwork pick has an invalid IMDb id", ErrInvalidProfile)
		}
		if !pickURLAllowed(p.Source, p.URL) {
			return nil, fmt.Errorf("%w: artwork pick URL must be on the %s image host", ErrInvalidProfile, p.Source)
		}
		if p.Thumb != "" && !pickURLAllowed(p.Source, p.Thumb) {
			p.Thumb = ""
		}
		if len(p.Title) > 200 {
			p.Title = p.Title[:200]
		}
		if len(p.Language) > 8 {
			p.Language = ""
		}
		key := p.Kind + "|" + p.TMDBID + "|" + p.Surface
		if i, dup := seen[key]; dup {
			out[i] = p
			continue
		}
		seen[key] = len(out)
		out = append(out, p)
	}
	return out, nil
}

func encodeArtworkPicks(picks []ArtworkPick) (string, error) {
	if len(picks) == 0 {
		return "", nil
	}
	b, err := json.Marshal(picks)
	if err != nil {
		return "", fmt.Errorf("encode artwork picks: %w", err)
	}
	return string(b), nil
}

// decodeArtworkPicks reads stored picks. Unreadable content loads as none, so
// the profile itself still loads.
func decodeArtworkPicks(raw string) []ArtworkPick {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var picks []ArtworkPick
	if err := json.Unmarshal([]byte(raw), &picks); err != nil {
		return nil
	}
	return picks
}

// PickFor returns the pick for a render of id on surface, or nil. id is any of
// the forms a render URL carries: tt-ids, bare TMDB numbers and the tmdb:,
// movie:, series: and tv: prefixes in either order. kind is the content type
// the request named, "" when it named none.
func (p *Profile) PickFor(id, surface, kind string) *ArtworkPick {
	if p == nil || len(p.ArtworkPicks) == 0 {
		return nil
	}
	if surface != "poster" && surface != "backdrop" && surface != "logo" {
		return nil
	}
	rest := strings.ToLower(strings.TrimSpace(id))
	for {
		matched := false
		if r, ok := strings.CutPrefix(rest, "tmdb:"); ok {
			rest, matched = r, true
		}
		for _, tok := range []string{"movie:", "series:", "tv:"} {
			if r, ok := strings.CutPrefix(rest, tok); ok {
				if kind == "" {
					kind = strings.TrimSuffix(tok, ":")
				}
				rest, matched = r, true
			}
		}
		if !matched {
			break
		}
	}
	if kind == "tv" {
		kind = "series"
	}
	if strings.Contains(rest, ":") {
		return nil
	}
	for i := range p.ArtworkPicks {
		pick := &p.ArtworkPicks[i]
		if pick.Surface != surface {
			continue
		}
		if pick.IMDbID != "" && rest == pick.IMDbID {
			return pick
		}
		if rest == pick.TMDBID && (kind == "" || kind == pick.Kind) {
			return pick
		}
	}
	return nil
}

// SetArtworkPicks replaces the profile's picks alone. It moves updated_at, so
// the version token in its artwork URLs changes and media apps fetch anew.
func (s *Store) SetArtworkPicks(id string, picks []ArtworkPick) error {
	picks, err := ValidateArtworkPicks(picks)
	if err != nil {
		return err
	}
	encoded, err := encodeArtworkPicks(picks)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := s.db.Exec(`UPDATE profiles SET artwork_picks = ?, updated_at = ? WHERE id = ?`, encoded, now, id)
	if err != nil {
		return fmt.Errorf("store artwork picks: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ArtworkPickKey names the title and surface a pick is for.
type ArtworkPickKey struct {
	Kind    string `json:"kind"`
	TMDBID  string `json:"tmdbId"`
	Surface string `json:"surface"`
}

const pickWriteTries = 20

// ChangeArtworkPicks adds or replaces the picks in set and drops those in
// remove, leaving every other stored pick as it is.
func (s *Store) ChangeArtworkPicks(id string, set []ArtworkPick, remove []ArtworkPickKey) error {
	set, err := ValidateArtworkPicks(set)
	if err != nil {
		return err
	}
	drop := make(map[ArtworkPickKey]bool, len(remove))
	for _, k := range remove {
		drop[ArtworkPickKey{strings.ToLower(strings.TrimSpace(k.Kind)), strings.TrimSpace(k.TMDBID), strings.ToLower(strings.TrimSpace(k.Surface))}] = true
	}
	for _, p := range set {
		drop[ArtworkPickKey{p.Kind, p.TMDBID, p.Surface}] = true
	}
	for range pickWriteTries {
		var stored string
		err := s.db.QueryRow(`SELECT artwork_picks FROM profiles WHERE id = ?`, id).Scan(&stored)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("read artwork picks: %w", err)
		}
		var next []ArtworkPick
		for _, p := range decodeArtworkPicks(stored) {
			if !drop[ArtworkPickKey{p.Kind, p.TMDBID, p.Surface}] {
				next = append(next, p)
			}
		}
		if next, err = ValidateArtworkPicks(append(next, set...)); err != nil {
			return err
		}
		encoded, err := encodeArtworkPicks(next)
		if err != nil {
			return err
		}
		now := time.Now().UTC().Format(time.RFC3339Nano)
		res, err := s.db.Exec(`UPDATE profiles SET artwork_picks = ?, updated_at = ? WHERE id = ? AND artwork_picks = ?`, encoded, now, id, stored)
		if err != nil {
			return fmt.Errorf("store artwork picks: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("rows affected: %w", err)
		}
		if n > 0 {
			return nil
		}
	}
	return errors.New("store artwork picks: the stored picks kept changing")
}
