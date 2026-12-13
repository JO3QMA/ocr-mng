package web

import (
	"testing"

	"github.com/jo3qma/ocr-mng/internal/ocr"
)

func TestBuildOCRResultView_groupsByFile(t *testing.T) {
	result := ocr.Result{
		Comments: []ocr.Comment{
			{FilePath: "b.go", Content: "two", Severity: "high", StartLine: 2},
			{FilePath: "a.go", Content: "one", Severity: "low", StartLine: 1, EndLine: 3},
		},
	}
	v := buildOCRResultView(&result)
	if !v.HasParsedOutput || len(v.FindingsByFile) != 2 {
		t.Fatalf("FindingsByFile = %#v", v.FindingsByFile)
	}
	if v.FindingsByFile[0].FilePath != "b.go" || v.FindingsByFile[0].Items[0].ChipColor != "red" {
		t.Fatalf("first file: %#v", v.FindingsByFile[0])
	}
}

func TestSeverityChipAttrs(t *testing.T) {
	st, col := severityChipAttrs("medium")
	if st != "filled-1" || col != "yellow" {
		t.Fatalf("got %s %s", st, col)
	}
}