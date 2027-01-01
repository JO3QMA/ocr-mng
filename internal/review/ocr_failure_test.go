package review

import (
	"errors"
	"strings"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/ocr"
)

func TestOCRFailureError_enrichesGenericCLI(t *testing.T) {
	t.Parallel()
	cli := errors.New(`Error: review failed: all 1 file review(s) failed — check your LLM configuration and API key`)
	result := ocr.Result{
		Manifest: ocr.Manifest{
			Coverage: ocr.ManifestCoverage{
				Failed: []ocr.ManifestFailedItem{{
					Path:   "a.css",
					Reason: "402 Payment Required budget_guardrail_exceeded",
				}},
			},
		},
	}
	err := ocrFailureError(result, cli)
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "a.css") || !strings.Contains(msg, "402") {
		t.Fatalf("msg %q", msg)
	}
}