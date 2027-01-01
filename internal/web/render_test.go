package web

import (
	"fmt"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/jo3qma/ocr-mng/internal/ocr"
	"github.com/jo3qma/ocr-mng/internal/store"
	"github.com/jo3qma/ocr-mng/internal/version"
	"github.com/jo3qma/ocr-mng/internal/web/i18n"
)

func testPage() page {
	loc := i18n.New("ja")
	return page{Title: "Dashboard", Lang: "ja", L: loc, NavActive: NavDashboard, VersionFooter: "dev"}
}

type runDetailFixture struct {
	page
	Run           store.ReviewRun
	SummaryView   summaryView
	OCRJSON       string
	OCRView       ocrResultView
	PRURL         string
	Breadcrumbs   []breadcrumbItem
	FailureBanner failureBannerView
}

func testRunDetail(run store.ReviewRun, summary summaryView, ocrJSON string) runDetailFixture {
	fix := runDetailFixture{page: testPage(), Run: run, SummaryView: summary, OCRJSON: ocrJSON}
	fix.FailureBanner = buildFailureBannerView(fix.L, runFailureContext{
		ErrorMessage: run.ErrorMessage,
		RunStatus:    run.Status,
	})
	return fix
}

func TestFormatCommaInt64(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{"0", "0"},
		{"999", "999"},
		{"1000", "1,000"},
		{"1344922", "1,344,922"},
		{"-42", "-42"},
		{fmt.Sprint(math.MinInt64), "-9,223,372,036,854,775,808"},
	} {
		var n int64
		if _, err := fmt.Sscanf(tc.in, "%d", &n); err != nil {
			t.Fatal(err)
		}
		if got := humanize.Comma(n); got != tc.want {
			t.Fatalf("humanize.Comma(%d) = %q, want %q", n, got, tc.want)
		}
	}
}

func intPtr(v int) *int       { return &v }
func int64Ptr(v int64) *int64 { return &v }
func boolPtr(v bool) *bool    { return &v }

func TestBuildSummaryView(t *testing.T) {
	loc := i18n.New("ja")
	tests := []struct {
		name        string
		summary     ocr.Summary
		wantVisible bool
		wantBudget  bool
		wantRows    []summaryRow
	}{
		{
			name:        "empty",
			summary:     ocr.Summary{},
			wantVisible: false,
		},
		{
			name: "all fields",
			summary: ocr.Summary{
				FilesReviewed:   intPtr(16),
				Comments:        intPtr(6),
				TotalTokens:     int64Ptr(1344922),
				InputTokens:     int64Ptr(1269674),
				OutputTokens:    int64Ptr(75248),
				CacheReadTokens: int64Ptr(1077120),
				Elapsed:         "3m55s",
			},
			wantVisible: true,
			wantRows: []summaryRow{
				{loc.T("run_detail.summary.files_reviewed"), "16"}, // label: 対象ファイル数
				{loc.T("run_detail.summary.comments"), "6"},
				{loc.T("run_detail.summary.total_tokens"), "1,344,922"},
				{loc.T("run_detail.summary.input_tokens"), "1,269,674"},
				{loc.T("run_detail.summary.output_tokens"), "75,248"},
				{loc.T("run_detail.summary.cache_read_tokens"), "1,077,120"},
				{loc.T("run_detail.summary.elapsed"), "3m55s"},
			},
		},
		{
			name:        "budget only",
			summary:     ocr.Summary{BudgetExceeded: boolPtr(true)},
			wantVisible: true,
			wantBudget:  true,
		},
		{
			name: "elapsed whitespace only",
			summary: ocr.Summary{
				FilesReviewed: intPtr(1),
				Elapsed:       "   ",
			},
			wantVisible: true,
			wantRows: []summaryRow{
				{loc.T("run_detail.summary.files_reviewed"), "1"},
			},
		},
		{
			name: "partial fields",
			summary: ocr.Summary{
				TotalTokens: int64Ptr(100),
			},
			wantVisible: true,
			wantRows: []summaryRow{
				{loc.T("run_detail.summary.total_tokens"), "100"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildSummaryView(loc, tc.summary)
			if got.Visible != tc.wantVisible {
				t.Fatalf("Visible = %v, want %v", got.Visible, tc.wantVisible)
			}
			if got.BudgetWarning != tc.wantBudget {
				t.Fatalf("BudgetWarning = %v, want %v", got.BudgetWarning, tc.wantBudget)
			}
			if len(got.Rows) != len(tc.wantRows) {
				t.Fatalf("Rows = %+v, want %+v", got.Rows, tc.wantRows)
			}
			for i := range tc.wantRows {
				if got.Rows[i] != tc.wantRows[i] {
					t.Fatalf("Rows[%d] = %+v, want %+v", i, got.Rows[i], tc.wantRows[i])
				}
			}
		})
	}
}

func TestRenderSettingsLLMRotationWidget(t *testing.T) {
	l := i18n.New("ja")
	widget := buildLLMRotationWidget(l, "default_llm_pairs", true, []llmPairOption{
		{Value: "1:2", Label: "A / m1"},
		{Value: "3:4", Label: "B / m2"},
	}, []store.LLMPair{{ProviderID: 1, ModelID: 2}, {ProviderID: 3, ModelID: 4}})
	rec := httptest.NewRecorder()
	render(rec, "settings", struct {
		page
		Settings    store.GlobalSettings
		LLMRotation llmRotationWidget
	}{
		page:        testPage(),
		Settings:    store.GlobalSettings{PollIntervalSeconds: 60},
		LLMRotation: widget,
	})
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	for _, want := range []string{
		`class="llm-rotation"`,
		`name="default_llm_pairs"`,
		`data-llm-gated-save`,
		`llm-rotation-add-btn`,
		`<option value="1:2" selected`,
		`llm-rotation-row-tpl`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in body", want)
		}
	}
	secondRow := strings.Split(body, `id="llm-rotation-default_llm_pairs-1"`)[1]
	if strings.Count(secondRow[:strings.Index(secondRow, "</select>")], `value="1:2"`) != 0 {
		t.Fatal("second rotation row must not list pair already chosen in row 0")
	}
}

