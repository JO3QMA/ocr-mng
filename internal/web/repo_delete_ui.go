package web

// RepoDeleteSubmitEnabled mirrors the repo delete dialog script: submit stays disabled until typed matches Owner/Name exactly.
func RepoDeleteSubmitEnabled(expected, typed string) bool {
	return typed == expected
}