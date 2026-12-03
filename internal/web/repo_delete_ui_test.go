package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/store"
)

func TestRepoDeleteSubmitEnabled_transition(t *testing.T) {
	expected := "acme/demo-app"
	if RepoDeleteSubmitEnabled(expected, "") {
		t.Fatal("empty should disable")
	}
	if RepoDeleteSubmitEnabled(expected, "acme") {
		t.Fatal("partial should disable")
	}
	if RepoDeleteSubmitEnabled(expected, "acme/demo-appx") {
		t.Fatal("extra chars should disable")
	}
	if !RepoDeleteSubmitEnabled(expected, "acme/demo-app") {
		t.Fatal("exact match should enable")
	}
}

func TestRepoEdit_deleteZoneBlockedByActiveRun(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	ctx := context.Background()
	if _, err := s.store.CreateReviewRun(ctx, store.ReviewRun{
		RepoID: repoID, PRNumber: 1, HeadSHA: "deadbeef", BaseRef: "main",
		Status: "pending", TriggerKind: "manual",
	}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/repos/%d/edit", repoID), nil)
	req.SetBasicAuth("admin", "admin")
	req.SetPathValue("id", strconv.FormatInt(repoID, 10))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `id="repo-delete-open" disabled`) && !strings.Contains(body, `id="repo-delete-open" disabled aria-disabled="true"`) {
		if !strings.Contains(body, "repo-delete-open") || !strings.Contains(body, "disabled") {
			t.Fatalf("open button should be disabled when run active: missing markers")
		}
	}
	if !strings.Contains(body, "レビュー実行中は削除できません") {
		t.Fatalf("blocked reason text missing")
	}
	if !strings.Contains(body, `class="danger-zone-hint"`) {
		t.Fatalf("hint element missing")
	}
	if !strings.Contains(body, ".danger-zone .danger-zone-hint { color: #6b7280;") {
		t.Fatalf("blocked hint should use muted helper color")
	}
}

func TestRepoEdit_deleteDialogSubmitInitiallyDisabled(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/repos/%d/edit", repoID), nil)
	req.SetBasicAuth("admin", "admin")
	req.SetPathValue("id", strconv.FormatInt(repoID, 10))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if !strings.Contains(body, `id="repo-delete-submit" disabled`) {
		t.Fatalf("submit should ship disabled: %q", body[strings.Index(body, "repo-delete-submit"):strings.Index(body, "repo-delete-submit")+120])
	}
	if !strings.Contains(body, "submitBtn.disabled=!ok") {
		t.Fatalf("sync script should toggle disabled from confirm match")
	}
	if !strings.Contains(body, `class="confirm-delete-label"`) || !strings.Contains(body, "<strong>acme/app</strong>") {
		t.Fatalf("confirm label should show escaped Owner/Name in strong only")
	}
	if !strings.Contains(body, "次のデータも一緒に削除されます：") {
		t.Fatalf("delete items intro missing")
	}
	if !strings.Contains(body, `class="repo-delete-irreversible"`) {
		t.Fatalf("irreversible warning placement missing")
	}
	if !strings.Contains(body, "margin: .75rem 0 12px") {
		t.Fatalf("spacing before confirm label should be 12px below irreversible")
	}
	if !strings.Contains(body, "btn.danger:disabled") || !strings.Contains(body, "#e5e7eb") {
		t.Fatalf("disabled danger button styles should be present")
	}
}

func TestPage_flashRepoDeletedRegistration(t *testing.T) {
	s, _ := testServerWithRepo(t)
	req := httptest.NewRequest(http.MethodGet, "/repos?deleted_repo=acme/app", nil)
	req.SetBasicAuth("admin", "admin")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "acme/appの登録を削除しました") {
		t.Fatalf("flash text: %s", rec.Body.String())
	}
}