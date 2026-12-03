# Registered Repo の登録削除（Unregister）

Administrator が WebUI から Registered Repo を Review Manager 上だけ削除する。GitHub / Gitea 上のリモートリポジトリやコメントは触らない。Registered Git Host は削除しない。

## 決定

- DB は `DELETE FROM repos` を 1 トランザクションで行う。`pr_snapshots` と `review_runs` は既存 FK の `ON DELETE CASCADE` に任せる（Registered Repo 行に含まれる Repo PAT・Repo OCR Overrides 等も同時に消える）。
- 当該 Repo に `pending` または `running` の Review Run が 1 件でもあれば削除を拒否する（新規キュー投入も既存の重複防止でブロックされる）。
- DB コミット後に `RM_DATA_DIR` 配下のみを清掃する: Repo Mirror（`mirrors/<repo_id>`）、当該 Repo の Worktree（`worktrees/<repo_id>-*`）、関連 Review Run の OCR 出力 JSON（収集済みパス）、`ocr-home/run-<id>`。パスは内部 ID から組み立て、`filepath.Rel` でデータディレクトリ外への到達を拒否する。
- ファイル清掃の失敗はログと WebUI に示すが、DB の削除はロールバックしない。

## Considered Options

- Review Run を強制 `failed` にして削除を続行
- リモートリポジトリの削除や PR コメント削除
- DB 削除前にファイル削除（失敗時に DB が半端になる）

## Consequences

- 実行中レビューがある間は登録削除できない。完了後に再試行が必要。
- 清掃失敗時は Orphan なディレクトリが残り得る。起動時の prune や手動削除で回収する。