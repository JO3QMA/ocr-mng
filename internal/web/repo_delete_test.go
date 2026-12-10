package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/store"
)

func testServerWithRepo(t *testing.T) (*Server, int64) {
	t.Helper()
	st, err := store.Open(t.TempDir()+"/rm.db", []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	hostID, err := st.CreateGitHost(ctx, store.GitHost{
		Name: "gh", Kind: "github",
		APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com",
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	repoID, err := st.CreateRepo(ctx, store.Repo{
		GitHostID: hostID, Owner: "acme", Name: "app",
		DefaultBranch: "main", TriggerLabel: "review", CommentMode: "inline", Enabled: true,
	}, "pat")
	if err != nil {
		t.Fatal(err)
	}
	dataDir := t.TempDir()
	return &Server{adminUser: "admin", adminPass: "admin", store: st, dataDir: dataDir}, repoID
}

func TestRepoDelete_requiresAuth(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	req := httptest.NewRequest(http.MethodPost, "/repos/"+strconv.FormatInt(repoID, 10)+"/delete", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestRepoDelete_confirmAndSuccess(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	form := url.Values{"confirm_name": {"acme/app"}}
	req := httptest.NewRequest(http.MethodPost, "/repos/"+strconv.FormatInt(repoID, 10)+"/delete", strings.NewReader(form.Encode()))
	req.SetBasicAuth("admin", "admin")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "deleted_repo=acme%2Fapp") && !strings.Contains(loc, "deleted_repo=acme/app") {
		t.Fatalf("location=%q", loc)
	}
	repos, _ := s.store.ListRepos(context.Background())
	if len(repos) != 0 {
		t.Fatalf("repos: %+v", repos)
	}
}

func TestRepoDelete_refuseActive(t *testing.T) {
	s, repoID := testServerWithRepo(t)
	ctx := context.Background()
	if _, err := s.store.CreateReviewRun(ctx, store.ReviewRun{
		RepoID: repoID, PRNumber: 1, HeadSHA: "a", BaseRef: "main",
		Status: "pending", TriggerKind: "manual",
	}); err != nil {
		t.Fatal(err)
	}
	form := url.Values{"confirm_name": {"acme/app"}}
	req := httptest.NewRequest(http.MethodPost, "/repos/"+strconv.FormatInt(repoID, 10)+"/delete", strings.NewReader(form.Encode()))
	req.SetBasicAuth("admin", "admin")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "レビューが実行中") && !strings.Contains(rec.Body.String(), "cannot delete") {
		t.Fatalf("body should show active error: %s", rec.Body.String())
	}
}