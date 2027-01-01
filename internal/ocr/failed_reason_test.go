package ocr

import "testing"

func TestClassifyFailedItemReason_toolLoop(t *testing.T) {
	raw := "stopped after repeated rounds without a usable tool result"
	if ClassifyFailedItemReason(raw) != FailedReasonToolLoop {
		t.Fatalf("got %q", ClassifyFailedItemReason(raw))
	}
}

func TestToolLoopMajorityInManifest(t *testing.T) {
	m := Manifest{
		Coverage: ManifestCoverage{
			Failed: []ManifestFailedItem{
				{Reason: "stopped after repeated rounds without a usable tool result"},
				{Reason: "stopped after repeated rounds without a usable tool result"},
				{Reason: "something else"},
			},
		},
	}
	if !ToolLoopMajorityInManifest(m) {
		t.Fatal("expected majority")
	}
}