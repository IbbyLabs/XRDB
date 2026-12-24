package compose

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"net/http"
	"testing"
)

// hugePNGHeader is a PNG whose header claims w x h with no pixel data behind it.
func hugePNGHeader(w, h uint32) []byte {
	var ihdr bytes.Buffer
	_ = binary.Write(&ihdr, binary.BigEndian, w)
	_ = binary.Write(&ihdr, binary.BigEndian, h)
	ihdr.Write([]byte{8, 6, 0, 0, 0})
	var out bytes.Buffer
	out.Write([]byte("\x89PNG\r\n\x1a\n"))
	_ = binary.Write(&out, binary.BigEndian, uint32(ihdr.Len()))
	chunk := append([]byte("IHDR"), ihdr.Bytes()...)
	out.Write(chunk)
	_ = binary.Write(&out, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	return out.Bytes()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func okResponse(body []byte) *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body)), Header: http.Header{}}
}

func TestDecodeImageRefusesHugeDeclaredDimensions(t *testing.T) {
	_, err := decodeImage(hugePNGHeader(100000, 100000))
	if !errors.Is(err, errImageTooLarge) {
		t.Fatalf("err %v, want the pixel cap refusal", err)
	}
}

func TestDecodeImageAcceptsOrdinaryImage(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	if _, err := decodeImage(buf.Bytes()); err != nil {
		t.Fatalf("ordinary image refused: %v", err)
	}
}

func fetchLogoVia(t *testing.T, path string, body []byte) *image.NRGBA {
	t.Helper()
	old := logoClient
	logoClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return okResponse(body), nil
	})}
	t.Cleanup(func() { logoClient = old; logoCache.Delete(iconLogoSize + path) })
	logoCache.Delete(iconLogoSize + path)
	return fetchProviderLogo(path)
}

func TestFetchProviderLogoRefusesHugeDimensions(t *testing.T) {
	if got := fetchLogoVia(t, "/huge-dims.png", hugePNGHeader(100000, 100000)); got != nil {
		t.Error("a logo declaring 10 gigapixels was decoded")
	}
}

func TestFetchProviderLogoRefusesOversizeBody(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	padded := append(buf.Bytes(), bytes.Repeat([]byte{0}, maxLogoBytes)...)
	if got := fetchLogoVia(t, "/oversize.png", padded); got != nil {
		t.Error("an over-cap logo body was accepted")
	}
	if got := fetchLogoVia(t, "/ok.png", buf.Bytes()); got == nil {
		t.Error("an ordinary logo was refused")
	}
}
