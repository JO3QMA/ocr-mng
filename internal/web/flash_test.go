package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFlashBannerKind(t *testing.T) {
	tests := []struct {
		key      string
		wantType string
	}{
		{"created", "success"},
		{"delete_failed", "error"},
		{"repo_deleted_cleanup_warn", "warning"},
		{"repo_deleted", "success"},
		{"manual_add_in_api", "warning"},
		{"", ""},
	}
	for _, tc := range tests {
		typ, title := flashBannerKind(tc.key)
		if typ != tc.wantType {
			t.Fatalf("%s: got %s want %s", tc.key, typ, tc.wantType)
		}
		if tc.key == "" && title != "" {
			t.Fatal("empty flash key should not set title")
		}
	}
}

func TestPage_deletedRepoFlashBannerKinds(t *testing.T) {
	s, _ := testServerWithRepo(t)
	cases := []struct {
		query    string
		wantType string
	}{
		{"/repos?deleted_repo=acme/app", "success"},
		{"/repos?deleted_repo=acme/app&flash=repo_deleted_cleanup_warn", "warning"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.query, nil)
		req.SetBasicAuth("admin", "admin")
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		body := rec.Body.String()
		if !strings.Contains(body, `data-type="`+tc.wantType+`"`) {
			t.Fatalf("%s: want %s banner in body", tc.query, tc.wantType)
		}
	}
}