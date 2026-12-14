package web

import "testing"

func TestFlashBannerKind(t *testing.T) {
	tests := []struct {
		key      string
		wantType string
	}{
		{"created", "success"},
		{"delete_failed", "error"},
		{"repo_deleted_cleanup_warn", "warning"},
		{"manual_add_in_api", "warning"},
	}
	for _, tc := range tests {
		typ, _ := flashBannerKind(tc.key)
		if typ != tc.wantType {
			t.Fatalf("%s: got %s want %s", tc.key, typ, tc.wantType)
		}
	}
}