package compose

import (
	"context"
	"errors"
	"sync"
	"time"

	"xrdb_rewrite/internal/logging"
	"xrdb_rewrite/internal/provider"
)

// choicesTTL is how long one title's merged artwork list is held.
const (
	choicesTTL = time.Hour
	// partialChoicesTTL holds a list one source failed to add to.
	partialChoicesTTL = time.Minute
)

// choicesLimit bounds the held lists.
const choicesLimit = 64

type choicesEntry struct {
	art     *provider.TitleArtwork
	expires time.Time
}

type choicesCache struct {
	mu      sync.Mutex
	entries map[string]choicesEntry
}

func (c *choicesCache) get(key string) (*provider.TitleArtwork, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || time.Now().After(e.expires) {
		return nil, false
	}
	return e.art, true
}

func (c *choicesCache) put(key string, art *provider.TitleArtwork, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]choicesEntry)
	}
	now := time.Now()
	for k, e := range c.entries {
		if now.After(e.expires) {
			delete(c.entries, k)
		}
	}
	if len(c.entries) >= choicesLimit {
		for k := range c.entries {
			delete(c.entries, k)
			break
		}
	}
	c.entries[key] = choicesEntry{art: art, expires: now.Add(ttl)}
}

var errNoTMDB = errors.New("artwork choices need a TMDB key")

// ArtworkChoices lists every poster, backdrop and logo TMDB, Fanart.tv and
// MediUX hold for a title. TMDB names the title; a source that fails is left
// out of the list.
func (p *Pipeline) ArtworkChoices(ctx context.Context, kind, id string) (*provider.TitleArtwork, error) {
	t := p.TMDBClient()
	if t == nil || !t.HasCredentials() {
		return nil, errNoTMDB
	}
	key := kind + "|" + id
	if art, ok := p.choices.get(key); ok {
		return art, nil
	}
	art, err := t.ListArtwork(ctx, kind, id)
	if err != nil {
		return nil, err
	}
	type result struct {
		source  string
		choices []provider.ArtworkChoice
		err     error
	}
	var wg sync.WaitGroup
	results := make(chan result, 2)
	if f, ok := p.providers.Get("fanart").(*provider.Fanart); ok && f.HasCredentials() {
		fanartID := art.TMDBID
		if art.Kind == "series" {
			fanartID = art.TVDBID
		}
		if fanartID != "" {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c, err := f.ListArtwork(ctx, art.Kind, fanartID)
				results <- result{"fanart", c, err}
			}()
		}
	}
	if m, ok := p.providers.Get("mediux").(*provider.MediUX); ok {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := m.ListArtwork(ctx, art.Kind, art.TMDBID)
			results <- result{"mediux", c, err}
		}()
	}
	wg.Wait()
	close(results)
	bySource := map[string][]provider.ArtworkChoice{}
	partial := false
	for r := range results {
		if r.err != nil {
			partial = partial || !provider.IsNotFound(r.err)
			p.log().DebugContext(ctx, "An artwork source listed nothing for the picker",
				"id", logging.RequestID(ctx), "source", r.source, "tmdb_id", art.TMDBID, "error", r.err)
			continue
		}
		bySource[r.source] = r.choices
	}
	merged := *art
	merged.Choices = append([]provider.ArtworkChoice(nil), art.Choices...)
	merged.Choices = append(merged.Choices, bySource["fanart"]...)
	merged.Choices = append(merged.Choices, bySource["mediux"]...)
	switch {
	case ctx.Err() != nil: // The caller left, so the list may be short.
	case partial:
		p.choices.put(key, &merged, partialChoicesTTL)
	default:
		p.choices.put(key, &merged, choicesTTL)
	}
	return &merged, nil
}
