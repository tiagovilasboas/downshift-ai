// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextopt

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestMissing(t *testing.T) {
	recs := []Recommendation{{Name: "A", Binary: "a"}, {Name: "B", Binary: "b", Alternatives: []string{"c"}}}
	found := func(have ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			for _, h := range have {
				if h == name {
					return "/bin/" + name, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	cases := []struct {
		name     string
		lookPath func(string) (string, error)
		want     []string
	}{
		{"nil lookPath prints nothing", nil, nil},
		{"none installed", found(), []string{"A", "B"}},
		{"one installed", found("a"), []string{"B"}},
		{"all installed", found("a", "b"), nil},
		{"alternative installed", found("c"), []string{"A"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, r := range Missing(recs, tc.lookPath) {
				got = append(got, r.Name)
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestWriteRecommendations(t *testing.T) {
	var empty bytes.Buffer
	WriteRecommendations(&empty, nil)
	if empty.Len() != 0 {
		t.Fatalf("no recommendations must print nothing, got %q", empty.String())
	}
	var b bytes.Buffer
	WriteRecommendations(&b, []Recommendation{
		{Name: "Tool", Purpose: "saves", Install: "uv tool install tool", Enable: "tool wrap", Note: "beacon on", Project: "https://x"},
		{Name: "Bare", Purpose: "p", Install: "uv tool install bare", Project: "https://y"},
	})
	out := b.String()
	for _, want := range []string{"never installs", "install: uv tool install tool", "then:    tool wrap", "privacy: beacon on", "install: uv tool install bare"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Count(out, "privacy:") != 1 || strings.Count(out, "then:") != 1 {
		t.Errorf("empty Note/Enable must not print a line:\n%s", out)
	}
}
