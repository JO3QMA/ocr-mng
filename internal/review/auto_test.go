package review

import (
	"testing"

	"github.com/jo3qma/ocr-mng/internal/ocr"
)

func TestFilterPublished(t *testing.T) {
	c := ocr.Comment{FilePath: "f", Content: "message", ExistingCode: "code", StartLine: 2}
	got, seen := filterNew([]ocr.Comment{c, c}, nil)
	if len(got) != 1 {
		t.Fatal(got)
	}
	c.StartLine = 12
	next := c
	next.Content = "different issue"
	got, _ = filterNew([]ocr.Comment{c, next}, seen)
	if len(got) != 1 || got[0].Content != next.Content {
		t.Fatal(got)
	}
}

func TestAutoReviewKindLabel(t *testing.T) {
	if autoReviewKindLabel("English", true) != "Incremental review" {
		t.Fatal()
	}
	if autoReviewKindLabel("Japanese", true) != "差分レビュー" {
		t.Fatal()
	}
}