package compose

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"

	"xrdb_rewrite/internal/imageconfig"
	"xrdb_rewrite/internal/render"
)

// saliencyCropOffset returns the (x, y) pixel offset into img that captures
// the most visually active region when cropping to cropW×cropH. It computes
// a coarse gradient-energy map (sampled every step pixels) and slides a
// window of the target size across each axis to maximise total energy.
//
// When only one axis overflows the target size (the typical case when scaling
// to cover), only that axis uses saliency; the other is centred normally.
func saliencyCropOffset(img *image.NRGBA, cropW, cropH int) (offX, offY int) {
	b := img.Bounds()
	iW, iH := b.Dx(), b.Dy()

	maxOffX := iW - cropW
	maxOffY := iH - cropH
	if maxOffX < 0 {
		maxOffX = 0
	}
	if maxOffY < 0 {
		maxOffY = 0
	}

	const step = 4

	colScore := make([]float64, iW)
	rowScore := make([]float64, iH)

	lum := func(c color.NRGBA) float64 {
		return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}

	for y := step; y < iH-step; y += step {
		for x := step; x < iW-step; x += step {
			c := img.NRGBAAt(x, y)
			r := img.NRGBAAt(x+step, y)
			d := img.NRGBAAt(x, y+step)
			dx := lum(r) - lum(c)
			dy := lum(d) - lum(c)
			grad := dx*dx + dy*dy
			colScore[x] += grad
			rowScore[y] += grad
		}
	}

	offX = maxOffX / 2
	if maxOffX > 0 {
		win := 0.0
		for i := 0; i < cropW && i < iW; i++ {
			win += colScore[i]
		}
		best, bestScore := 0, win
		for off := 1; off <= maxOffX; off++ {
			if off+cropW-1 < iW {
				win += colScore[off+cropW-1]
			}
			win -= colScore[off-1]
			if win > bestScore {
				bestScore = win
				best = off
			}
		}
		offX = best
	}

	offY = maxOffY / 2
	if maxOffY > 0 {
		win := 0.0
		for i := 0; i < cropH && i < iH; i++ {
			win += rowScore[i]
		}
		best, bestScore := 0, win
		for off := 1; off <= maxOffY; off++ {
			if off+cropH-1 < iH {
				win += rowScore[off+cropH-1]
			}
			win -= rowScore[off-1]
			if win > bestScore {
				bestScore = win
				best = off
			}
		}
		offY = best
	}

	return offX, offY
}

// resizeFitSmart is like resizeFit but uses saliency to pick the crop offset
// instead of always centering. For backdrop→poster crops this prevents subjects
// from being clipped when the important content is off-centre.
func resizeFitSmart(src image.Image, maxW, maxH int) image.Image {
	srcB := src.Bounds()
	srcW, srcH := srcB.Dx(), srcB.Dy()
	if srcW == 0 || srcH == 0 {
		return image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
	}

	scaleX := float64(maxW) / float64(srcW)
	scaleY := float64(maxH) / float64(srcH)
	scale := scaleX
	if scaleY > scaleX {
		scale = scaleY
	}

	scaledW := int(float64(srcW)*scale + 0.5)
	scaledH := int(float64(srcH)*scale + 0.5)
	if scaledW < maxW {
		scaledW = maxW
	}
	if scaledH < maxH {
		scaledH = maxH
	}
	// Saliency needs the whole scaled image; past the budget a centre crop scales only what it keeps.
	if !render.CoverFitsBudget(scaledW, scaledH, image.Rect(0, 0, maxW, maxH)) {
		return resizeFit(src, maxW, maxH)
	}

	scaled := image.NewNRGBA(image.Rect(0, 0, scaledW, scaledH))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, srcB, xdraw.Over, nil)

	offX, offY := saliencyCropOffset(scaled, maxW, maxH)

	dst := image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
	draw.Draw(dst, dst.Bounds(), scaled, image.Pt(offX, offY), draw.Src)
	return dst
}

// resizeContain scales src to fit entirely within maxW×maxH (letterbox / pillarbox)
// using bilinear interpolation. Unlike resizeFit, it never crops — transparent
// pixels fill any gap so the full source image is always visible.
func resizeContain(src image.Image, maxW, maxH int) image.Image {
	srcB := src.Bounds()
	srcW, srcH := srcB.Dx(), srcB.Dy()
	if srcW == 0 || srcH == 0 {
		return image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
	}

	scaleX := float64(maxW) / float64(srcW)
	scaleY := float64(maxH) / float64(srcH)
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}

	scaledW := int(float64(srcW)*scale + 0.5)
	scaledH := int(float64(srcH)*scale + 0.5)
	if scaledW < 1 {
		scaledW = 1
	}
	if scaledH < 1 {
		scaledH = 1
	}

	dst := image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
	scaled := image.NewNRGBA(image.Rect(0, 0, scaledW, scaledH))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, srcB, xdraw.Over, nil)

	offX := (maxW - scaledW) / 2
	offY := (maxH - scaledH) / 2
	draw.Draw(dst, image.Rect(offX, offY, offX+scaledW, offY+scaledH), scaled, image.Point{}, draw.Src)
	return dst
}

