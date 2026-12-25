package compose

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestALogoOutageIsRetriedSoonAndAMissingLogoIsNot(t *testing.T) {
	status, calls := 502, 0
	old := logoClient
	logoClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: status, Body: http.NoBody, Header: http.Header{}}, nil
	})}
	t.Cleanup(func() { logoClient = old })
	for _, c := range []struct{ status, want int }{{502, 2}, {429, 2}, {503, 2}, {404, 1}} {
		status, calls = c.status, 0
		path := fmt.Sprintf("/logo-retry-%d.png", c.status)
		fetchTMDBLogo(wideLogoSize, path)
		fetchTMDBLogo(wideLogoSize, path)
		v, _ := logoCache.Load(wideLogoSize + path)
		e := v.(logoCacheEntry)
		e.failedAt = e.failedAt.Add(-31 * time.Second)
		logoCache.Store(wideLogoSize+path, e)
		fetchTMDBLogo(wideLogoSize, path)
		if calls != c.want {
			t.Errorf("%d: %d calls, want %d", c.status, calls, c.want)
		}
	}
}
