package route

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The request validator answers 400 for what the spec does not have; clients rely on status and body.
func TestV2UnmatchedRequest(t *testing.T) {
	h := InitV2Router()
	for _, c := range []struct{ method, url, want string }{
		{http.MethodGet, "/nope", `{"message":"no matching operation was found"}`},
		{http.MethodPatch, "/merge", `{"message":"method not allowed"}`},
	} {
		req := httptest.NewRequest(c.method, V2APIPath+c.url, nil)
		req.RemoteAddr = "127.0.0.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body.String()) != c.want {
			t.Errorf("%s %s: %d %s", c.method, c.url, rec.Code, rec.Body.String())
		}
	}
}