// drawBackdropLogoOverlay composites a title logo image onto base. The logo is
// scaled to fit within 65% of the base width and 20% of the base height, then
// centred horizontally and placed clear of the bottom-reserved area (ratings
// strip + provider chips). A semi-transparent gradient scrim is drawn behind
// the logo so it remains legible over bright backdrops.
// ratingsH is the pixel height consumed by the ratings strip at the bottom.
// logoOverlayOpts carries the title-logo box and placement. Its zero value is
// the built-in look, so an unset config renders exactly as before.
type logoOverlayOpts struct {
	widthPercent  int    // of base width;  0 = 65
	heightPercent int    // of base height; 0 = 20
	posPercent    int    // down the usable height; 0 = 68
	anchor        string // "" = centre on pos | "bottom" = pin the lower edge
	shadowSpread  int    // % of logo height the shadow reaches past it; 0 = 50
	shadowOpacity int    // peak, 0-100; 0 = 63
	shadowOffsetX int    // px, may be negative; both zero takes the style's own drop
	shadowOffsetY int    // px, may be negative
	shadowColor   string // "#RRGGBB"; "" = black
	shadowStyle   string // "" = shadow | "extrude" | "gel"
	frost         bool   // blur the artwork behind the logo
	bottomMargin  int    // % of base height between the logo's lower edge and the bottom edge; 0 = off
}

func logoOptsFromConfig(cfg imageconfig.Config) logoOverlayOpts {
	return logoOverlayOpts{
		widthPercent:  cfg.LogoWidth,
		heightPercent: cfg.LogoHeight,
		posPercent:    cfg.LogoPos,
		anchor:        cfg.LogoAnchor,
		shadowSpread:  cfg.LogoScrimSize,
		shadowOpacity: cfg.LogoScrimOpacity,
		shadowOffsetX: cfg.LogoShadowOffsetX,
		shadowOffsetY: cfg.LogoShadowOffsetY,
		shadowColor:   cfg.LogoShadowColor,
		shadowStyle:   cfg.LogoShadowStyle,
		frost:         cfg.LogoFrost,
		bottomMargin:  cfg.LogoBottomMargin,
	}
}

// glyphShadowOptsFrom turns the overlay's shadow settings into the draw opts,
// falling back to black on a colour the parser let through but hex cannot read.
func glyphShadowOptsFrom(o logoOverlayOpts) glyphShadowOpts {
	tint := color.NRGBA{A: 255}
	if o.shadowColor != "" {
		if c, err := parseHexColor(o.shadowColor); err == nil {
			tint = c
		}
	}
	return glyphShadowOpts{
		spread:   o.shadowSpread,
		strength: o.shadowOpacity,
		offsetX:  o.shadowOffsetX,
		offsetY:  o.shadowOffsetY,
		color:    tint,
		style:    o.shadowStyle,
	}
}

// pct returns the configured percentage of total, or fallback when unset.
func pct(total, percent, fallback int) int {
	if percent <= 0 {
		percent = fallback
	}
	return int(float64(total) * float64(percent) / 100)
}

func drawBackdropLogoOverlay(base *image.NRGBA, logoData []byte, ratingsH int, opts logoOverlayOpts) {
	if len(logoData) == 0 {
		return
	}
	logoImg, err := decodeImage(logoData)
	if err != nil {
		return
	}

	bounds := base.Bounds()
	baseW, baseH := bounds.Dx(), bounds.Dy()

	maxLogoW := pct(baseW, opts.widthPercent, 65)
	maxLogoH := pct(baseH, opts.heightPercent, 20)

	lB := logoImg.Bounds()
	lW, lH := lB.Dx(), lB.Dy()
	if lW == 0 || lH == 0 {
		return
	}

	scaleX := float64(maxLogoW) / float64(lW)
	scaleY := float64(maxLogoH) / float64(lH)
	s := scaleX
	if scaleY < s {
		s = scaleY
	}

	dstW := int(float64(lW)*s + 0.5)
	dstH := int(float64(lH)*s + 0.5)
	if dstW < 1 || dstH < 1 {
		return
	}

	scaled := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), logoImg, lB, xdraw.Over, nil)

	x := (baseW - dstW) / 2

	// Reserve space for the bottom overlay strip (ratings + provider chips).
	// Add an extra 16px gap so the logo scrim never grazes the chip row.
	bottomReserved := ratingsH + 16
	usableH := baseH - bottomReserved
	if usableH < dstH {
		usableH = dstH
	}

	// The position is where the logo's centre sits, so resizing it does not also
	// move it. A bottom anchor pins the lower edge there instead, which is what
	// keeps a wide logo clear of the bottom edge as it grows.
	mark := pct(usableH, opts.posPercent, 68)
	logoTopY := mark - dstH/2
	if opts.anchor == "bottom" {
		logoTopY = mark - dstH
	}
	if logoTopY < 0 {
		logoTopY = 0
	}
	if logoTopY+dstH > usableH {
		logoTopY = usableH - dstH
	}
	// A bottom margin overrides the position, measured from the top of a ratings strip when one is drawn.
	if opts.bottomMargin > 0 {
		logoTopY = max(0, baseH-ratingsH-pct(baseH, opts.bottomMargin, 0)-dstH)
	}

	// The shadow behind the logo, for legibility over bright areas. It follows
	// the logo's own alpha, so only the glyphs cast anything.
	if opts.frost {
		drawLogoFrost(base, scaled, x, logoTopY)
	}
	drawGlyphShadow(base, scaled, x, logoTopY, glyphShadowOptsFrom(opts))

	logoRect := image.Rect(x, logoTopY, x+dstW, logoTopY+dstH)
	draw.Draw(base, logoRect, scaled, image.Point{}, draw.Over)

	// The emboss rim goes on last. It lights the mark's own edges, so it has to
	// sit over the mark rather than under it like every other treatment.
	if o := glyphShadowOptsFrom(opts); o.style == logoShadowEmboss {
		drawEmbossRim(base, scaled, x, logoTopY, o)
	}
}

