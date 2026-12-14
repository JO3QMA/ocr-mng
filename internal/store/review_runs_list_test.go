package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/jo3qma/ocr-mng/internal/store"
)

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir()+"/rm.db", []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestListReviewRunsFiltered_statusRepoPage(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	hostID, err := st.CreateGitHost(ctx, store.GitHost{Name: "h", Kind: "github", APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com"}, "")
	if err != nil {
		t.Fatal(err)
	}
	repoA, err := st.CreateRepo(ctx, store.Repo{GitHostID: hostID, Owner: "a", Name: "one", DefaultBranch: "main", TriggerLabel: "review", CommentMode: "inline", Enabled: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	repoB, err := st.CreateRepo(ctx, store.Repo{GitHostID: hostID, Owner: "b", Name: "two", DefaultBranch: "main", TriggerLabel: "review", CommentMode: "inline", Enabled: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	mustRun := func(repoID int64, status string) {
		t.Helper()
		if _, err := st.CreateReviewRun(ctx, store.ReviewRun{RepoID: repoID, PRNumber: 1, Status: status, TriggerKind: "manual"}); err != nil {
			t.Fatal(err)
		}
	}
	mustRun(repoA, "success")
	mustRun(repoA, "failed")
	mustRun(repoB, "failed")
	mustRun(repoB, "running")

	total, err := st.CountReviewRunsFiltered(ctx, store.ReviewRunListOpts{Status: "failed"})
	if err != nil || total != 2 {
		t.Fatalf("failed count: %d err %v", total, err)
	}
	total, err = st.CountReviewRunsFiltered(ctx, store.ReviewRunListOpts{RepoID: repoA, Status: "failed"})
	if err != nil || total != 1 {
		t.Fatalf("repoA failed: %d err %v", total, err)
	}

	runs, err := st.ListReviewRunsFiltered(ctx, store.ReviewRunListOpts{Status: "failed"}, 1, 0)
	if err != nil || len(runs) != 1 {
		t.Fatalf("page1: %d err %v", len(runs), err)
	}
	runs2, err := st.ListReviewRunsFiltered(ctx, store.ReviewRunListOpts{Status: "failed"}, 1, 1)
	if err != nil || len(runs2) != 1 {
		t.Fatalf("page2: %d err %v", len(runs2), err)
	}
	if runs[0].ID == runs2[0].ID {
		t.Fatalf("expected different runs on pages")
	}
}

func TestListReviewRunsFiltered_sinceWindow(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	hostID, _ := st.CreateGitHost(ctx, store.GitHost{Name: "h", Kind: "github", APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com"}, "")
	repoID, _ := st.CreateRepo(ctx, store.Repo{GitHostID: hostID, Owner: "a", Name: "one", DefaultBranch: "main", TriggerLabel: "review", CommentMode: "inline", Enabled: true}, "")

	old := time.Now().Add(-48 * time.Hour).UTC()
	idOld, err := st.CreateReviewRun(ctx, store.ReviewRun{RepoID: repoID, PRNumber: 1, Status: "failed", TriggerKind: "manual"})
	if err != nil {
		t.Fatal(err)
	}
	runOld, _ := st.GetReviewRun(ctx, idOld)
	runOld.FinishedAt = &old
	_ = st.UpdateReviewRun(ctx, runOld)

	if _, err := st.CreateReviewRun(ctx, store.ReviewRun{RepoID: repoID, PRNumber: 2, Status: "failed", TriggerKind: "manual"}); err != nil {
		t.Fatal(err)
	}

	since := time.Now().Add(-24 * time.Hour).UTC()
	n, err := st.CountReviewRunsFiltered(ctx, store.ReviewRunListOpts{Status: "failed", Since: &since})
	if err != nil || n != 1 {
		t.Fatalf("since filter: want 1 got %d err %v", n, err)
	}
}

func TestListReviewRunsFiltered_since7dWindow(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	hostID, _ := st.CreateGitHost(ctx, store.GitHost{Name: "h", Kind: "github", APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com"}, "")
	repoID, _ := st.CreateRepo(ctx, store.Repo{GitHostID: hostID, Owner: "a", Name: "one", DefaultBranch: "main", TriggerLabel: "review", CommentMode: "inline", Enabled: true}, "")

	old := time.Now().Add(-8 * 24 * time.Hour).UTC()
	idOld, err := st.CreateReviewRun(ctx, store.ReviewRun{RepoID: repoID, PRNumber: 1, Status: "failed", TriggerKind: "manual"})
	if err != nil {
		t.Fatal(err)
	}
	runOld, _ := st.GetReviewRun(ctx, idOld)
	runOld.FinishedAt = &old
	_ = st.UpdateReviewRun(ctx, runOld)

	if _, err := st.CreateReviewRun(ctx, store.ReviewRun{RepoID: repoID, PRNumber: 2, Status: "failed", TriggerKind: "manual"}); err != nil {
		t.Fatal(err)
	}

	since := time.Now().Add(-7 * 24 * time.Hour).UTC()
	n, err := st.CountReviewRunsFiltered(ctx, store.ReviewRunListOpts{Status: "failed", Since: &since})
	if err != nil || n != 1 {
		t.Fatalf("7d since filter: want 1 got %d err %v", n, err)
	}
}