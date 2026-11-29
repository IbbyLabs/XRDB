// Package warm reads the titles a Stremio addon lists so their artwork can be
// rendered into the cache before anyone asks for it.
package warm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// maxBodyBytes caps a single manifest or catalogue response. An addon is not a
// trusted source, and an unbounded read is a memory hole.
const maxBodyBytes = 4 << 20

// maxCataloguePages bounds how many pages one catalogue is read for.
const maxCataloguePages = 50

// manifest is the part of a Stremio addon manifest this needs: what catalogues
// it serves.
type manifest struct {
	Catalogs []catalogue `json:"catalogs"`
}

type catalogue struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Extra []struct {
		Name string `json:"name"`
	} `json:"extra"`
	ExtraSupported []string `json:"extraSupported"`
}

// pages reports whether the catalogue declares the skip extra.
func (c catalogue) pages() bool {
	for _, e := range c.Extra {
		if e.Name == "skip" {
			return true
		}
	}
	for _, name := range c.ExtraSupported {
		if name == "skip" {
			return true
		}
	}
	return false
}

type catalogPage struct {
	Metas []Title `json:"metas"`
}

// Title is one catalogue entry and the artwork URLs the addon gives for it.
type Title struct {
	ID         string `json:"id"`
	Poster     string `json:"poster"`
	Background string `json:"background"`
	Logo       string `json:"logo"`
}

// Art is the artwork URL the addon gives for surface: poster, backdrop or logo.
func (t Title) Art(surface string) string {
	switch surface {
	case "poster":
		return t.Poster
	case "backdrop":
		return t.Background
	case "logo":
		return t.Logo
	}
	return ""
}

// Client reads catalogues from a Stremio addon.
type Client struct {
	HTTP *http.Client
}

// baseOf turns a manifest URL into the addon root the catalogue paths hang off.
func baseOf(manifestURL string) string {
	return strings.TrimSuffix(strings.TrimSpace(manifestURL), "/manifest.json")
}

func (c *Client) get(ctx context.Context, url string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("warm: build request: %w", err)
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("warm: get: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("warm: http %d for %s", resp.StatusCode, url)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxBodyBytes)).Decode(into)
}

// IDs returns the media ids every catalogue of the addon lists, in the order
// the addon gives them, deduplicated and capped at limit.
func (c *Client) IDs(ctx context.Context, manifestURL string, limit int) ([]string, error) {
	titles, err := c.Titles(ctx, manifestURL, limit)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(titles))
	for i, t := range titles {
		ids[i] = t.ID
	}
	return ids, nil
}

// Titles returns the entries every catalogue of the addon lists, in the order
// the addon gives them, deduplicated by id and capped at limit. A catalogue
// that declares skip is read page by page until the limit, an empty page, a
// page with no ids new to that catalogue, or maxCataloguePages. A catalogue that fails is skipped
// rather than failing the batch: one broken catalogue should not cost the warm
// run every other title.
func (c *Client) Titles(ctx context.Context, manifestURL string, limit int) ([]Title, error) {
	if limit <= 0 {
		return nil, nil
	}
	base := baseOf(manifestURL)
	if base == "" {
		return nil, fmt.Errorf("warm: empty manifest URL")
	}

	var mf manifest
	if err := c.get(ctx, base+"/manifest.json", &mf); err != nil {
		return nil, err
	}

	seen := make(map[string]bool, limit)
	out := make([]Title, 0, limit)
	for _, cat := range mf.Catalogs {
		if len(out) >= limit {
			break
		}
		if cat.Type == "" || cat.ID == "" {
			continue
		}
		out = c.readCatalogue(ctx, base, cat, limit, seen, out)
	}
	return out, nil
}

// readCatalogue appends the catalogue's new titles to out, paging when it
// declares skip.
func (c *Client) readCatalogue(ctx context.Context, base string, cat catalogue, limit int, seen map[string]bool, out []Title) []Title {
	skip := 0
	own := make(map[string]bool)
	for p := 0; p < maxCataloguePages && len(out) < limit; p++ {
		url := fmt.Sprintf("%s/catalog/%s/%s.json", base, cat.Type, cat.ID)
		if skip > 0 {
			url = fmt.Sprintf("%s/catalog/%s/%s/skip=%d.json", base, cat.Type, cat.ID, skip)
		}
		var page catalogPage
		if err := c.get(ctx, url, &page); err != nil {
			return out
		}
		fresh := 0
		for _, m := range page.Metas {
			if m.ID == "" {
				continue
			}
			if !own[m.ID] {
				own[m.ID] = true
				fresh++
			}
			if seen[m.ID] {
				continue
			}
			seen[m.ID] = true
			out = append(out, m)
			if len(out) >= limit {
				return out
			}
		}
		if !cat.pages() || len(page.Metas) == 0 || fresh == 0 {
			return out
		}
		skip += len(page.Metas)
	}
	return out
}
