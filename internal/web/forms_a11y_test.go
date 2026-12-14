package web

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/store"
	"github.com/jo3qma/ocr-mng/internal/web/i18n"
)

var (
	reFormOpen   = regexp.MustCompile(`(?is)<form\b[^>]*>`)
	reFormClose  = regexp.MustCompile(`(?is)</form>`)
	reFieldTag   = regexp.MustCompile(`(?is)<(input|select|textarea)\b[^>]*>`)
	reAttrID     = regexp.MustCompile(`\bid="([^"]+)"`)
	reAttrName   = regexp.MustCompile(`\bname="([^"]+)"`)
	reAttrType   = regexp.MustCompile(`\btype="([^"]+)"`)
	reAttrDesc   = regexp.MustCompile(`\baria-describedby="([^"]+)"`)
	reLabelFor    = regexp.MustCompile(`(?is)<label\b[^>]*\bfor="([^"]+)"`)
	reElementID   = regexp.MustCompile(`\bid="([^"]+)"`)
	reTemplateBlk = regexp.MustCompile(`(?is)<template\b[^>]*>.*?</template>`)
)

func TestFormFieldsHaveLabels(t *testing.T) {
	l := i18n.New("ja")
	host := store.GitHost{Name: "gh", Kind: "github", APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com"}
	repoView := store.RepoView{Repo: store.Repo{GitHostID: 1, Owner: "acme", Name: "app", TriggerLabel: "review", DefaultBranch: "main", CommentMode: "inline", Enabled: true}}
	provider := store.LLMProvider{Name: "p", ProviderKey: "openai", Kind: "builtin"}
	widget := buildLLMRotationWidget(l, "llm_pairs", false, nil, nil)
	settingsWidget := buildLLMRotationWidget(l, "default_llm_pairs", true, []llmPairOption{
		{Value: "1:2", Label: "A / m1"},
	}, []store.LLMPair{{ProviderID: 1, ModelID: 2}})

	cases := []struct {
		name     string
		tmpl     string
		data     any
		formHint string
	}{
		{
			name: "host_form", tmpl: "host_form",
			data: struct {
				page
				FormTitle string
				Action    string
				Host      store.GitHost
				HostPATRequired bool
				ErrMsg          string
				ShowClearPAT    bool
				Breadcrumbs     []breadcrumbItem
			}{page: testPage(), FormTitle: "Host", Action: "/hosts", Host: host, Breadcrumbs: nil},
			formHint: `action="/hosts"`,
		},
		{
			name: "repo_form", tmpl: "repo_form",
			data: struct {
				page
				FormTitle    string
				Action       string
				Repo         store.RepoView
				RepoURL      string
				Hosts        []store.GitHost
				LLMRotation  llmRotationWidget
				PollInterval      string
				ErrMsg            string
				ShowClearPAT      bool
				ShowDeleteZone    bool
				RepoConfirmName   string
				DeleteBlocked     bool
				DeleteBlockReason string
				OpenDeleteDialog  bool
				DeleteDialogErr   string
				MissingAutoToken  bool
				Breadcrumbs       []breadcrumbItem
			}{page: testPage(), FormTitle: "Repo", Action: "/repos", Repo: repoView, RepoURL: "https://github.com/acme/app", Hosts: []store.GitHost{host}, LLMRotation: widget, Breadcrumbs: nil},
			formHint: `action="/repos"`,
		},
		{
			name: "settings", tmpl: "settings",
			data: struct {
				page
				Settings    store.GlobalSettings
				LLMRotation llmRotationWidget
			}{page: testPage(), Settings: store.GlobalSettings{PollIntervalSeconds: 60, MinPollIntervalSeconds: 30, MaxConcurrentReviews: 1, ReviewRunRetentionDays: 7, UILanguage: "ja"}, LLMRotation: settingsWidget},
			formHint: `action="/settings"`,
		},
		{
			name: "llm_provider_form", tmpl: "llm_provider_form",
			data: llmProviderFormView{
				page:                   testPage(),
				Provider:               provider,
				FormTitle:              "LLM",
				Action:                 "/llm-providers",
				TestAction:             "/llm-providers/test",
				BuiltinPresets:         nil,
				BuiltinProviderDocsURL: "https://example.com",
				APIBaseURLRequired:     false,
				APIKeyRequired:         false,
			},
			formHint: `id="llm-provider-form"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			render(rec, tc.tmpl, tc.data)
			if rec.Code != 200 {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			assertFormAccessibility(t, rec.Body.String(), tc.formHint)
		})
	}
}

func assertFormAccessibility(t *testing.T, body, formHint string) {
	t.Helper()
	labelsFor := map[string]bool{}
	for _, m := range reLabelFor.FindAllStringSubmatch(body, -1) {
		labelsFor[m[1]] = true
	}
	idsInDoc := map[string]bool{}
	for _, m := range reElementID.FindAllStringSubmatch(body, -1) {
		idsInDoc[m[1]] = true
	}

	for _, formHTML := range extractForms(t, body, formHint) {
		formHTML = reTemplateBlk.ReplaceAllString(formHTML, "")
		for _, tag := range reFieldTag.FindAllString(formHTML, -1) {
			kind := reFieldTag.FindStringSubmatch(tag)[1]
			if kind == "input" {
				if tm := reAttrType.FindStringSubmatch(tag); len(tm) == 2 && tm[1] == "hidden" {
					continue
				}
			}
			idm := reAttrID.FindStringSubmatch(tag)
			if len(idm) != 2 {
				name := ""
				if nm := reAttrName.FindStringSubmatch(tag); len(nm) == 2 {
					name = nm[1]
				}
				t.Fatalf("field missing id: %s name=%q", kind, name)
			}
			id := idm[1]
			if !labelsFor[id] {
				t.Fatalf("no label[for=%q]", id)
			}
			if dm := reAttrDesc.FindStringSubmatch(tag); len(dm) == 2 && !idsInDoc[dm[1]] {
				t.Fatalf("aria-describedby=%q not found for id=%q", dm[1], id)
			}
		}
	}
}

func extractForms(t *testing.T, body, hint string) []string {
	t.Helper()
	var forms []string
	rest := body
	for {
		loc := reFormOpen.FindStringIndex(rest)
		if loc == nil {
			break
		}
		openTag := rest[loc[0]:loc[1]]
		after := rest[loc[1]:]
		end := reFormClose.FindStringIndex(after)
		if end == nil {
			break
		}
		inner := after[:end[0]]
		formHTML := openTag + inner
		if hint == "" || strings.Contains(formHTML, hint) {
			forms = append(forms, formHTML)
		}
		rest = after[end[1]:]
	}
	if len(forms) == 0 {
		t.Helper()
		t.Fatalf("no matching form for hint %q", hint)
	}
	return forms
}