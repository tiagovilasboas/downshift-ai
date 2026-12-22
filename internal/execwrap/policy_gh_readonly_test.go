// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestGhApiReadOnly(t *testing.T) {
	cases := []struct {
		cmd  string
		want bool
	}{
		// Allowed GET requests (strict allowlist)
		{"gh api repos/o/r", true},
		{"gh api /repos/o/r", true},
		{"gh api repos/o/r/pulls --jq .number", true},
		{"gh api repos/o/r/pulls --jq '.[].number'", true},
		{"gh api repos/o/r/pulls --jq=.number", true},
		{"gh api -X GET repos/o/r", true},
		{"gh api --method=get repos/o/r", true},
		{"gh api -XGET repos/o/r", true},
		{"gh api -X=GET repos/o/r", true},
		{"gh api --paginate --slurp repos/o/r/issues", true},
		{"gh api -i --silent repos/o/r", true},
		{"gh api --preview corsair repos/o/r", true},
		// Refused write, unsafe, unknown, graphql, URL, cache, header, or bad-endpoint requests
		{"gh api -X POST repos/o/r/issues", false},
		{"gh api -X DELETE repos/o/r/issues/1", false},
		{"gh api --method PUT repos/o/r", false},
		{"gh api --method=PATCH repos/o/r", false},
		{"gh api -XPOST repos/o/r", false},
		{"gh api -f title=x repos/o/r/issues", false},
		{"gh api -F body=@f repos/o/r/issues", false},
		{"gh api --field k=v repos/o/r", false},
		{"gh api --raw-field k=v repos/o/r", false},
		{"gh api --input f.json repos/o/r", false},
		{"gh api -if title=x repos/o/r", false},
		{"gh api -iXPOST repos/o/r", false},
		{"gh api --unknown-flag repos/o/r", false},
		{"gh api --cache 1h repos/o/r", false},
		{"gh api -H 'X-HTTP-Method-Override: POST' repos/o/r", false},
		{"gh api -H Accept:application/vnd.github+json repos/o/r", false},
		{"gh api --hostname evil.example repos/o/r", false},
		{"gh api graphql", false},
		{"gh api /graphql", false},
		{"gh api graphql/foo", false},
		{"gh api graphql#foo", false},
		{"gh api ./graphql", false},
		{"gh api repos/../graphql", false},
		{"gh api %67raphql", false},
		{"gh api %2567raphql", false},
		{"gh api https://api.github.com/graphql", false},
		{"gh api https://api.github.com/repos/o/r", false},
		{"gh api //api.github.com/repos/o/r", false},
		{"gh api repos/o/r extra", false},
		{"gh api -- -X POST", false},
		{"gh api", false},
		{"gh api --jq .", false},
		{"gh api -q", false},
		{"gh api --web repos/o/r", false},
		{"gh api -w repos/o/r", false},
	}
	for _, tc := range cases {
		if got := ReadOnly(tc.cmd); got != tc.want {
			t.Errorf("ReadOnly(%q) = %v, want %v", tc.cmd, got, tc.want)
		}
	}
}
