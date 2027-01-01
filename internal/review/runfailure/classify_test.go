package runfailure_test

import (
	"testing"

	"github.com/jo3qma/ocr-mng/internal/ocr"
	"github.com/jo3qma/ocr-mng/internal/review/runfailure"
)

func TestClassify_reviewTimeoutBeforeProvider503(t *testing.T) {
	t.Parallel()
	result := ocr.Result{
		Status: "partial",
		Warnings: ocr.Warnings{{
			Type:    ocr.WarningTypeReviewRoundFailed,
			Message: "round 2: LLM completion error: caller deadline exceeded: context deadline exceeded",
		}},
		Manifest: ocr.Manifest{
			TerminalState: "partial",
			Coverage: ocr.ManifestCoverage{
				Selected:  10,
				Completed: 2,
				Failed: []ocr.ManifestFailedItem{{
					Classification: "provider",
				}},
			},
		},
		RetryReport: ocr.RetryReport{
			Requests: []ocr.RetryRequest{{
				Attempts: []ocr.RetryAttempt{{StatusCode: 503, ErrorClass: "provider"}},
			}},
		},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryReviewTimeout {
		t.Fatalf("category %q, want review_timeout", cls.Category)
	}
}

func TestClassify_reviewTimeout_deadline(t *testing.T) {
	result := ocr.Result{
		Warnings: ocr.Warnings{{
			Type:    ocr.WarningTypeReviewRoundFailed,
			Message: "round 1: context deadline exceeded",
		}},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryReviewTimeout {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_reviewTimeout_excludesRoundFailedWithoutDeadline(t *testing.T) {
	result := ocr.Result{
		Warnings: ocr.Warnings{{
			Type:    ocr.WarningTypeReviewRoundFailed,
			Message: "round 1: model refused request",
		}},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryUnknown {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_reviewTimeout_ignoresCommentRefiled(t *testing.T) {
	result := ocr.Result{
		Warnings: ocr.Warnings{{
			Type:    ocr.WarningTypeCommentRefiled,
			Message: "deadline exceeded should not match",
		}},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryUnknown {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_provider503_partialSample(t *testing.T) {
	result := ocr.Result{
		Status:  "partial",
		Message: "Review partially complete: 1 finding(s); 18 of 20 selected item(s) failed.",
		LLM:     ocr.LLMRef{Provider: "OpenCode-Go-openai", Model: "deepseek-v4.1-flash"},
		Manifest: ocr.Manifest{
			TerminalState: "partial",
			Coverage: ocr.ManifestCoverage{
				Selected:  20,
				Completed: 2,
				Failed: []ocr.ManifestFailedItem{
					{Path: "a.go", Classification: "provider"},
					{Path: "b.go", Classification: "provider"},
				},
			},
		},
		RetryReport: ocr.RetryReport{
			Requests: []ocr.RetryRequest{{
				Attempts: []ocr.RetryAttempt{{StatusCode: 503, ErrorClass: "provider", FailurePhase: "http"}},
			}},
		},
		Summary: ocr.Summary{Elapsed: "3m56s"},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryProviderUnavailable {
		t.Fatalf("got %q", cls.Category)
	}
	if cls.Evidence.FailedItems != 18 || cls.Evidence.TotalItems != 20 {
		t.Fatalf("counts %+v", cls.Evidence)
	}
	if cls.Evidence.Provider != "OpenCode-Go-openai" {
		t.Fatalf("provider %q", cls.Evidence.Provider)
	}
}

func TestClassify_provider503_warningFallback(t *testing.T) {
	result := ocr.Result{
		Warnings: ocr.Warnings{{Type: "subtask_error", Message: "HTTP 503 Service Unavailable"}},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryProviderUnavailable {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_partialWithoutProviderSignals_unknown(t *testing.T) {
	result := ocr.Result{Status: "partial", Message: "partial without provider hints"}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryUnknown {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_partialToolLoopReviewIncomplete(t *testing.T) {
	const reason = "stopped after repeated rounds without a usable tool result"
	result := ocr.Result{
		Status:  "partial",
		Message: "Review partially complete: 5 finding(s); 4 of 21 selected item(s) failed.",
		Manifest: ocr.Manifest{
			TerminalState: "partial",
			Coverage: ocr.ManifestCoverage{
				Selected:  21,
				Completed: 17,
				Failed: []ocr.ManifestFailedItem{
					{Path: "internal/usecase/a.go", Reason: reason},
					{Path: "internal/usecase/b.go", Reason: reason},
					{Path: "internal/usecase/c.go", Reason: reason},
					{Path: "internal/usecase/d.go", Reason: reason},
				},
			},
		},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryReviewIncomplete {
		t.Fatalf("got %q", cls.Category)
	}
	if cls.Evidence.FailedItems != 4 || cls.Evidence.TotalItems != 21 {
		t.Fatalf("coverage %+v", cls.Evidence)
	}
}

func TestClassify_completedWithErrors_unknown(t *testing.T) {
	result := ocr.Result{Status: "completed_with_errors"}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryUnknown {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_warning503_ignoresSubstring1503ms(t *testing.T) {
	result := ocr.Result{
		Warnings: ocr.Warnings{{Type: "subtask_error", Message: "elapsed 1503ms waiting for model"}},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category == runfailure.CategoryProviderUnavailable {
		t.Fatal("1503ms should not match HTTP 503")
	}
}

func TestClassify_errorMessage_reviewTimeout(t *testing.T) {
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		ErrorMessage: "context deadline exceeded during ocr review",
	})
	if cls.Category != runfailure.CategoryReviewTimeout {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_errorMessage_provider503(t *testing.T) {
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		ErrorMessage: "ocr review failed: subtask failed: HTTP 503 Service Unavailable",
	})
	if cls.Category != runfailure.CategoryProviderUnavailable {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_errorMessage_provider503_ignoresNonOCR(t *testing.T) {
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		Result: ocr.Result{Status: "partial", Manifest: ocr.Manifest{TerminalState: "partial"}},
		ErrorMessage: "remove label: HTTP 503 Service Unavailable",
	})
	if cls.Category == runfailure.CategoryProviderUnavailable {
		t.Fatalf("non-OCR 503 should not classify as provider, got %q", cls.Category)
	}
}

func TestClassify_warningColon503_ignored(t *testing.T) {
	result := ocr.Result{
		Warnings: ocr.Warnings{{Type: "subtask_error", Message: "error at foo.go:503 in batch"}},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category == runfailure.CategoryProviderUnavailable {
		t.Fatal("line number :503 must not match provider 503")
	}
}

func TestClassify_reviewTimeout_subtaskErrorDeadline(t *testing.T) {
	result := ocr.Result{
		Warnings: ocr.Warnings{{Type: "subtask_error", Message: "context deadline exceeded"}},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category != runfailure.CategoryReviewTimeout {
		t.Fatalf("got %q", cls.Category)
	}
}

func TestClassify_retryRecovered_notProvider(t *testing.T) {
	result := ocr.Result{
		Status: "success",
		RetryReport: ocr.RetryReport{
			Requests: []ocr.RetryRequest{{
				Outcome: "succeeded",
				Attempts: []ocr.RetryAttempt{
					{StatusCode: 503, ErrorClass: "provider"},
					{StatusCode: 200, Outcome: "success"},
				},
			}},
		},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		Result:       result,
		ErrorMessage: "remove label: forbidden",
	})
	if cls.Category == runfailure.CategoryProviderUnavailable {
		t.Fatalf("recovered retry should not classify as provider, got %q", cls.Category)
	}
}

func TestClassify_partial_manifestRequiresMajority(t *testing.T) {
	result := ocr.Result{
		Status: "partial",
		Manifest: ocr.Manifest{
			TerminalState: "partial",
			Coverage: ocr.ManifestCoverage{
				Selected: 20,
				Failed: []ocr.ManifestFailedItem{
					{Classification: "config"},
					{Classification: "timeout"},
					{Classification: "provider"},
				},
			},
		},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Category == runfailure.CategoryProviderUnavailable {
		t.Fatal("single provider failure in manifest should not classify without majority or 503")
	}
}

func TestClassify_budgetGuardrail_beforeGenericUnknown(t *testing.T) {
	t.Parallel()
	result := ocr.Result{
		Status: "failed",
		RetryReport: ocr.RetryReport{
			Requests: []ocr.RetryRequest{{
				FilePath: "internal/web/static/app.css",
				Attempts: []ocr.RetryAttempt{{
					StatusCode: 402,
					ErrorClass: "billing",
				}},
			}},
		},
		Manifest: ocr.Manifest{
			Coverage: ocr.ManifestCoverage{
				Selected:  1,
				Completed: 0,
				Failed: []ocr.ManifestFailedItem{{
					Path:   "internal/web/static/app.css",
					Reason: "budget_guardrail_exceeded",
				}},
			},
		},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		Result:       result,
		ErrorMessage: "ocr review: review failed: all 1 file review(s) failed — check your LLM configuration and API key",
	})
	if cls.Category != runfailure.CategoryBudgetGuardrail {
		t.Fatalf("category %q, want budget_guardrail", cls.Category)
	}
	if cls.Evidence.HTTPStatus != 402 {
		t.Fatalf("http status %d", cls.Evidence.HTTPStatus)
	}
}

func TestClassify_budgetGuardrail_ignoresSummaryBudgetExceeded(t *testing.T) {
	t.Parallel()
	exceeded := true
	result := ocr.Result{
		Status:  "success",
		Summary: ocr.Summary{BudgetExceeded: &exceeded},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		Result:       result,
		ErrorMessage: "remove label: forbidden",
	})
	if cls.Category == runfailure.CategoryBudgetGuardrail {
		t.Fatalf("token budget_exceeded must not classify as budget_guardrail: %q", cls.Category)
	}
}

func TestClassify_budgetGuardrail_ignoresRecovered402(t *testing.T) {
	t.Parallel()
	result := ocr.Result{
		Status: "success",
		RetryReport: ocr.RetryReport{
			Requests: []ocr.RetryRequest{{
				Outcome: "succeeded",
				Attempts: []ocr.RetryAttempt{
					{StatusCode: 402, ErrorClass: "billing"},
					{StatusCode: 200, Outcome: "success"},
				},
			}},
		},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		Result:       result,
		ErrorMessage: "remove label: HTTP 402 Payment Required",
	})
	if cls.Category == runfailure.CategoryBudgetGuardrail {
		t.Fatal("recovered 402 must not classify as budget_guardrail")
	}
}

func TestClassify_budgetGuardrail_ignoresLineNumber402(t *testing.T) {
	t.Parallel()
	result := ocr.Result{Status: "failed"}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		Result:       result,
		ErrorMessage: "ocr review: error at foo.go:402 in batch",
	})
	if cls.Category == runfailure.CategoryBudgetGuardrail {
		t.Fatal(":402 line number must not match budget guardrail")
	}
}

func TestClassify_gatherEvidence_skipsZeroFailedCounts(t *testing.T) {
	result := ocr.Result{
		Status:  "partial",
		Message: "18 of 20 selected item(s) failed.",
		Manifest: ocr.Manifest{
			Coverage: ocr.ManifestCoverage{Selected: 20, Completed: 20},
		},
		RetryReport: ocr.RetryReport{
			Requests: []ocr.RetryRequest{{
				Attempts: []ocr.RetryAttempt{{StatusCode: 503, ErrorClass: "provider"}},
			}},
		},
	}
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{Result: result})
	if cls.Evidence.FailedItems != 18 || cls.Evidence.TotalItems != 20 {
		t.Fatalf("evidence %+v", cls.Evidence)
	}
}