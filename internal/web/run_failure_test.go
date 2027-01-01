package web

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/ocr"
	"github.com/jo3qma/ocr-mng/internal/review/runfailure"
	"github.com/jo3qma/ocr-mng/internal/store"
)

func TestBuildFailureBanner_reviewTimeout(t *testing.T) {
	loc := testPage().L
	ctx := runFailureContext{
		RunStatus: "failed",
		Result: ocr.Result{
			Warnings: ocr.Warnings{{
				Type:    ocr.WarningTypeReviewRoundFailed,
				Message: "caller deadline exceeded",
			}},
		},
		Parsed:       true,
		ErrorMessage: "ocr review completed with 1 warning(s)",
	}
	b := buildFailureBannerView(loc, ctx)
	if !b.Show || b.BannerType != "error" {
		t.Fatalf("banner %+v", b)
	}
	if b.Title != "処理が時間切れになりました" {
		t.Fatalf("title %q", b.Title)
	}
	if !strings.Contains(b.Body, "時間切れ") {
		t.Fatalf("body %q", b.Body)
	}
	if b.TechnicalOpen {
		t.Fatal("known category should start collapsed")
	}
}

func TestBuildFailureBanner_providerPartial_successWarning(t *testing.T) {
	loc := testPage().L
	ctx := runFailureContext{
		RunStatus: "success",
		Result: ocr.Result{
			Status: "partial",
			LLM:    ocr.LLMRef{Provider: "p1"},
			Manifest: ocr.Manifest{
				TerminalState: "partial",
				Coverage:      ocr.ManifestCoverage{Selected: 20, Completed: 2},
			},
			RetryReport: ocr.RetryReport{
				Requests: []ocr.RetryRequest{{
					Attempts: []ocr.RetryAttempt{{StatusCode: 503, ErrorClass: "provider"}},
				}},
			},
		},
		Parsed: true,
	}
	b := buildFailureBannerView(loc, ctx)
	if !b.Show || b.BannerType != "warning" {
		t.Fatalf("banner %+v", b)
	}
	if !strings.Contains(b.Title, "HTTP 503") {
		t.Fatalf("title %q", b.Title)
	}
}

func TestBuildFailureBanner_reviewIncomplete(t *testing.T) {
	const reason = "stopped after repeated rounds without a usable tool result"
	loc := testPage().L
	ctx := runFailureContext{
		RunStatus: "failed",
		Result: ocr.Result{
			Status: "partial",
			Manifest: ocr.Manifest{
				TerminalState: "partial",
				Coverage: ocr.ManifestCoverage{
					Selected:  21,
					Completed: 17,
					Failed: []ocr.ManifestFailedItem{
						{Path: "internal/usecase/a.go", Reason: reason},
					},
				},
			},
		},
		Parsed:       true,
		ErrorMessage: `ocr review completed with status "partial"`,
	}
	b := buildFailureBannerView(loc, ctx)
	if !b.Show || b.Title != "一部のファイルをレビューできませんでした" {
		t.Fatalf("banner %+v", b)
	}
	if !strings.Contains(b.Body, "ツール操作") {
		t.Fatalf("body %q", b.Body)
	}
	if !strings.Contains(b.TechnicalDetails, "internal/usecase/a.go") {
		t.Fatalf("technical %q", b.TechnicalDetails)
	}
	if !strings.Contains(b.TechnicalDetails, "ツールを繰り返し誤用") {
		t.Fatalf("technical %q", b.TechnicalDetails)
	}
	if strings.Contains(b.TechnicalDetails, reason) {
		t.Fatalf("raw English reason should not duplicate localized section: %q", b.TechnicalDetails)
	}
	if b.TechnicalOpen {
		t.Fatal("known category should start collapsed")
	}
}

func TestBuildFailureBanner_unknownOpenDetails(t *testing.T) {
	loc := testPage().L
	ctx := runFailureContext{
		RunStatus:    "failed",
		ErrorMessage: "llm: no api key",
	}
	b := buildFailureBannerView(loc, ctx)
	if !b.TechnicalOpen {
		t.Fatal("unknown should open technical details")
	}
	if b.Title != "レビューに失敗しました" {
		t.Fatalf("title %q", b.Title)
	}
	if strings.TrimSpace(b.Body) != "" {
		t.Fatalf("unknown body should be empty, got %q", b.Body)
	}
	if !strings.Contains(b.TechnicalDetails, "llm: no api key") {
		t.Fatalf("technical details %q", b.TechnicalDetails)
	}
}

