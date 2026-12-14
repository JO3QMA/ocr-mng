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
	next := ocr.Comment{FilePath: "f", Content: "different issue", ExistingCode: "code", StartLine: 12}
	got, _ = filterNew([]ocr.Comment{next}, seen)
	if len(got) != 1 || got[0].Content != next.Content {
		t.Fatal(got)
	}
	sameAnchor := ocr.Comment{FilePath: "f", ExistingCode: "snippet", StartLine: 1, Content: "a"}
	otherLine := ocr.Comment{FilePath: "f", ExistingCode: "snippet", StartLine: 9, Content: "b"}
	got, _ = filterNew([]ocr.Comment{sameAnchor, otherLine}, nil)
	if len(got) != 2 {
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