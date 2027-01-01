package web

import (
	"fmt"
	"strings"

	"github.com/jo3qma/ocr-mng/internal/ocr"
	"github.com/jo3qma/ocr-mng/internal/review/runfailure"
	"github.com/jo3qma/ocr-mng/internal/store"
	"github.com/jo3qma/ocr-mng/internal/web/i18n"
)

// failureBannerView is the run_detail notification banner for classified failures.
type failureBannerView struct {
	Show              bool
	BannerType        string // error | warning
	Title             string
	Body              string
	Action            string
	TechnicalDetails  string
	TechnicalOpen     bool
	RetryFormVisible  bool
}

type dashboardFailedRunView struct {
	Run           store.ReviewRun
	ChipLabel     string
	ShowChip      bool
	ErrorSummary  string
	ShowErrorLine bool
}

type runFailureContext struct {
	Result       ocr.Result
	Parsed       bool
	ErrorMessage string
	RunStatus    string
}

func loadRunFailureContext(run store.ReviewRun) runFailureContext {
	ctx := runFailureContext{
		ErrorMessage: run.ErrorMessage,
		RunStatus:    run.Status,
	}
	if run.OCROutputPath == "" {
		return ctx
	}
	b, err := readOCROutputLimited(run.OCROutputPath)
	if err != nil {
		return ctx
	}
	_, result, ok, _ := parseOCRRunOutput(b)
	if ok {
		ctx.Result = result
		ctx.Parsed = true
	}
	return ctx
}

func classifyFromContext(ctx runFailureContext) runfailure.Classification {
	if !ctx.Parsed && strings.TrimSpace(ctx.ErrorMessage) == "" {
		return runfailure.Classification{Category: runfailure.CategoryUnknown}
	}
	return runfailure.ClassifyReviewRunFailure(runfailure.Input{
		Result:       ctx.Result,
		ErrorMessage: ctx.ErrorMessage,
	})
}

func failureBannerType(runStatus string, result ocr.Result, cat runfailure.Category) string {
	if cat == runfailure.CategoryProviderUnavailable &&
		runStatus == "success" &&
		result.IsPartialTerminal() {
		return "warning"
	}
	return "error"
}

func shouldShowFailureBanner(ctx runFailureContext, cls runfailure.Classification, bannerType string) bool {
	if ctx.RunStatus == "failed" {
		if cls.Category != runfailure.CategoryUnknown {
			return true
		}
		return strings.TrimSpace(ctx.ErrorMessage) != ""
	}
	if ctx.RunStatus == "success" && bannerType == "warning" &&
		cls.Category == runfailure.CategoryProviderUnavailable {
		return true
	}
	return false
}

func buildFailureBannerView(loc i18n.Localizer, ctx runFailureContext) failureBannerView {
	cls := classifyFromContext(ctx)
	bannerType := failureBannerType(ctx.RunStatus, ctx.Result, cls.Category)
	if !shouldShowFailureBanner(ctx, cls, bannerType) {
		return failureBannerView{}
	}
	failedFilesSection := ""
	if ctx.Parsed {
		failedFilesSection = formatFailedCoverageItems(loc, ctx.Result.Manifest.Coverage.Failed)
	}
	errMsg := ctx.ErrorMessage
	if ctx.Parsed {
		if failedFilesSection != "" {
			errMsg = ocr.AugmentReviewErrorMessageWithoutManifestFailed(errMsg, ctx.Result)
		} else {
			errMsg = ocr.AugmentReviewErrorMessage(errMsg, ctx.Result)
		}
	}
	v := failureBannerView{
		Show:             true,
		BannerType:       bannerType,
		TechnicalDetails: buildTechnicalDetails(loc, errMsg, cls, failedFilesSection),
		TechnicalOpen:    cls.Category == runfailure.CategoryUnknown,
		RetryFormVisible: true,
	}
	switch cls.Category {
	case runfailure.CategoryReviewTimeout:
		v.Title = loc.T("run_failure.review_timeout.title")
		v.Body = loc.T("run_failure.review_timeout.body")
		v.Action = loc.T("run_failure.review_timeout.action")
	case runfailure.CategoryBudgetGuardrail:
		v.Title = budgetTitle(loc, cls.Evidence)
		v.Body = budgetBody(loc, cls.Evidence)
		v.Action = loc.T("run_failure.budget_guardrail.action")
	case runfailure.CategoryProviderUnavailable:
		v.Title = providerTitle(loc, cls.Evidence)
		v.Body = providerBody(loc, cls.Evidence, ctx.RunStatus)
		v.Action = loc.T("run_failure.provider_unavailable.action")
	case runfailure.CategoryReviewIncomplete:
		v.Title = loc.T("run_failure.review_incomplete.title")
		v.Body = reviewIncompleteBody(loc, cls.Evidence)
		v.Action = loc.T("run_failure.review_incomplete.action")
	default:
		v.Title = loc.T("run_detail.failed_banner")
		// ErrorMessage is shown only inside the open technical-details block.
	}
	return v
}

