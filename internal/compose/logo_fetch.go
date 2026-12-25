package compose

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

const (
	tmdbLogoHost          = "https://image.tmdb.org/t/p/"
	iconLogoSize          = "w185"
	wideLogoSize          = "w500"
	logoFailureRetryAfter = 10 * time.Minute
	logoOutageRetryAfter  = 30 * time.Second
	maxLogoBytes          = 10 << 20
	maxWideLogos          = 160
)

type logoCacheEntry struct {
	img      *image.NRGBA
	failedAt time.Time
	outage   bool // the host failed, not the logo
}

var (
	logoCache  sync.Map // size + logo_path → logoCacheEntry
	logoClient = &http.Client{Timeout: 3 * time.Second}

	wideLogoMu   sync.Mutex
	wideLogoKeys []string // oldest first
)

// storeLogo caches an entry, dropping the oldest wide logo past maxWideLogos.
func storeLogo(size, logoPath string, entry logoCacheEntry) {
	key := size + logoPath
	if size != wideLogoSize {
		logoCache.Store(key, entry)
		return
	}
	wideLogoMu.Lock()
	defer wideLogoMu.Unlock()
	if _, had := logoCache.Swap(key, entry); had {
		return
	}
	wideLogoKeys = append(wideLogoKeys, key)
	if len(wideLogoKeys) > maxWideLogos {
		logoCache.Delete(wideLogoKeys[0])
		wideLogoKeys = wideLogoKeys[1:]
	}
}

// fetchProviderLogo downloads and caches a TMDB provider logo by its path.
// Returns nil on any error so callers fall back to text rendering.
// Failed lookups are retried after logoFailureRetryAfter to handle transient errors.
func fetchProviderLogo(logoPath string) *image.NRGBA {
	img, _ := fetchTMDBLogo(iconLogoSize, logoPath)
	return img
}

// fetchTMDBLogo is fetchProviderLogo at a chosen TMDB image size. outage is true
// when the image is missing because TMDB could not be reached.
func fetchTMDBLogo(size, logoPath string) (img *image.NRGBA, outage bool) {
	if logoPath == "" {
		return nil, false
	}
	key := size + logoPath
	if v, ok := logoCache.Load(key); ok {
		entry := v.(logoCacheEntry)
		if entry.img != nil {
			return entry.img, false
		}
		hold := logoFailureRetryAfter
		if entry.outage {
			hold = logoOutageRetryAfter
		}
		if time.Since(entry.failedAt) < hold {
			return nil, entry.outage
		}
		// Retry window elapsed — fall through to re-fetch.
	}

	resp, err := logoClient.Get(tmdbLogoHost + size + logoPath)
	if err != nil || resp.StatusCode != 200 {
		outage := true
		if resp != nil {
			resp.Body.Close()
			outage = resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		}
		storeLogo(size, logoPath, logoCacheEntry{failedAt: time.Now(), outage: outage})
		return nil, outage
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxLogoBytes+1))
	if err != nil {
		storeLogo(size, logoPath, logoCacheEntry{failedAt: time.Now(), outage: true})
		return nil, true
	}
	if len(body) > maxLogoBytes {
		slog.Warn("A provider logo exceeded the size cap", "logo_path", logoPath, "cap_bytes", maxLogoBytes)
		storeLogo(size, logoPath, logoCacheEntry{failedAt: time.Now()})
		return nil, false
	}
	if err := checkImagePixels(body); err != nil {
		slog.Warn("A provider logo was refused before decoding", "logo_path", logoPath, "error", err)
		storeLogo(size, logoPath, logoCacheEntry{failedAt: time.Now()})
		return nil, false
	}

	src, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		storeLogo(size, logoPath, logoCacheEntry{failedAt: time.Now()})
		return nil, false
	}

	nrgba := imageToNRGBA(src)
	storeLogo(size, logoPath, logoCacheEntry{img: nrgba})
	return nrgba, false
}

// imageToNRGBA converts any image.Image to *image.NRGBA with pre-multiplied
// alpha un-done (NRGBA stores straight alpha).
func imageToNRGBA(src image.Image) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r32, g32, b32, a32 := src.At(x, y).RGBA()
			if a32 == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(r32 * 255 / a32),
				G: uint8(g32 * 255 / a32),
				B: uint8(b32 * 255 / a32),
				A: uint8(a32 >> 8),
			})
		}
	}
	return dst
}