func TestRenderRunDetailRetryButton(t *testing.T) {
	run := store.ReviewRun{
		ID: 7, RepoID: 2, PRNumber: 11, Status: "failed",
		ErrorMessage: "ocr exited 1", RepoOwner: "acme", RepoName: "app",
	}
	rec := httptest.NewRecorder()
	render(rec, "run_detail", testRunDetail(run, summaryView{}, ""))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d body %q", rec.Code, body)
	}
	for _, want := range []string{
		`action="/repos/2/review"`,
		`name="pr_number" value="11"`,
		`class="dads-button"`,
		`rm-facts`,
		`dads-chip-label`,
		"再実行",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %q", want, body)
		}
	}

	run.Status = "success"
	rec = httptest.NewRecorder()
	render(rec, "run_detail", testRunDetail(run, summaryView{}, ""))
	if strings.Contains(rec.Body.String(), "再実行") {
		t.Fatalf("retry button on success: %q", rec.Body.String())
	}
}

func TestRenderRunDetailTimes(t *testing.T) {
	t.Setenv("RM_TIMEZONE", "Asia/Tokyo")
	resetUITimezone()
	started := time.Date(2026, 7, 17, 10, 0, 0, 0, time.UTC)
	finished := time.Date(2026, 7, 17, 10, 5, 0, 0, time.UTC)
	run := store.ReviewRun{
		ID: 1, RepoID: 2, PRNumber: 3, Status: "success",
		CreatedAt: time.Date(2026, 7, 17, 9, 55, 0, 0, time.UTC),
		StartedAt: &started, FinishedAt: &finished,
		RepoOwner: "acme", RepoName: "app",
	}
	rec := httptest.NewRecorder()
	render(rec, "run_detail", testRunDetail(run, summaryView{}, ""))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d body %q", rec.Code, body)
	}
	for _, want := range []string{"受付日時", "開始日時", "終了日時", "2026-07-17 18:55 JST", "2026-07-17 19:00 JST", "2026-07-17 19:05 JST"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %q", want, body)
		}
	}
}

func TestRenderRunDetailSummary(t *testing.T) {
	files := 16
	tokens := int64(1344922)
	budget := true
	run := store.ReviewRun{ID: 1, PRNumber: 2, Status: "success", RepoOwner: "acme", RepoName: "app"}
	summary := ocr.Summary{
		FilesReviewed:  &files,
		TotalTokens:    &tokens,
		Elapsed:        "3m55s",
		BudgetExceeded: &budget,
	}
	rec := httptest.NewRecorder()
	render(rec, "run_detail", testRunDetail(run, buildSummaryView(testPage().L, summary), "{}"))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d body %q", rec.Code, body)
	}
	for _, want := range []string{
		"OCR結果",
		"対象ファイル数",
		"16",
		"1,344,922",
		"3m55s",
		"OCR のトークン予算を超過しました。",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %q", want, body)
		}
	}
}