// drawLogoFrost blurs the artwork in a soft rounded rect a little larger than
// the mark's own pixels, placed at (x, y) in base.
func drawLogoFrost(base, logo *image.NRGBA, x, y int) {
	b := nonTransparentBounds(logo)
	if b.Empty() {
		return
	}
	pad := maxInt(3, b.Dy()/12)
	frostFeatheredRect(base, b.Add(image.Pt(x, y)).Inset(-pad), maxInt(2, pad/2), frostLogoStrength)
}

// horizontalFalloff is 1 across the logo and eases to 0 at the canvas edges.
func horizontalFalloff(col, baseW, dstW, pad int) float64 {
	full := dstW/2 + pad
	edge := baseW / 2
	if full >= edge {
		return 1
	}
	dx := col - edge
	if dx < 0 {
		dx = -dx
	}
	if dx <= full {
		return 1
	}
	t := float64(dx-full) / float64(edge-full)
	if t > 1 {
		t = 1
	}
	// Cosine ease: no corner where the falloff begins, unlike a linear ramp.
	return math.Cos(t * math.Pi / 2)
}

// drawScrimBand shades a band behind the title logo so it stays legible over
// bright artwork. scrimSize is how far the band reaches past the logo as a
// percent of the logo's height, scrimPeak its strongest opacity as a percent;
// zero means the built-in default for either.
func drawScrimBand(base *image.NRGBA, logoTopY, dstW, dstH, scrimSize, scrimPeak int) {
	bounds := base.Bounds()
	baseW, baseH := bounds.Dx(), bounds.Dy()
	if scrimSize == 0 {
		scrimSize = 50
	}
	if scrimPeak == 0 {
		scrimPeak = 63
	}
	scrimMax := float64(scrimPeak) * 255 / 100
	scrimPad := dstH * scrimSize / 100
	// The band is measured unclamped and then clipped to the canvas. Measuring
	// it after the clip would put the peak at the middle of whatever survived,
	// so a band running past an edge would drag the darkest point off the logo.
	spanTop := logoTopY - scrimPad
	spanH := dstH + 2*scrimPad
	scrimTop := spanTop
	if scrimTop < 0 {
		scrimTop = 0
	}
	scrimBot := logoTopY + dstH + scrimPad
	if scrimBot > baseH {
		scrimBot = baseH
	}
	scrimH := scrimBot - scrimTop
	if scrimH > 0 && spanH > 0 {
		for row := 0; row < scrimH; row++ {
			rel := float64(scrimTop+row-spanTop) / float64(spanH)
			// A triangular ramp turns at its peak, and that corner draws as a
			// hard horizontal line across bright artwork. A half sine reaches
			// the same peak with no turn, and sits above the triangle
			// everywhere between the edges, so the logo keeps its contrast.
			t := math.Sin(math.Pi * rel)
			for col := 0; col < baseW; col++ {
				// Vertical falloff alone darkens the full width evenly, which on
				// flat pale artwork reads as a bar laid over the picture rather
				// than shading under a logo. Ease it out horizontally too, at
				// full strength across the logo and gone by the edges.
				alpha := uint8(t * horizontalFalloff(col, baseW, dstW, scrimPad) * scrimMax)
				py := bounds.Min.Y + scrimTop + row
				px := bounds.Min.X + col
				existing := base.NRGBAAt(px, py)
				base.SetNRGBA(px, py, blendScrim(existing, alpha))
			}
		}
	}
}

// blendScrim darkens a pixel by compositing a semi-transparent black scrim
// over it (equivalent to black at scrimAlpha opacity).
func blendScrim(src color.NRGBA, scrimAlpha uint8) color.NRGBA {
	a := float64(scrimAlpha) / 255
	blend := func(ch uint8) uint8 {
		return uint8(float64(ch)*(1-a) + 0.5)
	}
	return color.NRGBA{
		R: blend(src.R),
		G: blend(src.G),
		B: blend(src.B),
		A: src.A,
	}
}
