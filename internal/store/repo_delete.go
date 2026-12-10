package store

import (
	"context"
	"database/sql"
	"errors"
)

// ErrRepoHasActiveReviewRuns is returned when pending or running Review Runs block deletion.
var ErrRepoHasActiveReviewRuns = errors.New("repo has active review runs")

// RepoDeleteFileSpec lists on-disk artifacts to remove after DB deletion.
type RepoDeleteFileSpec struct {
	RepoID   int64
	RunIDs   []int64
	OCRPaths []string
}

// HasActiveReviewRunForRepo reports any pending or running Review Run for the repo.
func (s *Store) HasActiveReviewRunForRepo(ctx context.Context, repoID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM review_runs
		WHERE repo_id=? AND status IN ('pending', 'running')`, repoID).Scan(&n)
	return n > 0, err
}

// DeleteRegisteredRepo removes the Registered Repo row and cascaded children in one transaction.
// It refuses when active Review Runs exist. File cleanup is the caller's responsibility (see RepoDeleteFileSpec).
func (s *Store) DeleteRegisteredRepo(ctx context.Context, repoID int64) (owner, name string, files RepoDeleteFileSpec, err error) {
	row := s.db.QueryRowContext(ctx, `SELECT owner, name FROM repos WHERE id=?`, repoID)
	if err := row.Scan(&owner, &name); err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}
	files.RepoID = repoID

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ocr_output_path FROM review_runs WHERE repo_id=?`, repoID)
	if err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}
	for rows.Next() {
		var id int64
		var ocr sql.NullString
		if err := rows.Scan(&id, &ocr); err != nil {
			_ = rows.Close()
			return "", "", RepoDeleteFileSpec{}, err
		}
		files.RunIDs = append(files.RunIDs, id)
		if ocr.Valid && ocr.String != "" {
			files.OCRPaths = append(files.OCRPaths, ocr.String)
		}
	}
	if err := rows.Close(); err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}
	if err := rows.Err(); err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var active int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM review_runs
		WHERE repo_id=? AND status IN ('pending', 'running')`, repoID).Scan(&active); err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}
	if active > 0 {
		return "", "", RepoDeleteFileSpec{}, ErrRepoHasActiveReviewRuns
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM repos WHERE id=?`, repoID)
	if err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}
	if n == 0 {
		return "", "", RepoDeleteFileSpec{}, sql.ErrNoRows
	}
	if err := tx.Commit(); err != nil {
		return "", "", RepoDeleteFileSpec{}, err
	}
	return owner, name, files, nil
}

// RepoDisplayName is Owner/Name for confirmation UI.
func RepoDisplayName(owner, name string) string {
	return owner + "/" + name
}

// ConfirmNameMatches checks Administrator type-to-confirm input.
func ConfirmNameMatches(owner, name, typed string) bool {
	return typed == RepoDisplayName(owner, name)
}