func TestRenderRunDetailRawJSONDisclosure(t *testing.T) {
	longJSON := `{"lines":[` + strings.Repeat(`"entry",`, 40) + `"end"]}`
	run := store.ReviewRun{ID: 1, PRNumber: 2, Status: "success", RepoOwner: "acme", RepoName: "app"}

	t.Run("ja", func(t *testing.T) {
		rec := httptest.NewRecorder()
		render(rec, "run_detail", testRunDetail(run, summaryView{}, longJSON))
		body := rec.Body.String()
		if rec.Code != 200 {
			t.Fatalf("status %d", rec.Code)
		}
		assertRawJSONDisclosureMarkup(t, body, "JSONをコピー", "コピーしました", "コピーに失敗しました")
	})

	t.Run("en", func(t *testing.T) {
		p := testPage()
		p.L = i18n.New("en")
		p.Lang = "en"
		rec := httptest.NewRecorder()
		render(rec, "run_detail", runDetailFixture{page: p, Run: run, SummaryView: summaryView{}, OCRJSON: longJSON})
		body := rec.Body.String()
		if rec.Code != 200 {
			t.Fatalf("status %d", rec.Code)
		}
		assertRawJSONDisclosureMarkup(t, body, "Copy JSON", "Copied", "Copy failed")
	})
}

func assertRawJSONDisclosureMarkup(t *testing.T, body, copyLabel, copiedLabel, failedLabel string) {
	t.Helper()
	summaryEnd := strings.Index(body, "</summary>")
	if summaryEnd < 0 {
		t.Fatal("missing disclosure summary")
	}
	if strings.Contains(body[:summaryEnd], "rm-raw-json-copy") {
		t.Fatal("copy button must not appear inside summary")
	}
	for _, want := range []string{
		`<div class="rm-raw-json-toolbar"`,
		`data-copy-label="` + copyLabel + `"`,
		`data-copied-label="` + copiedLabel + `"`,
		`data-copy-failed-label="` + failedLabel + `"`,
		`class="dads-button rm-raw-json-copy" data-type="outline" data-size="sm"`,
		copyLabel,
		`class="rm-raw-json-copy-status dads-u-visually-hidden" aria-live="polite" aria-atomic="true"`,
		`__rmRawJsonCopyBound`,
		`<pre class="rm-pre rm-pre--raw-json">`,
		`rm-raw-json-toolbar`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in body", want)
		}
	}
	toolbarIdx := strings.Index(body, `class="rm-raw-json-toolbar"`)
	preIdx := strings.Index(body, `<pre class="rm-pre rm-pre--raw-json">`)
	summaryClose := strings.Index(body, "</summary>")
	if toolbarIdx < summaryClose || preIdx < toolbarIdx {
		t.Fatalf("toolbar/pre order invalid: summaryClose=%d toolbar=%d pre=%d", summaryClose, toolbarIdx, preIdx)
	}
}

func TestRenderRunDetailSummaryBudgetOnly(t *testing.T) {
	budget := true
	run := store.ReviewRun{ID: 1, PRNumber: 2, Status: "success", RepoOwner: "acme", RepoName: "app"}
	summary := ocr.Summary{BudgetExceeded: &budget}
	rec := httptest.NewRecorder()
	render(rec, "run_detail", testRunDetail(run, buildSummaryView(testPage().L, summary), "{}"))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d body %q", rec.Code, body)
	}
	if !strings.Contains(body, "OCR のトークン予算を超過しました。") {
		t.Fatalf("missing budget warning in %q", body)
	}
	if !strings.Contains(body, "OCR結果") {
		t.Fatalf("missing OCR card in %q", body)
	}
}

func TestRenderDashboardFailedErrorSummary(t *testing.T) {
	longOCR := "ocr failed:\n" + strings.Repeat("log line with details ", 30)
	truncated := dashboardErrorSummary(longOCR)
	run := store.ReviewRun{
		ID: 42, RepoID: 1, PRNumber: 99, Status: "failed",
		ErrorMessage: longOCR, RepoOwner: "acme", RepoName: "app",
	}
	rec := httptest.NewRecorder()
	loc := testPage().L
	failedView := dashboardFailedRunView{
		Run: run, ErrorSummary: truncated, ShowErrorLine: true,
	}
	render(rec, "dashboard", struct {
		page
		RepoCount       int
		HostCount       int
		Runs            any
		FailedRuns      []dashboardFailedRunView
		Failed24h       int
		RunningCount    int
		RecentCount     int
		ShowSetupNotice bool
	}{page: testPage(), FailedRuns: []dashboardFailedRunView{failedView}, Failed24h: 1})
	_ = loc
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(body, `class="dashboard-failed-item__link"`) {
		t.Fatalf("missing link wrapper")
	}
	if !strings.Contains(body, `class="dashboard-failed-item__error"`) {
		t.Fatalf("missing error summary element")
	}
	if strings.Contains(body, longOCR) {
		t.Fatalf("full error should not appear on dashboard")
	}
	if !strings.Contains(body, truncated) {
		t.Fatalf("missing truncated summary %q", truncated)
	}
	idxLink := strings.Index(body, `class="dashboard-failed-item__link"`)
	idxErr := strings.Index(body, `class="dashboard-failed-item__error"`)
	if idxLink == -1 || idxErr == -1 || idxLink > idxErr {
		t.Fatalf("link should precede error summary")
	}
}

