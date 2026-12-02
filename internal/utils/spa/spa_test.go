package spa

import (
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestSPA(t *testing.T) {
	h := Handler(fstest.MapFS{"index.html": {Data: []byte("app")}, "assets/a.js": {Data: []byte("js")}})
	for path, want := range map[string]struct {
		code  int
		body  string
		cache string
	}{
		"/":              {200, "app", "no-cache"},
		"/tamu":          {200, "app", "no-cache"},
		"/assets":        {200, "app", "no-cache"},
		"/assets/a.js":   {200, "js", "public, max-age=31536000, immutable"},
		"/assets/old.js": {404, "404 page not found\n", ""},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want.code || w.Body.String() != want.body || w.Header().Get("Cache-Control") != want.cache {
			t.Errorf("%s = %d %q %q", path, w.Code, w.Body, w.Header().Get("Cache-Control"))
		}
	}
}
