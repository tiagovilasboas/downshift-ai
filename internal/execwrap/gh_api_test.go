// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// ghAPIPayload is a REST payload as `gh api` prints it to a pipe: minified,
// with no final newline, half of it hypermedia links.
func ghAPIPayload() []byte {
	var b strings.Builder
	b.WriteString(`{"id":321,"node_id":"PR_kwDOAAAB","number":321,"state":"closed","title":"Fold the asset table",`)
	for _, k := range []string{"commits", "review_comments", "review_comment", "comments", "statuses", "issue"} {
		b.WriteString(`"` + k + `_url":"https://api.github.com/repos/example-org/shop-web/pulls/321/` + k + `",`)
	}
	b.WriteString(`"user":{"login":"octo","id":7,"node_id":"U_kgAB","gravatar_id":"","followers_url":"https://api.github.com/users/octo/followers","site_admin":false},`)
	b.WriteString(`"_links":{"self":{"href":"https://api.github.com/repos/example-org/shop-web/pulls/321"}},"additions":298,"deletions":2}`)
	return []byte(b.String())
}

func TestGhAPIPlainReadIsPruned(t *testing.T) {
	argv := []string{"gh", "api", "repos/example-org/shop-web/pulls/321"}
	family := FamilyOf(argv)
	if family != FamilyGhApi {
		t.Fatalf("family = %s", family)
	}
	out, reason, detail := compactSafely(argv, ghAPIPayload(), family, 0)
	if out == nil {
		t.Fatalf("not compacted: %s %s", reason, detail)
	}
	s := string(out)
	for _, gone := range []string{"node_id", "_links", "commits_url", "followers_url", "gravatar_id"} {
		if strings.Contains(s, gone) {
			t.Errorf("%s kept:\n%s", gone, s)
		}
	}
	for _, kept := range []string{`"number": 321`, `"title": "Fold the asset table"`, `"login": "octo"`, `"additions": 298`} {
		if !strings.Contains(s, kept) {
			t.Errorf("%s lost:\n%s", kept, s)
		}
	}
}

func TestGhAPIPlanNeedsAPlainRead(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want compressor.Format
	}{
		{[]string{"repos/o/r/pulls/1"}, compressor.FormatJSONPrune},
		{[]string{"-H", "Accept: application/vnd.github+json", "repos/o/r"}, compressor.FormatJSONPrune},
		{[]string{"--method", "GET", "repos/o/r", "--hostname=github.example.com"}, compressor.FormatJSONPrune},
		{[]string{"repos/o/r", "--jq", ".title"}, compressor.FormatUnknown},
		{[]string{"repos/o/r", "-q", ".title"}, compressor.FormatUnknown},
		{[]string{"repos/o/r", "--paginate"}, compressor.FormatUnknown},
		{[]string{"repos/o/r", "-i"}, compressor.FormatUnknown},
		{[]string{"-X", "POST", "repos/o/r/issues", "-f", "title=x"}, compressor.FormatUnknown},
		{[]string{"repos/o/r/issues", "-f", "title=x"}, compressor.FormatUnknown},
		{[]string{"graphql", "-F", "q=x"}, compressor.FormatUnknown},
		{[]string{"-H"}, compressor.FormatUnknown},
		{[]string{}, compressor.FormatUnknown},
	} {
		argv := append([]string{"gh", "api"}, tc.args...)
		if got, _ := commandPlan(FamilyGhApi, argv); got != tc.want {
			t.Errorf("%v: format = %s, want %s", tc.args, got, tc.want)
		}
	}
}