func TestRenderRunDetailFailureBanners(t *testing.T) {
	run := store.ReviewRun{
		ID: 1, RepoID: 2, PRNumber: 3, Status: "failed",
		ErrorMessage: "ocr review completed with 1 warning(s)",
		RepoOwner: "acme", RepoName: "app",
	}
	fix := testRunDetail(run, summaryView{}, "")
	fix.FailureBanner = buildFailureBannerView(fix.L, runFailureContext{
		RunStatus: "failed",
		Parsed:    true,
		Result: ocr.Result{Warnings: ocr.Warnings{{
			Type: ocr.WarningTypeReviewRoundFailed, Message: "deadline exceeded",
		}}},
		ErrorMessage: run.ErrorMessage,
	})
	rec := httptest.NewRecorder()
	render(rec, "run_detail", fix)
	body := rec.Body.String()
	for _, want := range []string{"処理が時間切れになりました", "技術詳細を表示", "再実行"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in body", want)
		}
	}
	if strings.Contains(body, "<details") && strings.Contains(body, " open>") {
		t.Fatalf("timeout banner should not start with open details: %s", body)
	}
}

func TestDashboardFailedRunView_fromOCRFile(t *testing.T) {
	dir := t.TempDir()
	payload := `{
	  "status":"partial",
	  "llm":{"provider":"prov-a"},
	  "manifest":{"terminal_state":"partial","coverage":{"selected":20,"completed":2}},
	  "retry_report":{"requests":[{"attempts":[{"status_code":503,"error_class":"provider"}]}]}
	}`
	path := filepath.Join(dir, "run-9.json")
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	run := store.ReviewRun{
		ID: 9, Status: "failed", ErrorMessage: `ocr review completed with status "partial"`,
		OCROutputPath: path, RepoOwner: "o", RepoName: "r",
	}
	v := buildDashboardFailedRunView(testPage().L, run)
	if !v.ShowChip || v.ChipLabel != "プロバイダ 503" {
		t.Fatalf("chip %+v", v)
	}
	if !strings.Contains(v.ErrorSummary, "20 ファイル中 18 件") {
		t.Fatalf("summary %q", v.ErrorSummary)
	}
}

func TestFormatFailedCoverageItems_noTruncationAt50(t *testing.T) {
	loc := testPage().L
	const reason = "stopped after repeated rounds without a usable tool result"
	failed := make([]ocr.ManifestFailedItem, 50)
	for i := range failed {
		failed[i] = ocr.ManifestFailedItem{Path: fmt.Sprintf("file%d.go", i), Reason: reason}
	}
	out := formatFailedCoverageItems(loc, failed)
	if strings.Contains(out, loc.T("run_failure.technical.failed_items_truncated")) {
		t.Fatalf("50 items should not truncate: %q", out)
	}
}

func TestFormatFailedCoverageItems_truncatesAt51(t *testing.T) {
	loc := testPage().L
	const reason = "stopped after repeated rounds without a usable tool result"
	failed := make([]ocr.ManifestFailedItem, 51)
	for i := range failed {
		failed[i] = ocr.ManifestFailedItem{Path: fmt.Sprintf("file%d.go", i), Reason: reason}
	}
	out := formatFailedCoverageItems(loc, failed)
	if !strings.Contains(out, loc.T("run_failure.technical.failed_items_truncated")) {
		t.Fatal("expected truncation marker")
	}
	if strings.Contains(out, "file50.go") {
		t.Fatalf("file50 should be omitted: %q", out)
	}
}

func TestBuildTechnicalDetails_includesWarnings(t *testing.T) {
	loc := testPage().L
	cls := runfailure.ClassifyReviewRunFailure(runfailure.Input{
		Result: ocr.Result{Warnings: ocr.Warnings{{Message: "boom"}}},
	})
	details := buildTechnicalDetails(loc, "err msg", cls, "")
	if !strings.Contains(details, "err msg") || !strings.Contains(details, "boom") {
		t.Fatalf("details %q", details)
	}
	if !strings.Contains(details, "警告:") {
		t.Fatalf("expected localized warnings heading in %q", details)
	}
}