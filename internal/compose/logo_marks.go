package compose

import (
	"context"
	"image"
	"image/color"
	"math"
	"sync"
)

const (
	// markOpaque is the alpha below which a logo pixel is edge, not body.
	markOpaque = 128
	// markNeutral is the channel spread below which a pixel has no hue of its own.
	markNeutral = 40
	// markDark is the brightest channel a neutral pixel may have and still be lost on a dark tile.
	markDark = 150
	// markDeepBlue is the blue channel below which blue ink is too dim on a tile as well.
	markDeepBlue = 200
	// markLift is how far dim blue ink is blended to white.
	markLift = 0.35
)

func brightest(p color.NRGBA) int { return max(int(p.R), int(p.G), int(p.B)) }
func isNeutral(p color.NRGBA) bool {
	return brightest(p)-min(int(p.R), int(p.G), int(p.B)) < markNeutral
}

// mapMark returns a copy of src with fn applied to every visible pixel's colour.
func mapMark(src *image.NRGBA, fn func(color.NRGBA) color.NRGBA) *image.NRGBA {
	b := src.Bounds()
	out := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if p := src.NRGBAAt(x, y); p.A > 0 {
				out.SetNRGBA(x, y, fn(p))
			}
		}
	}
	return out
}

// inkIsDark reports whether a logo's coloured parts are too dark for a dark tile, like navy.
func inkIsDark(src *image.NRGBA) bool {
	b := src.Bounds()
	sum, n := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if p := src.NRGBAAt(x, y); p.A >= markOpaque && !isNeutral(p) {
				sum += brightest(p)
				n++
			}
		}
	}
	return n > 0 && sum/n < 128
}

// markForDark recolours a transparent logo to read on a dark surface. bare is
// for a logo with no tile behind it.
func markForDark(src *image.NRGBA, bare bool) *image.NRGBA {
	allWhite := inkIsDark(src)
	return mapMark(src, func(p color.NRGBA) color.NRGBA {
		if allWhite || isNeutral(p) && brightest(p) < markDark {
			return color.NRGBA{R: 255, G: 255, B: 255, A: p.A}
		}
		lum := (0.299*float64(p.R) + 0.587*float64(p.G) + 0.114*float64(p.B)) / 255
		dimBlue := !isNeutral(p) && int(p.B) == brightest(p) && lum < 0.5
		if dimBlue && (bare || p.B < markDeepBlue) {
			lift := func(v uint8) uint8 { return uint8(float64(v) + (255-float64(v))*markLift) }
			return color.NRGBA{R: lift(p.R), G: lift(p.G), B: lift(p.B), A: p.A}
		}
		return p
	})
}

// fillCutouts puts white behind the coloured block of a logo whose lettering is
// cut out of it.
func fillCutouts(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	block := image.Rectangle{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if p := src.NRGBAAt(x, y); p.A > 200 && !isNeutral(p) {
				block = block.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	block = block.Inset(1)
	out := image.NewNRGBA(b)
	copy(out.Pix, src.Pix)
	for y := block.Min.Y; y < block.Max.Y; y++ {
		for x := block.Min.X; x < block.Max.X; x++ {
			p := src.NRGBAAt(x, y)
			over := func(v uint8) uint8 { return uint8((int(v)*int(p.A) + 255*(255-int(p.A))) / 255) }
			out.SetNRGBA(x, y, color.NRGBA{R: over(p.R), G: over(p.G), B: over(p.B), A: 255})
		}
	}
	return out
}

// logoMark is one logo in a strip, or the name standing in for it.
type logoMark struct {
	img   *image.NRGBA
	icon  bool // carries its own background, so it draws as an app icon
	label string
}

// logoStripSize is a strip's measurements at scale 1.
type logoStripSize struct {
	tileH, padX, radius float64
	maxW, maxH          float64
	tallMaxH            float64 // for a logo not much wider than tall; 0 = maxH
	bareMaxW, bareMaxH  float64
}

type logoStripOpts struct {
	size      logoStripSize
	style     string // glass | plain; "" = tile
	pos       string // "" = the centred bottom strip
	offsetX   int
	offsetY   int
	tileColor string
	noShadow  bool
	frost     int
	column    bool
}

// capStripScale keeps a strip in proportion on a small frame such as a thumbnail.
func capStripScale(scale float64, frameH int, size logoStripSize) float64 {
	return math.Min(scale, float64(frameH)*maxBadgeHeightShare/size.tileH)
}

// fetchMarks runs fetch for each of n logos at once and keeps their order.
func fetchMarks(n int, fetch func(i int) logoMark) []logoMark {
	marks := make([]logoMark, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if v := recover(); v != nil {
					logRenderPanic(context.Background(), "logo mark", v)
				}
			}()
			marks[i] = fetch(i)
		}()
	}
	wg.Wait()
	return marks
}

