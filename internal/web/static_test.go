package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStaticHandler_whitelist(t *testing.T) {
	h := staticHandler()
	for _, path := range []string{"/static/tokens.css", "/static/dads.css", "/static/app.css"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
	}
	for _, path := range []string{"/static/", "/static/DADS-NOTICE.md", "/static/../static/app.css"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: want 404 got %d", path, rec.Code)
		}
	}
}