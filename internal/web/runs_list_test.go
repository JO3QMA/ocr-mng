package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jo3qma/ocr-mng/internal/store"
)

func TestParseRunsListQuery_clampAndSince(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/runs?status=failed&repo=3&page=99&since=24h&page=2", nil)
	q := parseRunsListQuery(r)
	if q.Status != "failed" || q.RepoID != 3 || q.Since != runsSince24h {
		t.Fatalf("unexpected query: %+v", q)
	}
	r7 := httptest.NewRequest(http.MethodGet, "/runs?since=7d", nil)
	if parseRunsListQuery(r7).Since != runsSince7d {
		t.Fatal("expected 7d since")
	}
	rBad := httptest.NewRequest(http.MethodGet, "/runs?since=30d", nil)
	if parseRunsListQuery(rBad).Since != "" {
		t.Fatal("invalid since ignored")
	}
	if clampRunsPage(99, 25) != 2 {
		t.Fatalf("expected page clamp to 2 for 25 items")
	}
	if clampRunsPage(0, 0) != 1 {
		t.Fatalf("empty total -> page 1")
	}
	if clampRunsPage(3, 25) != 2 {
		t.Fatalf("page beyond total")
	}

	bad := httptest.NewRequest(http.MethodGet, "/runs?status=nope&repo=abc&page=-1", nil)
	q2 := parseRunsListQuery(bad)
	if q2.Status != "" || q2.RepoID != 0 || q2.Page != 1 {
		t.Fatalf("invalid ignored: %+v", q2)
	}
}

func TestRunsListURL_preservesFilters(t *testing.T) {
	u := runsListURL(runsListQuery{Status: "failed", RepoID: 7, Since: runsSince24h, Page: 2})
	if !strings.Contains(u, "status=failed") || !strings.Contains(u, "repo=7") || !strings.Contains(u, "since=24h") || !strings.Contains(u, "page=2") {
		t.Fatalf("url: %s", u)
	}
	if failedRuns24hPath != "/runs?status=failed&since=24h" {
		t.Fatalf("bad failed path")
	}
}