func providerTitle(loc i18n.Localizer, ev runfailure.Evidence) string {
	if ev.HTTPStatus > 0 {
		return fmt.Sprintf(loc.T("run_failure.provider_unavailable.title"), ev.HTTPStatus)
	}
	return loc.T("run_failure.provider_unavailable.title_no_status")
}

func providerBody(loc i18n.Localizer, ev runfailure.Evidence, runStatus string) string {
	failed, total := ev.FailedItems, ev.TotalItems
	if total <= 0 || failed <= 0 {
		return loc.T("run_failure.provider_unavailable.body_no_counts")
	}
	a, b := coverageFormatOrder(loc, total, failed)
	var body string
	if ev.Provider != "" {
		body = fmt.Sprintf(loc.T("run_failure.provider_unavailable.body_with_provider"), ev.Provider, a, b)
	} else {
		body = fmt.Sprintf(loc.T("run_failure.provider_unavailable.body"), a, b)
	}
	if providerPartialCompletionNote(failed, total) {
		body += " " + loc.T("run_failure.provider_unavailable.partial_note")
	}
	return body
}

func providerPartialCompletionNote(failed, total int) bool {
	return failed > 0 && total > 0 && failed < total
}

func reviewIncompleteBody(loc i18n.Localizer, ev runfailure.Evidence) string {
	failed, total := ev.FailedItems, ev.TotalItems
	if total <= 0 || failed <= 0 {
		return loc.T("run_failure.review_incomplete.body_no_counts")
	}
	a, b := coverageFormatOrder(loc, total, failed)
	body := fmt.Sprintf(loc.T("run_failure.review_incomplete.body"), a, b)
	if providerPartialCompletionNote(failed, total) {
		body += " " + loc.T("run_failure.review_incomplete.partial_note")
	}
	return body
}

func humanizeFailedItemReason(loc i18n.Localizer, reason string) string {
	switch ocr.ClassifyFailedItemReason(reason) {
	case ocr.FailedReasonToolLoop:
		return loc.T("run_failure.reason.tool_loop_exhausted")
	default:
		return strings.TrimSpace(reason)
	}
}

func formatFailedCoverageItems(loc i18n.Localizer, failed []ocr.ManifestFailedItem) string {
	const maxItems = 50
	displayable := make([]ocr.ManifestFailedItem, 0, len(failed))
	for _, item := range failed {
		if strings.TrimSpace(item.Path) != "" {
			displayable = append(displayable, item)
		}
	}
	if len(displayable) == 0 {
		return ""
	}
	limit := len(displayable)
	if limit > maxItems {
		limit = maxItems
	}
	var b strings.Builder
	for i := 0; i < limit; i++ {
		item := displayable[i]
		path := strings.TrimSpace(item.Path)
		reason := humanizeFailedItemReason(loc, item.Reason)
		if reason == "" {
			reason = loc.T("run_failure.reason.unknown")
		}
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, loc.T("run_failure.technical.failed_item_line"), path, reason)
	}
	if len(displayable) > maxItems {
		b.WriteString("\n")
		b.WriteString(loc.T("run_failure.technical.failed_items_truncated"))
	}
	return b.String()
}

