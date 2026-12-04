package render

import (
	"image"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// Fixed-point precision of the resampling weights.
const (
	weightBits = 14
	weightOne  = 1 << weightBits
	// Horizontal-pass results keep this many fractional bits.
	midBits = 6
)

// tapSpan holds one output sample's source taps.
type tapSpan struct {
	start   int
	weights []int32
}

// catmullRom is the B=0, C=0.5 cubic used by xdraw.CatmullRom.
func catmullRom(t float64) float64 {
	t = math.Abs(t)
	switch {
	case t < 1:
		return (1.5*t-2.5)*t*t + 1
	case t < 2:
		return ((-0.5*t+2.5)*t-4)*t + 2
	}
	return 0
}

// taps computes Catmull-Rom weights for output samples [from, to) of a srcLen
// to dstLen scale, widening the kernel by the reduction factor.
func taps(srcLen, dstLen, from, to int) []tapSpan {
	scale := float64(srcLen) / float64(dstLen)
	stretch := math.Max(scale, 1)
	radius := 2 * stretch
	spans := make([]tapSpan, 0, to-from)
	fw := make([]float64, 0, int(2*radius)+2)
	for i := from; i < to; i++ {
		center := (float64(i)+0.5)*scale - 0.5
		lo := max(int(math.Floor(center-radius))+1, 0)
		hi := min(int(math.Ceil(center+radius))-1, srcLen-1)
		fw = fw[:0]
		sum := 0.0
		for j := lo; j <= hi; j++ {
			w := catmullRom((float64(j) - center) / stretch)
			fw = append(fw, w)
			sum += w
		}
		ws := make([]int32, len(fw))
		total, peak := int32(0), 0
		for k, w := range fw {
			ws[k] = int32(math.Round(w / sum * weightOne))
			total += ws[k]
			if ws[k] > ws[peak] {
				peak = k
			}
		}
		ws[peak] += weightOne - total
		spans = append(spans, tapSpan{start: lo, weights: ws})
	}
	return spans
}

// opaquePix returns src as 4-byte RGBA-ordered pixels when every pixel is
// opaque, for which premultiplied and straight alpha coincide.
func opaquePix(src image.Image) (pix []uint8, stride int, r image.Rectangle, ok bool) {
	switch s := src.(type) {
	case *image.NRGBA:
		if s.Opaque() {
			return s.Pix, s.Stride, s.Rect, true
		}
	case *image.RGBA:
		if s.Opaque() {
			return s.Pix, s.Stride, s.Rect, true
		}
	case *image.YCbCr, *image.Gray:
		c := image.NewRGBA(src.Bounds())
		draw.Draw(c, c.Rect, src, c.Rect.Min, draw.Src)
		return c.Pix, c.Stride, c.Rect, true
	}
	return nil, 0, image.Rectangle{}, false
}

// ToNRGBA converts src to NRGBA, reusing an NRGBA input as is. Opaque decoder
// types go through image/draw's RGBA fast path; for them the bytes are equal.
func ToNRGBA(src image.Image) *image.NRGBA {
	switch s := src.(type) {
	case *image.NRGBA:
		return s
	case *image.YCbCr, *image.Gray:
		c := image.NewRGBA(s.Bounds())
		draw.Draw(c, c.Rect, s, c.Rect.Min, draw.Src)
		return &image.NRGBA{Pix: c.Pix, Stride: c.Stride, Rect: c.Rect}
	}
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	draw.Draw(dst, b, src, b.Min, draw.Src)
	return dst
}

// ResizeCrop scales src to w×h with a Catmull-Rom kernel and returns the crop
// window of that scaled image, rebased to the origin.
func ResizeCrop(src image.Image, w, h int, crop image.Rectangle) *image.NRGBA {
	crop = crop.Intersect(image.Rect(0, 0, w, h))
	out := image.NewNRGBA(image.Rect(0, 0, crop.Dx(), crop.Dy()))
	if crop.Empty() {
		return out
	}
	pix, stride, sr, ok := opaquePix(src)
	if !ok {
		if !CoverFitsBudget(w, h, crop) {
			transformCrop(out, src, w, h, crop)
			return out
		}
		full := image.NewNRGBA(image.Rect(0, 0, w, h))
		xdraw.CatmullRom.Scale(full, full.Rect, src, src.Bounds(), xdraw.Over, nil)
		draw.Draw(out, out.Rect, full, crop.Min, draw.Src)
		return out
	}
	sw, sh := sr.Dx(), sr.Dy()
	xs := taps(sw, w, crop.Min.X, crop.Max.X)
	ys := taps(sh, h, crop.Min.Y, crop.Max.Y)
	rowLo, rowHi := sh, 0
	for _, s := range ys {
		rowLo = min(rowLo, s.start)
		rowHi = max(rowHi, s.start+len(s.weights))
	}
	mid := resampleRows(pix, stride, rowLo, rowHi, xs)
	resampleColumns(out, mid, rowLo, ys)
	return out
}

// MaxCoverOverscan is how many times its kept crop a scaled image may cover
// before a resize stops materialising the whole of it.
const MaxCoverOverscan = 4

// CoverFitsBudget reports whether a w×h scaled image of which only crop is kept
// is small enough to allocate whole.
func CoverFitsBudget(w, h int, crop image.Rectangle) bool {
	return int64(w)*int64(h) <= MaxCoverOverscan*int64(crop.Dx())*int64(crop.Dy())
}

// transformCrop draws the crop window of src scaled to w×h into out, sampling
// only the source pixels under that window.
func transformCrop(out *image.NRGBA, src image.Image, w, h int, crop image.Rectangle) {
	sr := src.Bounds()
	kx := float64(w) / float64(sr.Dx())
	ky := float64(h) / float64(sr.Dy())
	s2d := f64.Aff3{
		kx, 0, -float64(sr.Min.X)*kx - float64(crop.Min.X),
		0, ky, -float64(sr.Min.Y)*ky - float64(crop.Min.Y),
	}
	xdraw.CatmullRom.Transform(out, s2d, src, sr, xdraw.Over, nil)
}

// resampleRows runs the horizontal pass over source rows [lo, hi), keeping
// midBits of fraction per channel.
func resampleRows(pix []uint8, stride, lo, hi int, xs []tapSpan) []int16 {
	const shift = weightBits - midBits
	const half = 1 << (shift - 1)
	ow := len(xs)
	mid := make([]int16, (hi-lo)*ow*3)
	for y := lo; y < hi; y++ {
		row := pix[y*stride:]
		m := mid[(y-lo)*ow*3:]
		for x, s := range xs {
			var r, g, b int32
			p := row[s.start*4 : s.start*4+len(s.weights)*4]
			for _, wt := range s.weights {
				r += wt * int32(p[0])
				g += wt * int32(p[1])
				b += wt * int32(p[2])
				p = p[4:]
			}
			m[3*x] = int16((r + half) >> shift)
			m[3*x+1] = int16((g + half) >> shift)
			m[3*x+2] = int16((b + half) >> shift)
		}
	}
	return mid
}

// resampleColumns runs the vertical pass from mid, whose first row is source
// row lo, into out.
func resampleColumns(out *image.NRGBA, mid []int16, lo int, ys []tapSpan) {
	const shift = weightBits + midBits
	const half = 1 << (shift - 1)
	ow := out.Rect.Dx()
	acc := make([]int32, ow*3)
	for y, s := range ys {
		clear(acc)
		for k, wt := range s.weights {
			m := mid[(s.start+k-lo)*ow*3:][:ow*3]
			for i, v := range m {
				acc[i] += wt * int32(v)
			}
		}
		o := out.Pix[y*out.Stride:]
		for x := 0; x < ow; x++ {
			o[4*x] = clamp8((acc[3*x] + half) >> shift)
			o[4*x+1] = clamp8((acc[3*x+1] + half) >> shift)
			o[4*x+2] = clamp8((acc[3*x+2] + half) >> shift)
			o[4*x+3] = 0xff
		}
	}
}

// Resize scales src to w×h with a Catmull-Rom kernel.
func Resize(src image.Image, w, h int) *image.NRGBA {
	return ResizeCrop(src, w, h, image.Rect(0, 0, w, h))
}

func clamp8(v int32) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
