package web

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalizeErrorWhitespace(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", ""},
		{"  hello  ", "hello"},
		{"line1\nline2", "line1 line2"},
		{"a\t\tb\n\nc", "a b c"},
		{"日本語\nテスト", "日本語 テスト"},
	}
	for _, tc := range tests {
		if got := normalizeErrorWhitespace(tc.in); got != tc.want {
			t.Errorf("normalizeErrorWhitespace(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDashboardErrorSummary(t *testing.T) {
	t.Run("short unchanged", func(t *testing.T) {
		got := dashboardErrorSummary("ocr exited 1")
		if got != "ocr exited 1" {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("whitespace normalized", func(t *testing.T) {
		got := dashboardErrorSummary("foo\n\nbar")
		if got != "foo bar" {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("exactly at limit", func(t *testing.T) {
		in := strings.Repeat("a", dashboardErrorSummaryMaxRunes)
		got := dashboardErrorSummary(in)
		if got != in {
			t.Fatalf("len runes %d, want unchanged", utf8.RuneCountInString(got))
		}
	})

	t.Run("over limit truncates with ellipsis", func(t *testing.T) {
		in := strings.Repeat("a", dashboardErrorSummaryMaxRunes+10)
		got := dashboardErrorSummary(in)
		n := utf8.RuneCountInString(got)
		if n != dashboardErrorSummaryMaxRunes {
			t.Fatalf("rune count %d, want %d", n, dashboardErrorSummaryMaxRunes)
		}
		if !strings.HasSuffix(got, "…") {
			t.Fatalf("missing ellipsis: %q", got)
		}
		wantPrefix := strings.Repeat("a", dashboardErrorSummaryMaxRunes-1)
		if !strings.HasPrefix(got, wantPrefix) {
			t.Fatalf("prefix mismatch")
		}
	})

	t.Run("japanese rune boundary", func(t *testing.T) {
		// 141 hiragana → truncate to 139 + …
		in := strings.Repeat("あ", dashboardErrorSummaryMaxRunes+1)
		got := dashboardErrorSummary(in)
		if utf8.RuneCountInString(got) != dashboardErrorSummaryMaxRunes {
			t.Fatalf("rune count %d", utf8.RuneCountInString(got))
		}
		if !strings.HasSuffix(got, "…") {
			t.Fatalf("missing ellipsis")
		}
		if strings.ContainsRune(got[:len(got)-len("…")], 'あ') == false {
			t.Fatal("expected hiragana content")
		}
	})

	t.Run("multibyte with whitespace", func(t *testing.T) {
		in := "エラー:\n" + strings.Repeat("ログ", 80)
		norm := normalizeErrorWhitespace(in)
		got := dashboardErrorSummary(in)
		if utf8.RuneCountInString(got) > dashboardErrorSummaryMaxRunes {
			t.Fatalf("too long: %d runes", utf8.RuneCountInString(got))
		}
		want := string([]rune(norm)[:dashboardErrorSummaryMaxRunes-1]) + "…"
		if got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	})
}