// drawLogoStrip lays marks out as a row or column of tiles, or bare logos over a
// soft shadow. A row too wide for the artwork shrinks to fit.
func drawLogoStrip(base *image.NRGBA, marks []logoMark, scale float64, occ *occupancy, opts logoStripOpts) {
	if len(marks) == 0 {
		return
	}
	bare := opts.style == "plain"
	const edge, gapTiles, gapBare = 12, 8, 24
	gapAt := func(scale float64) int {
		if bare {
			return int(gapBare*scale + 0.5)
		}
		return int(gapTiles*scale + 0.5)
	}
	widths, rowW := measureMarks(marks, scale, opts), 0
	for _, w := range widths {
		rowW += w
	}
	rowW += (len(widths) - 1) * gapAt(scale)
	widest := rowW
	if opts.column {
		widest = 0
		for _, w := range widths {
			widest = max(widest, w)
		}
	}
	if room := base.Bounds().Dx() - 2*int(edge*scale+0.5); widest > room && room > 0 {
		scale *= float64(room) / float64(widest)
		widths, rowW = measureMarks(marks, scale, opts), 0
		for _, w := range widths {
			rowW += w
		}
		rowW += (len(widths) - 1) * gapAt(scale)
	}

	s := func(v float64) int { return int(v*scale + 0.5) }
	gap, rowH := gapAt(scale), s(opts.size.tileH)
	if bare {
		rowH = s(opts.size.bareMaxH)
	}
	stripW, stripH := rowW, rowH
	if opts.column {
		stripW, stripH = 0, len(marks)*rowH+(len(marks)-1)*gap
		for _, w := range widths {
			stripW = max(stripW, w)
		}
	}
	var strip image.Rectangle
	if opts.pos == "" {
		strip = occ.placeCenteredNudged(stripW, stripH, s(edge), s(16), s(8), opts.offsetX, opts.offsetY)
	} else {
		strip = occ.placeNudged(opts.pos, stripW, stripH, s(edge), s(edge), s(8), opts.offsetX, opts.offsetY)
	}

	x, y := strip.Min.X, strip.Min.Y
	for i, m := range marks {
		if opts.column {
			x = columnChipX(strip, widths[i], opts.pos)
		}
		drawLogoMark(base, m, image.Rect(x, y, x+widths[i], y+rowH), scale, opts)
		if opts.column {
			y += rowH + gap
		} else {
			x += widths[i] + gap
		}
	}
}

// markBox is the size a mark's logo is drawn at.
func markBox(m logoMark, scale float64, opts logoStripOpts) (w, h int) {
	maxW, maxH := opts.size.maxW*scale, opts.size.maxH*scale
	if opts.style == "plain" {
		maxW, maxH = opts.size.bareMaxW*scale, opts.size.bareMaxH*scale
	} else if m.icon {
		maxW, maxH = (opts.size.tileH-6)*scale, (opts.size.tileH-6)*scale
	}
	b := m.img.Bounds()
	if opts.style != "plain" && opts.size.tallMaxH > 0 && b.Dx() < b.Dy()*5/2 {
		maxH = opts.size.tallMaxH * scale
	}
	k := math.Min(maxW/float64(b.Dx()), maxH/float64(b.Dy()))
	return max(1, int(float64(b.Dx())*k+0.5)), max(1, int(float64(b.Dy())*k+0.5))
}

