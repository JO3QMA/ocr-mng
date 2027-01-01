package ocr

import "testing"

func TestClassifyFailedItemReason_toolLoop(t *testing.T) {
	for _, raw := range []string{
		"stopped after repeated rounds without a usable tool result",
		"stopped after repeated rounds without any usable tool result",
	} {
		if ClassifyFailedItemReason(raw) != FailedReasonToolLoop {
			t.Fatalf("%q got %q", raw, ClassifyFailedItemReason(raw))
		}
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