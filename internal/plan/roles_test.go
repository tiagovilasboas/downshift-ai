// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"strings"
	"testing"
)

func rolePart(id, agent, role string, deps ...string) Part {
	p := part(id, agent, 2, deps...)
	p.Role = role
	return p
}

func TestRoleTier(t *testing.T) {
	cases := []struct {
		agent, role, want string
	}{
		{"researcher", "", "small"},
		{"architect", "", "frontier"},
		{"researcher", RolePlanner, "frontier"},
		{"coder", RoleVerifier, "frontier"},
		{"researcher", RoleExecutor, "small"},
		{"coder", RoleExecutor, "mid"},
		{"architect", RoleExecutor, "mid"},
	}
	for _, c := range cases {
		t.Run(c.agent+"/"+c.role, func(t *testing.T) {
			p, errs := Build(Input{Parts: []Part{rolePart("a", c.agent, c.role)}}, Gateway{}, Workers{}, shippedIDs)
			if len(errs) > 0 {
				t.Fatal(errs)
			}
			step := p.Next[0]
			if p.Parts[0].Tier != c.want || step.Tier != c.want || step.Role != c.role {
				t.Errorf("part tier %q, step %+v, want %q", p.Parts[0].Tier, step, c.want)
			}
			if got := strings.HasPrefix(step.Prompt, "[tier=small] "); got != (c.want == TierSmall) {
				t.Errorf("small hint = %v in %q", got, step.Prompt)
			}
			md := p.Markdown()
			frontierRole := c.role == RolePlanner || c.role == RoleVerifier
			if strings.Contains(md, "name a frontier model") != frontierRole {
				t.Errorf("frontier note wrong for role %q:\n%s", c.role, md)
			}
			if strings.Contains(md, c.agent+" (") != (c.role != "") {
				t.Errorf("agent cell wrong for role %q:\n%s", c.role, md)
			}
		})
	}
	_, errs := Build(Input{Parts: []Part{rolePart("a", "coder", "boss")}}, Gateway{}, Workers{}, shippedIDs)
	if !strings.Contains(strings.Join(errs, "\n"), `unknown role "boss"`) {
		t.Errorf("errs = %v", errs)
	}
}

func TestVerifierCoverage(t *testing.T) {
	ex := func(ids ...string) []Part {
		var out []Part
		for _, id := range ids {
			out = append(out, rolePart(id, "coder", RoleExecutor))
		}
		return out
	}
	ver := func(id string, deps ...string) Part { return rolePart(id, "reviewer", RoleVerifier, deps...) }
	cases := []struct {
		name  string
		parts []Part
		want  []string
	}{
		{"no roles", []Part{part("a", "coder", 1), part("b", "coder", 1)}, nil},
		{"one executor", ex("a"), nil},
		{"two uncovered", ex("a", "b"), []string{"depends_on a, b"}},
		{"covered", append(ex("a", "b"), ver("v", "a", "b")), nil},
		{"partly covered", append(ex("a", "b", "c"), ver("v", "a", "b")), []string{"depends_on c"}},
		{"too many for one", append(ex("a", "b", "c", "d", "e"), ver("v", "a", "b", "c", "d", "e")),
			[]string{"depends_on a, b, c, d, e"}},
		{"two for five", append(ex("a", "b", "c", "d", "e"), ver("v", "a", "b", "c"), ver("w", "d", "e")), nil},
		{"reviewer without role", append(ex("a", "b"), part("r", "reviewer", 1, "a", "b")), []string{"depends_on a, b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, errs := Build(Input{Parts: c.parts}, Gateway{}, Workers{}, shippedIDs)
			if len(errs) > 0 {
				t.Fatal(errs)
			}
			if len(p.Parts) != len(c.parts) || len(p.Warnings) != len(c.want) {
				t.Fatalf("parts %d, warnings %v, want %v", len(p.Parts), p.Warnings, c.want)
			}
			for i, w := range c.want {
				if !strings.HasSuffix(p.Warnings[i], w) {
					t.Errorf("warning %q lacks %q", p.Warnings[i], w)
				}
			}
		})
	}
}
