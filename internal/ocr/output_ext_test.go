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

func TestManifestCoverage_unmarshalItemArrays(t *testing.T) {
	const raw = `{
		"selected": [
			{"item_id":"a","path":"one.go","fingerprint":"x"},
			{"item_id":"b","path":"two.go","fingerprint":"y"}
		],
		"completed": [
			{"item_id":"a","path":"one.go","fingerprint":"x"}
		],
		"failed": [],
		"excluded": [{"path":"skip_test.go","exclude_reason":"default_path"}]
	}`
	var c ocr.ManifestCoverage
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatal(err)
	}
	if c.Selected != 2 || c.Completed != 1 {
		t.Fatalf("counts: selected=%d completed=%d", c.Selected, c.Completed)
	}
	if len(c.Failed) != 0 {
		t.Fatalf("failed: %+v", c.Failed)
	}
}

func TestResult_unmarshalRunManifestV1Coverage(t *testing.T) {
	raw := `{"status":"complete","comments":[],"manifest":{"schema_version":"ocr.run-manifest/v1","terminal_state":"complete","coverage":{"selected":[{"item_id":"x","path":"a.go"}],"completed":[{"item_id":"x","path":"a.go"}],"failed":[],"excluded":[]}}}`
	var r ocr.Result
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	if r.Manifest.Coverage.Selected != 1 || r.Manifest.Coverage.Completed != 1 {
		t.Fatalf("coverage %+v", r.Manifest.Coverage)
	}
}

func TestManifestCoverage_unmarshalLegacyCounts(t *testing.T) {
	const raw = `{"selected":20,"completed":18,"failed":[{"path":"a.go","classification":"provider"}]}`
	var c ocr.ManifestCoverage
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatal(err)
	}
	if c.Selected != 20 || c.Completed != 18 || len(c.Failed) != 1 {
		t.Fatalf("got %+v", c)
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