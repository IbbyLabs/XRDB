package compose

import (
	"image"
	"image/color"
	"strings"

	"xrdb_rewrite/internal/imageconfig"
)

const (
	// watchedBarHeight is the bar's thickness at scale 1, in pixels.
	watchedBarHeight  = 10
	watchedTrackAlpha = 150
)

// drawWatchedBar draws the owner's progress, 1-100, as a thin bar along the
// poster's bottom edge. A bottom aggregate bar keeps that edge, so the watched
// bar sits on top of it.
func drawWatchedBar(base *image.NRGBA, pct int, cfg imageconfig.Config) {
	if pct <= 0 {
		return
	}
	if pct > 100 {
		pct = 100
	}
	b := base.Bounds()
	scale := frameScale("poster", b.Dx(), cfg.Size)
	heightPct := cfg.WatchedBarScale
	if heightPct == 0 {
		heightPct = 100
	}
	h := int(watchedBarHeight*scale*float64(heightPct)/100 + 0.5)
	if h < 2 {
		h = 2
	}
	bottom := b.Max.Y
	if cfg.AggregateBar && strings.ToLower(cfg.AggregateBarPos) != "top" {
		barPct := cfg.AggregateBarScale
		if barPct == 0 {
			barPct = 100
		}
		aggH := int(10*scale*float64(barPct)/100 + 0.5)
		off := int(float64(cfg.AggregateBarOffset)*scale + 0.5)
		if top := b.Max.Y - aggH - off; top < bottom {
			bottom = top
		}
	}
	track := image.Rect(b.Min.X, bottom-h, b.Max.X, bottom)
	fill, trackColor := watchedBarColors(base, track, cfg.WatchedBarColor)
	blendRect(base, track, trackColor)
	fillW := b.Dx() * pct / 100
	if fillW < 1 {
		fillW = 1
	}
	blendRect(base, image.Rect(b.Min.X, bottom-h, b.Min.X+fillW, bottom), fill)
}

// watchedBarColors returns the fill and track. With no custom colour the fill
// contrasts with the art inside r; the track always contrasts with the fill.
func watchedBarColors(base *image.NRGBA, r image.Rectangle, custom string) (fill, track color.NRGBA) {
	fill, err := parseHexColor(custom)
	if err != nil {
		lum := uint8(meanLuminance(base.SubImage(r).(*image.NRGBA)) * 255)
		fill = contrastingInk(color.NRGBA{R: lum, G: lum, B: lum, A: 255})
	}
	track = contrastingInk(fill)
	track.A = watchedTrackAlpha
	return fill, track
}

func blendRect(dst *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			blendPixel(dst, x, y, c)
		}
	}
}
