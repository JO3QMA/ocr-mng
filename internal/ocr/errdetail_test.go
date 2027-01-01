package ocr_test

import (
	"strings"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/ocr"
)

func TestFailureDetailLines_budgetSample(t *testing.T) {
	t.Parallel()
	subtask := `Subtask error for group "internal/web/static/app.css": LLM completion error: POST "https://example/v1/chat/completions": 402 Payment Required {"code":"budget_guardrail_exceeded"}`
	stderr := "[ocr] " + subtask + "\nError: review failed: all 1 file review(s) failed — check your LLM configuration and API key"
	result := ocr.Result{
		Status: "failed",
		LLM:    ocr.LLMRef{Provider: "lolipop-api-gateway", Model: "deepseek/deepseek-v4-flash-0731"},
		Manifest: ocr.Manifest{
			Coverage: ocr.ManifestCoverage{
				Selected:  1,
				Completed: 0,
				Failed: []ocr.ManifestFailedItem{{
					Path:           "internal/web/static/app.css",
					Classification: "billing",
					Reason:         "LLM completion error: 402 Payment Required budget_guardrail_exceeded",
				}},
			},
		},
		RetryReport: ocr.RetryReport{
			Requests: []ocr.RetryRequest{{
				FilePath: "internal/web/static/app.css",
				Attempts: []ocr.RetryAttempt{{
					StatusCode: 402,
					ErrorClass: "billing",
				}},
			}},
		},
		Summary: ocr.Summary{Elapsed: "3s"},
	}
	lines := ocr.FailureDetailLines(result, stderr)
	if len(lines) < 2 {
		t.Fatalf("lines: %q", lines)
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "402") {
		t.Fatalf("expected HTTP 402 in %q", joined)
	}
	if !strings.Contains(joined, "app.css") {
		t.Fatalf("expected path in %q", joined)
	}
	if !strings.Contains(joined, "Subtask error") {
		t.Fatalf("expected subtask line in %q", joined)
	}
}

func TestAugmentReviewErrorMessage_appendsDetails(t *testing.T) {
	t.Parallel()
	base := "ocr review: review failed: all 1 file review(s) failed — check your LLM configuration and API key"
	result := ocr.Result{
		Manifest: ocr.Manifest{
			Coverage: ocr.ManifestCoverage{
				Failed: []ocr.ManifestFailedItem{{
					Path:   "a.go",
					Reason: "HTTP 402 (billing)",
				}},
			},
		},
	}
	got := ocr.AugmentReviewErrorMessage(base, result)
	if got == base {
		t.Fatalf("expected augmentation, got %q", got)
	}
	if !strings.Contains(got, "a.go") || !strings.Contains(got, "402") {
		t.Fatalf("got %q", got)
	}
}

func TestHasBudgetGuardrailSignal_retry402(t *testing.T) {
	t.Parallel()
	result := ocr.Result{
		RetryReport: ocr.RetryReport{
			Requests: []ocr.RetryRequest{{
				Attempts: []ocr.RetryAttempt{{StatusCode: 402, ErrorClass: "billing"}},
			}},
		},
	}
	if !ocr.HasBudgetGuardrailSignal(result, "") {
		t.Fatal("expected budget signal from 402")
	}
}