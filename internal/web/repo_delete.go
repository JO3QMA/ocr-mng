package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"github.com/jo3qma/ocr-mng/internal/gitwork"
	"github.com/jo3qma/ocr-mng/internal/store"
)

func (s *Server) repoDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	rv, err := s.store.GetRepo(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	display := store.RepoDisplayName(rv.Owner, rv.Name)
	typed := r.FormValue("confirm_name")
	if !store.ConfirmNameMatches(rv.Owner, rv.Name, typed) {
		s.renderRepoEditWithDelete(w, r, id, rv, "", s.page(r, "page.edit_repo").L.T("repo.delete_error_confirm"))
		return
	}
	owner, name, files, err := s.store.DeleteRegisteredRepo(ctx, id)
	if errors.Is(err, store.ErrRepoHasActiveReviewRuns) {
		s.renderRepoEditWithDelete(w, r, id, rv, "", s.page(r, "page.edit_repo").L.T("repo.delete_error_active"))
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	cleanupErr := gitwork.CleanupRegisteredRepoData(s.dataDir, gitwork.RepoFileCleanup{
		RepoID: files.RepoID, RunIDs: files.RunIDs, OCRPaths: files.OCRPaths,
	})
	if cleanupErr != nil {
		slog.Error("repo delete filesystem cleanup", "repo_id", id, "display", display, "err", cleanupErr)
		q := url.Values{}
		q.Set("deleted_repo", owner+"/"+name)
		q.Set("flash", "repo_deleted_cleanup_warn")
		http.Redirect(w, r, "/repos?"+q.Encode(), http.StatusSeeOther)
		return
	}
	q := url.Values{}
	q.Set("deleted_repo", owner+"/"+name)
	http.Redirect(w, r, "/repos?"+q.Encode(), http.StatusSeeOther)
}

func (s *Server) renderRepoEditWithDelete(w http.ResponseWriter, r *http.Request, id int64, rv store.RepoView, errMsg, deleteDialogErr string) {
	hosts, err := s.store.ListGitHosts(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	repoURL := ""
	for _, h := range hosts {
		if h.ID == rv.GitHostID {
			repoURL = FormatRepoURL(h.WebBaseURL, rv.Owner, rv.Name)
			break
		}
	}
	s.renderRepoFormEx(w, r, rv, hosts, errMsg, repoURL, fmt.Sprintf("/repos/%d", id), "page.edit_repo", true,
		true, deleteDialogErr, "1")
}

func (s *Server) repoDeleteBlockedReason(ctx context.Context, repoID int64, loc interface{ T(string) string }) (blocked bool, reason string) {
	active, err := s.store.HasActiveReviewRunForRepo(ctx, repoID)
	if err != nil {
		return true, loc.T("repo.delete_error_active")
	}
	if active {
		return true, loc.T("repo.delete_blocked_active")
	}
	return false, ""
}