func TestRunsListHandler_filterAndPagination(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	ctx := context.Background()
	st := s.store
	for i := 0; i < 25; i++ {
		if _, err := st.CreateReviewRun(ctx, store.ReviewRun{RepoID: repoID, PRNumber: i + 1, Status: "failed", TriggerKind: "manual"}); err != nil {
			t.Fatal(err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/runs?status=failed&page=2", nil)
	req.SetBasicAuth("admin", "admin")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(body, `name="status"`) || !strings.Contains(body, `value="failed"`) || !strings.Contains(body, "selected") {
		t.Fatalf("status filter not preserved")
	}
	if !strings.Contains(body, "dads-pagination") || !strings.Contains(body, `aria-current="page"`) {
		t.Fatalf("missing numbered pagination")
	}
	if !strings.Contains(body, `aria-current="page"`) || !strings.Contains(body, "前のページ") {
		t.Fatalf("expected page 2 pagination in body")
	}

	req2 := httptest.NewRequest(http.MethodGet, "/runs?status=failed&since=24h", nil)
	req2.SetBasicAuth("admin", "admin")
	rec2 := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec2, req2)
	body2 := rec2.Body.String()
	if !strings.Contains(body2, `id="runs-filter-since"`) || !strings.Contains(body2, `value="24h"`) || !strings.Contains(body2, "24時間以内") {
		t.Fatalf("since period select missing or wrong: %s", body2[:min(1200, len(body2))])
	}
}

func TestRunsListHandler_since7dFilter(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	ctx := context.Background()
	old := time.Now().Add(-8 * 24 * time.Hour).UTC()
	recent := time.Now().Add(-2 * 24 * time.Hour).UTC()
	for _, fin := range []time.Time{old, recent} {
		id, err := s.store.CreateReviewRun(ctx, store.ReviewRun{
			RepoID: repoID, PRNumber: int(fin.Unix()%1000), Status: "failed", TriggerKind: "manual",
		})
		if err != nil {
			t.Fatal(err)
		}
		run, _ := s.store.GetReviewRun(ctx, id)
		run.FinishedAt = &fin
		if err := s.store.UpdateReviewRun(ctx, run); err != nil {
			t.Fatal(err)
		}
	}
	opts := runsListStoreOpts(runsListQuery{Status: "failed", Since: runsSince7d})
	n, err := s.store.CountReviewRunsFiltered(ctx, opts)
	if err != nil || n != 1 {
		t.Fatalf("7d list count: %d err %v", n, err)
	}
	req := httptest.NewRequest(http.MethodGet, "/runs?status=failed&since=7d", nil)
	req.SetBasicAuth("admin", "admin")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if !strings.Contains(body, "全1件") || !strings.Contains(body, `value="7d"`) || !strings.Contains(body, "7日以内") {
		t.Fatalf("7d filter UI/body: %s", body[:min(1500, len(body))])
	}
}

func TestFailed24hFilter_matchesDashboardCount(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	ctx := context.Background()
	now := time.Now().UTC()
	old := now.Add(-48 * time.Hour)
	for i := 0; i < 4; i++ {
		id, err := s.store.CreateReviewRun(ctx, store.ReviewRun{
			RepoID: repoID, PRNumber: 200 + i, Status: "failed", TriggerKind: "manual",
		})
		if err != nil {
			t.Fatal(err)
		}
		run, _ := s.store.GetReviewRun(ctx, id)
		run.FinishedAt = &now
		if err := s.store.UpdateReviewRun(ctx, run); err != nil {
			t.Fatal(err)
		}
	}
	oid, _ := s.store.CreateReviewRun(ctx, store.ReviewRun{
		RepoID: repoID, PRNumber: 299, Status: "failed", TriggerKind: "manual",
	})
	runOld, _ := s.store.GetReviewRun(ctx, oid)
	runOld.FinishedAt = &old
	_ = s.store.UpdateReviewRun(ctx, runOld)

	since := reviewRunWindowStart()
	dash, err := s.store.CountReviewRunsByStatusSince(ctx, "failed", since)
	if err != nil {
		t.Fatal(err)
	}
	list, err := s.store.CountReviewRunsFiltered(ctx, runsListStoreOpts(runsListQuery{
		Status: "failed", Since: runsSince24h,
	}))
	if err != nil {
		t.Fatal(err)
	}
	if dash != 4 || list != dash {
		t.Fatalf("dashboard=%d list=%d", dash, list)
	}

	req := httptest.NewRequest(http.MethodGet, failedRuns24hPath, nil)
	req.SetBasicAuth("admin", "admin")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	wantTotal := fmt.Sprintf("全%d件", dash)
	if !strings.Contains(body, wantTotal) {
		t.Fatalf("list missing %q", wantTotal)
	}
	if strings.Contains(body, "レビュー実行はまだありません") {
		t.Fatalf("empty state with %d matches", dash)
	}

	reqDash := httptest.NewRequest(http.MethodGet, "/", nil)
	reqDash.SetBasicAuth("admin", "admin")
	recDash := httptest.NewRecorder()
	s.Handler().ServeHTTP(recDash, reqDash)
	dashBody := recDash.Body.String()
	if !strings.Contains(dashBody, fmt.Sprintf(`>%d<`, dash)) {
		t.Fatalf("dashboard KPI should show %d", dash)
	}
}

func TestRunsNavHref_failedBadge(t *testing.T) {
	if runsNavHref(0) != "/runs" {
		t.Fatal()
	}
	if runsNavHref(2) != failedRuns24hPath {
		t.Fatal()
	}
}

func TestPage_flashUsesNotificationBanner(t *testing.T) {
	s, _ := testServerWithRepo(t)
	req := httptest.NewRequest(http.MethodGet, "/repos?flash=created", nil)
	req.SetBasicAuth("admin", "admin")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if !strings.Contains(body, "dads-notification-banner") || !strings.Contains(body, `data-type="success"`) {
		t.Fatalf("banner: %s", body)
	}
}

func TestDashboard_failedBanner_limitedWithViewAll(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		if _, err := s.store.CreateReviewRun(ctx, store.ReviewRun{
			RepoID: repoID, PRNumber: 10 + i, Status: "failed", TriggerKind: "manual",
		}); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.SetBasicAuth("admin", "admin")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if strings.Count(body, `class="dashboard-failed-item"`) != 3 {
		t.Fatalf("expected 3 banner items, body snippet: %s", body[:min(2000, len(body))])
	}
	if !strings.Contains(body, "失敗したレビューをすべて見る（5件）") || !strings.Contains(body, "status=failed") || !strings.Contains(body, "since=24h") {
		t.Fatalf("missing view-all link with count")
	}
}

func TestDashboard_failedKpiLinksFilteredRuns(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	ctx := context.Background()
	_, _ = s.store.CreateReviewRun(ctx, store.ReviewRun{RepoID: repoID, PRNumber: 1, Status: "failed", TriggerKind: "manual"})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.SetBasicAuth("admin", "admin")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if strings.Count(body, "status=failed") < 2 || strings.Count(body, "since=24h") < 2 {
		t.Fatalf("expected nav + kpi links to failed 24h filter in %q", body[:min(800, len(body))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestRepoDeleteSubmit_solidDanger(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	req := httptest.NewRequest(http.MethodGet, "/repos/"+strconv.FormatInt(repoID, 10)+"/edit", nil)
	req.SetBasicAuth("admin", "admin")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `id="repo-delete-submit"`) || !strings.Contains(rec.Body.String(), `data-type="solid-fill"`) {
		t.Fatalf("expected solid delete submit")
	}
}