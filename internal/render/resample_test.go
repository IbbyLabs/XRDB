package render

import (
	"image"
	"image/color"
	"image/draw"
	"math/rand"
	"runtime"
	"testing"

	xdraw "golang.org/x/image/draw"
)

func noiseImage(w, h int, seed int64, alpha bool) *image.NRGBA {
	r := rand.New(rand.NewSource(seed))
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = uint8(r.Intn(256)), uint8(r.Intn(256)), uint8(r.Intn(256))
		img.Pix[i+3] = 0xff
		if alpha {
			img.Pix[i+3] = uint8(r.Intn(256))
		}
	}
	return img
}

func catmullReference(src image.Image, w, h int, crop image.Rectangle) *image.NRGBA {
	full := image.NewNRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(full, full.Rect, src, src.Bounds(), xdraw.Over, nil)
	out := image.NewNRGBA(image.Rect(0, 0, crop.Dx(), crop.Dy()))
	draw.Draw(out, out.Rect, full, crop.Min, draw.Src)
	return out
}

func maxChannelDiff(t *testing.T, a, b *image.NRGBA) int {
	t.Helper()
	if a.Rect != b.Rect {
		t.Fatalf("bounds differ: %v vs %v", a.Rect, b.Rect)
	}
	worst := 0
	for y := 0; y < a.Rect.Dy(); y++ {
		for x := 0; x < a.Rect.Dx()*4; x++ {
			d := int(a.Pix[y*a.Stride+x]) - int(b.Pix[y*b.Stride+x])
			worst = max(worst, d, -d)
		}
	}
	return worst
}

func TestResizeCropMatchesCatmullRom(t *testing.T) {
	cases := []struct {
		name      string
		sw, sh    int
		w, h      int
		crop      image.Rectangle
		tolerance int
	}{
		{"poster delivery downsample", 780, 1170, 342, 513, image.Rect(0, 0, 342, 513), 2},
		{"original to large", 400, 600, 234, 351, image.Rect(0, 0, 234, 351), 2},
		{"cover crop", 300, 400, 200, 267, image.Rect(0, 33, 200, 233), 2},
		{"upscale", 60, 90, 130, 195, image.Rect(0, 0, 130, 195), 2},
		{"identity", 50, 70, 50, 70, image.Rect(0, 0, 50, 70), 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := noiseImage(tc.sw, tc.sh, 7, false)
			got := ResizeCrop(src, tc.w, tc.h, tc.crop)
			want := catmullReference(src, tc.w, tc.h, tc.crop)
			if d := maxChannelDiff(t, got, want); d > tc.tolerance {
				t.Fatalf("max channel diff %d exceeds %d", d, tc.tolerance)
			}
		})
	}
}

func TestResizeCropReadsYCbCrSource(t *testing.T) {
	ycc := image.NewYCbCr(image.Rect(0, 0, 120, 180), image.YCbCrSubsampleRatio420)
	r := rand.New(rand.NewSource(3))
	for i := range ycc.Y {
		ycc.Y[i] = uint8(r.Intn(256))
	}
	for i := range ycc.Cb {
		ycc.Cb[i], ycc.Cr[i] = uint8(r.Intn(256)), uint8(r.Intn(256))
	}
	got := Resize(ycc, 50, 75)
	want := catmullReference(ycc, 50, 75, image.Rect(0, 0, 50, 75))
	if d := maxChannelDiff(t, got, want); d > 2 {
		t.Fatalf("max channel diff %d exceeds 2", d)
	}
}

func TestResizeCropTranslucentSourceUsesReference(t *testing.T) {
	src := noiseImage(90, 60, 11, true)
	crop := image.Rect(5, 0, 35, 30)
	got := ResizeCrop(src, 40, 30, crop)
	want := catmullReference(src, 40, 30, crop)
	if d := maxChannelDiff(t, got, want); d != 0 {
		t.Fatalf("translucent source drifted from the reference by %d", d)
	}
}

// A translucent source far narrower than its box is scaled over the crop only.
func TestResizeCropTranslucentExtremeAspectMatchesReference(t *testing.T) {
	src := noiseImage(2, 40, 13, true)
	w, h := 390, 7800
	crop := image.Rect(0, 3315, 390, 4485)
	if CoverFitsBudget(w, h, crop) {
		t.Fatal("the case does not exceed the cover budget")
	}
	got := ResizeCrop(src, w, h, crop)
	want := catmullReference(src, w, h, crop)
	if d := maxChannelDiff(t, got, want); d > 2 {
		t.Fatalf("max channel diff %d exceeds 2", d)
	}
}

func TestResizeCropTranslucentExtremeAspectAllocatesOnlyTheCrop(t *testing.T) {
	const srcH = 5000
	src := image.NewNRGBA(image.Rect(0, 0, 1, srcH))
	for y := 0; y < srcH; y++ {
		src.SetNRGBA(0, y, color.NRGBA{200, 10, 10, 128})
	}
	// resizeFit's cover of a 1×5000 source in a 780×1170 poster.
	w, h := 780, 3_900_000
	off := (h - 1170) / 2
	crop := image.Rect(0, off, 780, off+1170)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	got := ResizeCrop(src, w, h, crop)
	runtime.ReadMemStats(&after)
	outBytes := uint64(780 * 1170 * 4)
	if alloc := after.TotalAlloc - before.TotalAlloc; alloc > 4*outBytes {
		t.Fatalf("allocated %d MB for a %d MB result", alloc>>20, outBytes>>20)
	}
	if got.Rect != image.Rect(0, 0, 780, 1170) {
		t.Fatalf("result bounds %v", got.Rect)
	}
	if c := got.NRGBAAt(390, 585); c.R < 195 || c.R > 205 || c.A < 125 || c.A > 131 {
		t.Fatalf("centre pixel %v, want about {200 10 10 128}", c)
	}
}

func TestResizeKeepsFlatColour(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 400, 600))
	draw.Draw(src, src.Rect, image.NewUniform(color.NRGBA{200, 17, 99, 255}), image.Point{}, draw.Src)
	got := Resize(src, 137, 205)
	for i := 0; i < len(got.Pix); i += 4 {
		if got.Pix[i] != 200 || got.Pix[i+1] != 17 || got.Pix[i+2] != 99 || got.Pix[i+3] != 255 {
			t.Fatalf("pixel %d is %v", i/4, got.Pix[i:i+4])
		}
	}
}

func TestToNRGBAMatchesDraw(t *testing.T) {
	ycc := image.NewYCbCr(image.Rect(0, 0, 33, 21), image.YCbCrSubsampleRatio422)
	r := rand.New(rand.NewSource(5))
	for i := range ycc.Y {
		ycc.Y[i] = uint8(r.Intn(256))
	}
	for i := range ycc.Cb {
		ycc.Cb[i], ycc.Cr[i] = uint8(r.Intn(256)), uint8(r.Intn(256))
	}
	gray := image.NewGray(image.Rect(0, 0, 9, 4))
	for i := range gray.Pix {
		gray.Pix[i] = uint8(r.Intn(256))
	}
	for _, src := range []image.Image{ycc, gray, noiseImage(8, 8, 1, true)} {
		want := image.NewNRGBA(src.Bounds())
		draw.Draw(want, want.Rect, src, src.Bounds().Min, draw.Src)
		if d := maxChannelDiff(t, ToNRGBA(src), want); d != 0 {
			t.Fatalf("%T: diff %d", src, d)
		}
	}
}