func TestRenderRunDetailFailedErrorScrollBody(t *testing.T) {
	longOCR := "ocr failed:\nline1\nline2\n" + strings.Repeat("x", 500)
	run := store.ReviewRun{
		ID: 7, RepoID: 2, PRNumber: 11, Status: "failed",
		ErrorMessage: longOCR, RepoOwner: "acme", RepoName: "app",
	}
	fix := testRunDetail(run, summaryView{}, "")
	fix.FailureBanner.TechnicalDetails = longOCR
	fix.FailureBanner.TechnicalOpen = true
	rec := httptest.NewRecorder()
	render(rec, "run_detail", fix)
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(body, `class="run-detail-error-body"`) {
		t.Fatalf("missing scroll container")
	}
	if !strings.Contains(body, longOCR) {
		t.Fatalf("full error should appear on detail page")
	}
}

func TestRenderDashboard(t *testing.T) {
	rec := httptest.NewRecorder()
	render(rec, "dashboard", struct {
		page
		RepoCount       int
		HostCount       int
		Runs            any
		FailedRuns      any
		Failed24h       int
		ShowSetupNotice bool
	}{page: testPage(), RepoCount: 0, HostCount: 0, Runs: nil, FailedRuns: nil, ShowSetupNotice: true})
	if rec.Code != 200 {
		t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
	}
}

func TestRenderHosts(t *testing.T) {
	rec := httptest.NewRecorder()
	render(rec, "hosts", struct {
		page
		Hosts any
	}{page: testPage(), Hosts: nil})
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestRenderAbout(t *testing.T) {
	rec := httptest.NewRecorder()
	render(rec, "about", struct {
		page
		Info version.AboutInfo
	}{
		page: testPage(),
		Info: version.AboutInfo{
			ReviewManager:  "dev (abc1234)",
			DockerImageTag: "local",
			BaseImageFrom:  "debian:bookworm-slim",
			BaseImageOS:    "Debian GNU/Linux 12 (bookworm)",
			GitCLI:         "git version 2.43.0",
			OCRCLI:         "1.0.9 (abc1234)",
		},
	})
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d body %q", rec.Code, body)
	}
	for _, want := range []string{"バージョン情報", "Review Manager", "dev (abc1234)", "debian:bookworm-slim", "git version 2.43.0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in body", want)
		}
	}
}

func TestRenderRunDetailRunningLLM(t *testing.T) {
	run := store.ReviewRun{
		ID: 1, PRNumber: 2, Status: "running",
		LLMProviderName: "Anthropic", LLMModelName: "claude-x",
		RepoOwner: "acme", RepoName: "app",
	}
	rec := httptest.NewRecorder()
	render(rec, "run_detail", testRunDetail(run, summaryView{}, ""))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d body %q", rec.Code, body)
	}
	for _, want := range []string{"<dt>LLM</dt><dd>Anthropic / claude-x", "setTimeout(function(){location.reload()},5000)"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %q", want, body)
		}
	}
}

func TestRenderRunsLLMColumn(t *testing.T) {
	runs := []store.ReviewRun{{
		ID: 1, PRNumber: 2, Status: "running", TriggerKind: "manual",
		LLMProviderName: "Anthropic", LLMModelName: "claude-x",
		RepoOwner: "acme", RepoName: "app",
	}}
	rec := httptest.NewRecorder()
	render(rec, "runs", struct {
		page
		Runs     []store.ReviewRun
		ListView runsListView
	}{page: testPage(), Runs: runs, ListView: runsListView{Filter: runsListQuery{}, Page: 1, TotalPages: 1}})
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d body %q", rec.Code, body)
	}
	for _, want := range []string{">LLM</th>", "Anthropic / claude-x"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %q", want, body)
		}
	}
}
