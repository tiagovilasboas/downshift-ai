// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// shapeCase is one command of a compound-shape table: want is the exact
// rewritten command of an accepted form; a refused form has no want and names
// the decision reason and the refusal stage.
type shapeCase struct {
	name, cmd   string
	want        string
	reason      string
	stage       string
	wantSegment string // a form a deny or ask rule must be matched against
	readOnly    bool
}

// w is the wrapper as the rewrite writes it for the test binary.
const w = "'/bin/ds' compact -- "

// checkShapes runs a table and verifies ReadOnly matches each row's expected
// read-only status (refused, mutating, and chain forms stay false).
func checkShapes(t *testing.T, cases []shapeCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Decide(c.cmd, "/bin/ds")
			if got := ReadOnly(c.cmd); got != c.readOnly {
				t.Errorf("ReadOnly(%q) = %v, want %v", c.cmd, got, c.readOnly)
			}
			if c.want == "" {
				if d.Rewrite || d.Reason != c.reason {
					t.Fatalf("Decide(%q) = rewrite %v %q (%s), want refused as %q", c.cmd, d.Rewrite, d.Command, d.Reason, c.reason)
				}
				if got := SkipRefusedStage(d, c.cmd); got != c.stage {
					t.Errorf("SkipRefusedStage(%q) = %q, want %q", c.cmd, got, c.stage)
				}
				return
			}
			if !d.Rewrite || d.Command != c.want {
				t.Fatalf("Decide(%q)\n got %q (%s)\nwant %q", c.cmd, d.Command, d.Reason, c.want)
			}
			if d.Reason != c.reason {
				t.Errorf("Decide(%q) reason = %q, want %q", c.cmd, d.Reason, c.reason)
			}
			if c.wantSegment != "" && c.wantSegment != d.Argv && !inList(d.Segments, c.wantSegment) {
				t.Errorf("Decide(%q) rule forms = %q + %q, want %q among them", c.cmd, d.Argv, d.Segments, c.wantSegment)
			}
		})
	}
}