func buildTechnicalDetails(loc i18n.Localizer, errorMessage string, cls runfailure.Classification, failedFilesSection string) string {
	var b strings.Builder
	if msg := strings.TrimSpace(errorMessage); msg != "" {
		b.WriteString(msg)
	}
	appendSection := func(heading, body string) {
		body = strings.TrimSpace(body)
		if body == "" {
			return
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		if heading != "" {
			b.WriteString(heading)
			b.WriteString("\n")
		}
		b.WriteString(body)
	}
	if len(cls.Evidence.WarningLines) > 0 {
		appendSection(loc.T("run_failure.technical.warnings_heading"), strings.Join(cls.Evidence.WarningLines, "\n"))
	}
	if cls.Evidence.Elapsed != "" {
		appendSection("", fmt.Sprintf(loc.T("run_failure.technical.elapsed"), cls.Evidence.Elapsed))
	}
	if cls.Evidence.TotalItems > 0 && cls.Evidence.FailedItems > 0 {
		appendSection("", fmt.Sprintf(loc.T("run_failure.technical.coverage"), cls.Evidence.FailedItems, cls.Evidence.TotalItems))
	}
	if failedFilesSection != "" {
		appendSection(loc.T("run_failure.technical.failed_files_heading"), failedFilesSection)
	}
	if cls.Evidence.HTTPStatus > 0 {
		appendSection("", fmt.Sprintf(loc.T("run_failure.technical.http_status"), cls.Evidence.HTTPStatus))
	}
	if cls.Evidence.Provider != "" &&
		(cls.Category == runfailure.CategoryProviderUnavailable || cls.Category == runfailure.CategoryBudgetGuardrail) {
		line := cls.Evidence.Provider
		if cls.Evidence.Model != "" {
			line += " / " + cls.Evidence.Model
		}
		appendSection("", fmt.Sprintf(loc.T("run_failure.technical.provider"), line))
	}
	return b.String()
}

func budgetTitle(loc i18n.Localizer, ev runfailure.Evidence) string {
	if ev.HTTPStatus == 402 {
		return fmt.Sprintf(loc.T("run_failure.budget_guardrail.title"), ev.HTTPStatus)
	}
	return loc.T("run_failure.budget_guardrail.title_no_status")
}

func budgetBody(loc i18n.Localizer, ev runfailure.Evidence) string {
	failed, total := ev.FailedItems, ev.TotalItems
	if total > 0 && failed > 0 {
		a, b := coverageFormatOrder(loc, total, failed)
		return fmt.Sprintf(loc.T("run_failure.budget_guardrail.body_with_counts"), a, b)
	}
	return loc.T("run_failure.budget_guardrail.body")
}

func coverageFormatOrder(loc i18n.Localizer, total, failed int) (a, b int) {
	if loc.Lang() == "ja" {
		return total, failed
	}
	return failed, total
}

func dashboardChipLabel(loc i18n.Localizer, cat runfailure.Category, ev runfailure.Evidence) (label string, show bool) {
	switch cat {
	case runfailure.CategoryReviewTimeout:
		return loc.T("run_failure.review_timeout.chip"), true
	case runfailure.CategoryBudgetGuardrail:
		return loc.T("run_failure.budget_guardrail.chip"), true
	case runfailure.CategoryProviderUnavailable:
		if ev.HTTPStatus > 0 {
			return loc.T("run_failure.provider_unavailable.chip"), true
		}
		return loc.T("run_failure.provider_unavailable.chip_no_status"), true
	case runfailure.CategoryReviewIncomplete:
		return loc.T("run_failure.review_incomplete.chip"), true
	default:
		return "", false
	}
}

func dashboardFailureSummary(loc i18n.Localizer, ctx runFailureContext, cls runfailure.Classification) string {
	switch cls.Category {
	case runfailure.CategoryReviewTimeout:
		return loc.T("run_failure.review_timeout.dashboard_summary")
	case runfailure.CategoryBudgetGuardrail:
		return loc.T("run_failure.budget_guardrail.dashboard_summary")
	case runfailure.CategoryProviderUnavailable:
		ev := cls.Evidence
		if ev.TotalItems > 0 && ev.FailedItems > 0 {
			a, b := coverageFormatOrder(loc, ev.TotalItems, ev.FailedItems)
			if ev.HTTPStatus > 0 {
				return fmt.Sprintf(loc.T("run_failure.provider_unavailable.dashboard_summary"), a, b, ev.HTTPStatus)
			}
			return fmt.Sprintf(loc.T("run_failure.provider_unavailable.dashboard_summary_no_status"), a, b)
		}
		if ev.HTTPStatus > 0 {
			return loc.T("run_failure.provider_unavailable.dashboard_summary_short")
		}
		return loc.T("run_failure.provider_unavailable.dashboard_summary_short_no_status")
	case runfailure.CategoryReviewIncomplete:
		ev := cls.Evidence
		if ev.TotalItems > 0 && ev.FailedItems > 0 {
			a, b := coverageFormatOrder(loc, ev.TotalItems, ev.FailedItems)
			return fmt.Sprintf(loc.T("run_failure.review_incomplete.dashboard_summary"), a, b)
		}
		return loc.T("run_failure.review_incomplete.dashboard_summary_short")
	default:
		return dashboardErrorSummary(ctx.ErrorMessage)
	}
}

func buildDashboardFailedRunView(loc i18n.Localizer, run store.ReviewRun) dashboardFailedRunView {
	ctx := loadRunFailureContext(run)
	cls := classifyFromContext(ctx)
	chip, showChip := dashboardChipLabel(loc, cls.Category, cls.Evidence)
	summary := dashboardFailureSummary(loc, ctx, cls)
	v := dashboardFailedRunView{
		Run:          run,
		ChipLabel:    chip,
		ShowChip:     showChip,
		ErrorSummary: summary,
	}
	v.ShowErrorLine = strings.TrimSpace(summary) != ""
	return v
}

func buildDashboardFailedRunViews(loc i18n.Localizer, runs []store.ReviewRun) []dashboardFailedRunView {
	out := make([]dashboardFailedRunView, len(runs))
	for i, run := range runs {
		out[i] = buildDashboardFailedRunView(loc, run)
	}
	return out
}