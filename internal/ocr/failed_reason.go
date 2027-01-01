package ocr

import "strings"

// FailedReasonKind classifies manifest coverage.failed[].reason from OCR.
type FailedReasonKind string

const (
	FailedReasonUnknown  FailedReasonKind = "unknown"
	FailedReasonToolLoop FailedReasonKind = "tool_loop"

	// OCR tool-loop stop phrases (keep in sync with docs/ocr-review-output.md).
	failedReasonToolLoopRepeatedRounds = "repeated rounds"
	failedReasonToolLoopUsableResult     = "usable tool result"
)

// ClassifyFailedItemReason maps a raw OCR failure reason to a known kind.
func ClassifyFailedItemReason(reason string) FailedReasonKind {
	if isToolLoopFailedReason(reason) {
		return FailedReasonToolLoop
	}
	return FailedReasonUnknown
}

func isToolLoopFailedReason(reason string) bool {
	r := strings.ToLower(strings.TrimSpace(reason))
	return strings.Contains(r, failedReasonToolLoopRepeatedRounds) &&
		strings.Contains(r, failedReasonToolLoopUsableResult)
}

// ToolLoopMajorityInManifest reports whether tool-loop failures use the same threshold
// as providerMajorityInManifest (n*2 >= len, at least half of failed items).
func ToolLoopMajorityInManifest(m Manifest) bool {
	failed := m.Coverage.Failed
	if len(failed) == 0 {
		return false
	}
	n := 0
	for _, item := range failed {
		if ClassifyFailedItemReason(item.Reason) == FailedReasonToolLoop {
			n++
		}
	}
	return n*2 >= len(failed)
}
