// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"bytes"
	"strings"
	"testing"
)

func same(harness, path string) Plan {
	return Plan{Target: Target{Name: harness}, Path: path, Existed: true, Before: []byte("x\n"), After: []byte("x\n")}
}

// Files already up to date print as one line per harness; a file with a note
// keeps its own line, so the note says which file it is about.
func TestApplyPlans_GroupsUnchangedFiles(t *testing.T) {
	noted := same("codex", "/h/noted")
	noted.Notes = []string{"kept your model"}
	var out, errw bytes.Buffer
	failed, _ := ApplyPlans(Options{Home: "/h", Out: &out, Err: &errw, DryRun: true},
		[]Plan{same("codex", "/h/a"), same("claude-code", "/h/only"), same("codex", "/h/b"), noted})
	if failed {
		t.Fatal(errw.String())
	}
	got := out.String()
	for _, want := range []string{"codex: 2 files already up to date\n", "claude-code: ~/only already up to date\n", "codex: ~/noted already up to date\n  note: kept your model\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
}

// With --yes nobody reviews a diff, so the run names what it writes and prints
// no content; a dry run still prints all of it.
func TestApplyPlans_YesNamesFilesWithoutDiff(t *testing.T) {
	home := t.TempDir()
	plans := []Plan{
		{Target: Target{Name: "codex"}, Path: home + "/a.txt", After: []byte("CONTENT\n")},
		{Target: Target{Name: "codex"}, Path: home + "/b.txt", After: []byte("CONTENT\n")},
		{Target: Target{Name: "kiro"}, Path: home + "/c.txt", After: []byte("CONTENT\n")},
	}
	run := func(o Options) string {
		var out, errw bytes.Buffer
		o.Home, o.Out, o.Err = home, &out, &errw
		if failed, _ := ApplyPlans(o, plans); failed {
			t.Fatal(errw.String())
		}
		return out.String()
	}
	if got := run(Options{Yes: true, DryRun: true}); strings.Count(got, "+CONTENT") != 3 {
		t.Errorf("a dry run must print every diff:\n%s", got)
	}
	got := run(Options{Yes: true})
	if strings.Contains(got, "CONTENT") || !strings.Contains(got, "codex: 2 new files written.\n") || !strings.Contains(got, "kiro: ~/c.txt written (new file).\n") {
		t.Errorf("want the files named and no content:\n%s", got)
	}
}

// Updated files are named under their count, so a run with --yes still says
// what it changed; a long list is cut with the rest counted.
func TestFileTally_ListsUpdatedFiles(t *testing.T) {
	var out strings.Builder
	tally := fileTally{one: "%s: %s\n", many: "%s: %d files updated.\n", list: true}
	for i := range maxListed + 2 {
		tally.add("codex", "~/f"+string(rune('a'+i)))
	}
	tally.print(&out)
	if got := out.String(); !strings.Contains(got, "codex: 8 files updated.\n  ~/fa\n") || !strings.Contains(got, "  ~/ff\n  and 2 more\n") {
		t.Errorf("got:\n%s", got)
	}
}
