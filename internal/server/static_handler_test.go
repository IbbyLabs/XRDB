package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"xrdb_rewrite/internal/config"
)

const notFoundMarker = "That Page Isn't Here"

func staticTestFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":                 {Data: []byte("<html>home</html>")},
		"admin.html":                 {Data: []byte("<html>admin</html>")},
		"404.html":                   {Data: []byte("<html>" + notFoundMarker + "</html>")},
		"_next/static/chunks/a.js":   {Data: []byte("console.log(1)")},
		"vendor/fonts/display.woff2": {Data: []byte("font")},
	}
}

func serveStatic(t *testing.T, h http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(method, target, nil))
	return rr
}

func assertKitNotFound(t *testing.T, rr *httptest.ResponseRecorder, target string) {
	t.Helper()
	if rr.Code != http.StatusNotFound {
		t.Fatalf("%s: expected 404, got %d", target, rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("%s: expected an HTML 404 page, got Content-Type %q", target, ct)
	}
	if !strings.Contains(rr.Body.String(), notFoundMarker) {
		t.Fatalf("%s: expected the export's 404.html body, got %q", target, rr.Body.String())
	}
}

func TestStaticUnknownPageServes404Page(t *testing.T) {
	h := staticFileHandler(staticTestFS())
	for _, target := range []string{"/no-such-page", "/configurator/extra", "/_next"} {
		assertKitNotFound(t, serveStatic(t, h, http.MethodGet, target), target)
	}
}

func TestStaticUnknownHTMLServes404Page(t *testing.T) {
	h := staticFileHandler(staticTestFS())
	for _, target := range []string{"/no-such-page.html", "/_next/static/chunks/missing.js"} {
		assertKitNotFound(t, serveStatic(t, h, http.MethodGet, target), target)
	}
}

func TestStaticHeadOn404HasNoBody(t *testing.T) {
	rr := serveStatic(t, staticFileHandler(staticTestFS()), http.MethodHead, "/no-such-page")
	if rr.Code != http.StatusNotFound || rr.Body.Len() != 0 {
		t.Fatalf("expected 404 with no body, got %d with %d bytes", rr.Code, rr.Body.Len())
	}
}

func TestStaticWithout404PageFallsBackToPlainNotFound(t *testing.T) {
	fsys := staticTestFS()
	delete(fsys, "404.html")
	rr := serveStatic(t, staticFileHandler(fsys), http.MethodGet, "/no-such-page")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestStaticRealRoutesUnchanged(t *testing.T) {
	h := staticFileHandler(staticTestFS())
	cases := map[string]string{
		"/":                           "home",
		"/admin":                      "admin",
		"/admin/":                     "admin",
		"/_next/static/chunks/a.js":   "console.log(1)",
		"/vendor/fonts/display.woff2": "font",
	}
	for target, want := range cases {
		rr := serveStatic(t, h, http.MethodGet, target)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", target, rr.Code)
		}
		if !strings.Contains(rr.Body.String(), want) {
			t.Fatalf("%s: expected body containing %q, got %q", target, want, rr.Body.String())
		}
	}
	// The file server's own redirect for /index.html stays as it was.
	if rr := serveStatic(t, h, http.MethodGet, "/index.html"); rr.Code != http.StatusMovedPermanently {
		t.Fatalf("/index.html: expected 301, got %d", rr.Code)
	}
}

func TestStaticDoesNotShadowRenderOrAPIRoutes(t *testing.T) {
	h := NewHandler("test", nil, nil, nil, nil, config.Config{}, staticTestFS())

	render := serveStatic(t, h, http.MethodGet, "/poster/tt0816692?config=compact")
	if ct := render.Header().Get("Content-Type"); !strings.HasPrefix(ct, "image/") {
		t.Fatalf("/poster: expected an image response, got %d %q", render.Code, ct)
	}
	if strings.Contains(render.Body.String(), notFoundMarker) {
		t.Fatal("/poster: answered with the 404 page")
	}

	health := serveStatic(t, h, http.MethodGet, "/healthz")
	if health.Code != http.StatusOK || strings.Contains(health.Body.String(), notFoundMarker) {
		t.Fatalf("/healthz: expected 200 JSON, got %d", health.Code)
	}

	api := serveStatic(t, h, http.MethodGet, "/api/config/defaults")
	if api.Code != http.StatusOK || !strings.HasPrefix(api.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("/api/config/defaults: expected 200 JSON, got %d %q", api.Code, api.Header().Get("Content-Type"))
	}
}
