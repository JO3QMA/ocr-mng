package web

import (
	"strings"
	"testing"
)

func TestPaginationPageNumbers_ellipsis(t *testing.T) {
	got := paginationPageNumbers(5, 10, 1)
	// 1, gap, neighbors of 5, gap, 10
	want := []int{1, 0, 4, 5, 6, 0, 10}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("at %d: got %v want %v", i, got, want)
		}
	}
}

func TestBuildPaginationItems_preservesQuery(t *testing.T) {
	q := runsListQuery{Status: "failed", Since: runsSince24h, Page: 2}
	items := buildPaginationItems(q, 2, 5)
	if len(items) < 2 {
		t.Fatal(items)
	}
	u := runsListURL(runsListQueryWithPage(q, 1))
	if !strings.Contains(u, "status=failed") || !strings.Contains(u, "since=24h") {
		t.Fatalf("url missing filters: %s", u)
	}
}