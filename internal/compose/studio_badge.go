package compose

import (
	"image"
	"slices"
	"sort"
	"sync/atomic"

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/provider"
)

// knownStudios ranks TMDB company ids, the name people know a title by first. A
// title's own company order puts financiers ahead of them.
var knownStudios = []int{
	420,    // Marvel Studios
	3,      // Pixar
	1,      // Lucasfilm
	184898, // DC Studios
	128064, // DC Films
	10342,  // Studio Ghibli
	41077,  // A24
	6125,   // Walt Disney Animation Studios
	6704,   // Illumination
	521,    // DreamWorks Animation
	2251,   // Sony Pictures Animation
	3172,   // Blumhouse Productions
	3268,   // HBO
	21444,  // MAPPA
	31058,  // WIT STUDIO
	3756,   // CoMix Wave Films
	12288,  // Nintendo
	125281, // PlayStation Productions
	11537,  // LAIKA
	297,    // Aardman
	174,    // Warner Bros. Pictures
	33,     // Universal Pictures
	4,      // Paramount Pictures
	5,      // Columbia Pictures
	127928, // 20th Century Studios
	25,     // 20th Century Fox
	2,      // Walt Disney Pictures
	923,    // Legendary Pictures
	1632,   // Lionsgate
	882,    // TOHO
	694,    // StudioCanal
	21,     // Metro-Goldwyn-Mayer
	178464, // Netflix
	80893,  // BBC Studios
	15990,  // FX Productions
	11073,  // Sony Pictures Television
	7,      // DreamWorks Pictures
}

// aheadOfNetworks are the studios a show is known by over the network it airs on.
var aheadOfNetworks = map[int]bool{
	marvelStudios: true,
	3:             true, // Pixar
	1:             true, // Lucasfilm
}

// marvelStudios has lettering cut out of a solid block.
const marvelStudios = 420

var studioRank = func() map[int]int {
	rank := make(map[int]int, len(knownStudios))
	for i, id := range knownStudios {
		rank[id] = i
	}
	return rank
}()

// titleStudios picks up to limit logos. A show leads with its network unless it is
// anime or by one of aheadOfNetworks, and a movie with its best known studio.
func titleStudios(meta *provider.MediaMeta, limit int) []provider.Studio {
	var known []provider.Studio
	for _, c := range meta.Companies {
		if _, ok := studioRank[c.ID]; ok && c.LogoPath != "" {
			known = append(known, c)
		}
	}
	sort.SliceStable(known, func(i, j int) bool { return studioRank[known[i].ID] < studioRank[known[j].ID] })
	ranked := slices.Concat(meta.Networks, known)
	if meta.IsAnime || len(known) > 0 && aheadOfNetworks[known[0].ID] {
		ranked = slices.Concat(known, meta.Networks)
	}
	var out []provider.Studio
	seen := map[string]bool{}
	for _, c := range ranked {
		key := providerMatchKey(c.Name)
		if key == "" {
			key = c.Name
		}
		if len(out) == limit || c.LogoPath == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	return out
}

var studioStripSize = logoStripSize{tileH: 88, padX: 22, radius: 20, maxW: 234, maxH: 54, tallMaxH: 68, bareMaxW: 280, bareMaxH: 72}

// drawStudioBadge draws the logo of the studio or network behind a title. It
// reports false when an outage kept a logo off the artwork.
func drawStudioBadge(base *image.NRGBA, meta *provider.MediaMeta, scale float64, occ *occupancy, cfg imageconfig.Config) bool {
	studios := titleStudios(meta, max(1, cfg.StudioMax))
	scale = capStripScale(scale, base.Bounds().Dy(), studioStripSize)
	if cfg.StudioScale != 0 {
		scale *= float64(cfg.StudioScale) / 100
	}
	pos := cfg.StudioPos
	if pos == "" {
		pos = "tl"
	}
	strip := logoStripOpts{
		size: studioStripSize, style: cfg.StudioStyle, pos: pos,
		offsetX: cfg.StudioOffsetX, offsetY: cfg.StudioOffsetY,
		noShadow: !cfg.BadgeShadow, frost: cfg.BadgeFrost,
	}
	var outage atomic.Bool
	fetched := fetchMarks(len(studios), func(i int) logoMark {
		raw, down := fetchTMDBLogo(wideLogoSize, studios[i].LogoPath)
		if down {
			outage.Store(true)
		}
		if raw == nil {
			return logoMark{}
		}
		if studios[i].ID == marvelStudios {
			raw = fillCutouts(trimTransparent(raw))
		}
		return strip.markFor(raw)
	})
	marks := fetched[:0]
	for _, m := range fetched {
		if m.img != nil {
			marks = append(marks, m)
		}
	}
	drawLogoStrip(base, marks, scale, occ, strip)
	return !outage.Load()
}
