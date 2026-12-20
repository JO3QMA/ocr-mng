package ocr_test

import (
	"encoding/json"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/ocr"
)

func TestCoverageFailureCounts_zeroFailedNotOK(t *testing.T) {
	r := ocr.Result{Manifest: ocr.Manifest{Coverage: ocr.ManifestCoverage{Selected: 20, Completed: 20}}}
	if failed, total, ok := r.CoverageFailureCounts(); ok {
		t.Fatalf("want !ok, got failed=%d total=%d ok=%v", failed, total, ok)
	}
}

func TestCoverageFailureCounts_zeroCompletedUsesFailedList(t *testing.T) {
	r := ocr.Result{Manifest: ocr.Manifest{Coverage: ocr.ManifestCoverage{
		Selected: 20, Completed: 0,
		Failed: []ocr.ManifestFailedItem{{Path: "a.go"}, {Path: "b.go"}},
	}}}
	failed, total, ok := r.CoverageFailureCounts()
	if !ok || failed != 2 || total != 20 {
		t.Fatalf("got failed=%d total=%d ok=%v", failed, total, ok)
	}
}

func TestCoverageFailureCounts_capsFailedToTotal(t *testing.T) {
	r := ocr.Result{Manifest: ocr.Manifest{Coverage: ocr.ManifestCoverage{Selected: 10, Completed: -5}}}
	failed, total, ok := r.CoverageFailureCounts()
	if !ok || failed != 10 || total != 10 {
		t.Fatalf("got failed=%d total=%d ok=%v", failed, total, ok)
	}
}

func TestHasReviewWarnings_manifestTerminalPartial(t *testing.T) {
	var r ocr.Result
	if err := json.Unmarshal([]byte(`{"status":"success","manifest":{"terminal_state":"partial"}}`), &r); err != nil {
		t.Fatal(err)
	}
	if !r.HasReviewWarnings() {
		t.Fatal("manifest partial should fail run")
	}
}