func measureMarks(marks []logoMark, scale float64, opts logoStripOpts) []int {
	pad := int(opts.size.padX*scale + 0.5)
	widths := make([]int, len(marks))
	for i, m := range marks {
		if m.img == nil {
			widths[i] = 2*pad + textWidth(labelFaceFor(scale), m.label)
			continue
		}
		w, _ := markBox(m, scale, opts)
		switch {
		case opts.style == "plain":
		case m.icon:
			w += 2 * int(3*scale+0.5)
		default:
			w += 2 * pad
		}
		widths[i] = w
	}
	return widths
}

func drawLogoMark(base *image.NRGBA, m logoMark, r image.Rectangle, scale float64, opts logoStripOpts) {
	s := func(v float64) int { return int(v*scale + 0.5) }
	bare := opts.style == "plain"
	if !bare {
		drawSoftTile(base, r, s(opts.size.radius), logoTileChrome(opts))
	}
	if m.img == nil {
		face := labelFaceFor(scale)
		fm := face.Metrics()
		ascent, descent := fm.Ascent.Ceil(), fm.Descent.Ceil()
		drawText(base, face, r.Min.X+s(opts.size.padX), r.Min.Y+(r.Dy()-ascent-descent)/2+ascent, color.NRGBA{R: 240, G: 240, B: 245, A: 255}, m.label)
		return
	}
	w, h := markBox(m, scale, opts)
	at := image.Rect(0, 0, w, h).Add(image.Pt(r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2))
	if m.icon {
		if bare && !opts.noShadow {
			drawTileShadow(base, at, s(opts.size.radius-3), color.NRGBA{A: 110})
		}
		drawLogoRoundClipped(base, m.img, at, s(opts.size.radius-3))
		return
	}
	if bare && !opts.noShadow {
		scaled := image.NewNRGBA(image.Rect(0, 0, w, h))
		drawLogoScaled(scaled, m.img, scaled.Bounds())
		drawSoftShadow(base, scaled, at.Min.X, at.Min.Y, max(1, s(6)), 0, 0, 85, color.NRGBA{})
		drawSoftShadow(base, scaled, at.Min.X, at.Min.Y, max(1, s(2)), 0, 0, 75, color.NRGBA{})
	}
	drawLogoScaled(base, m.img, at)
}

func logoTileChrome(opts logoStripOpts) tileChrome {
	ch := tileChrome{
		noShadow: opts.noShadow,
		frost:    opts.frost,
		fill:     color.NRGBA{R: 20, G: 22, B: 28, A: 235},
		border:   color.NRGBA{R: 255, G: 255, B: 255, A: 30},
		shadow:   color.NRGBA{A: 80},
	}
	if opts.style == "glass" {
		ch.fill = color.NRGBA{R: 14, G: 16, B: 22, A: 130}
		ch.border.A = 48
	}
	if c, err := parseHexColor(opts.tileColor); opts.tileColor != "" && err == nil {
		c.A = ch.fill.A
		ch.fill = c
	}
	return ch
}

// tileIsLight reports a custom tile colour that a white logo would vanish on.
func (o logoStripOpts) tileIsLight() bool {
	c, err := parseHexColor(o.tileColor)
	return o.style != "plain" && o.tileColor != "" && err == nil &&
		0.299*float64(c.R)+0.587*float64(c.G)+0.114*float64(c.B) > 150
}

// markFor prepares a fetched logo for the surface it will sit on.
func (o logoStripOpts) markFor(raw *image.NRGBA) logoMark {
	img := trimTransparent(raw)
	if opaqueFraction(img) > 0.82 {
		return logoMark{img: img, icon: img.Bounds().Dx() <= img.Bounds().Dy()*5/4}
	}
	if o.tileIsLight() {
		return logoMark{img: img}
	}
	return logoMark{img: markForDark(img, o.style == "plain")}
}
