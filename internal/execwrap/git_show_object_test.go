// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestShowsObject(t *testing.T) {
	for _, c := range []struct {
		cmd  string
		want bool
	}{
		{"git show HEAD:README.md", true},
		{"git show origin/main:a/b.go", true},
		{"git show :a.go", true},
		{"git show --no-color HEAD:a.go HEAD:b.go", true},
		{"git -C repo show HEAD:a.go", true},
		{"git show HEAD", false},
		{"git show", false},
		{"git show HEAD HEAD:a.go", false}, // a commit's patch is printed too
		{"git show HEAD -- a:b.go", false},
		{"git show :/fix", false},
		{"git show HEAD:", false},
		{"git diff HEAD:a.go HEAD:b.go", false},
	} {
		family := FamilyGitShow
		if strings.HasPrefix(c.cmd, "git diff") {
			family = FamilyGitDiff
		}
		if got := showsObject(family, strings.Fields(c.cmd)); got != c.want {
			t.Errorf("showsObject(%q) = %v, want %v", c.cmd, got, c.want)
		}
	}
}

// A stored file over the balanced threshold is cut like a cat of it, also when
// its text holds failure words; before, the diff cut kept every line.
func TestGitShowObjectIsCutAsFileRead(t *testing.T) {
	var b strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&b, "line %d returns an error when the token is bad\n", i)
	}
	raw := []byte(b.String())
	var stored []byte
	keep := func(p []byte) (string, bool) { stored = bytes.Clone(p); return "0123456789ab", true }
	run := func(data []byte, argv string, keep func([]byte) (string, bool)) held {
		return compactHeld(strings.Fields(argv), data, FamilyGitShow, 0, false, keep, nil, true, balanceConfig{})
	}
	h := run(raw, "git show HEAD:a.go", keep)
	out := string(h.out)
	if !h.folded || len(out) > len(raw)/4 || !bytes.Equal(stored, raw) {
		t.Fatalf("folded=%v, %d of %d bytes, raw stored=%v", h.folded, len(out), len(raw), bytes.Equal(stored, raw))
	}
	for _, want := range []string{"line 0 returns", "line 1999 returns", "downshift retrieve 0123456789ab]"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	if small := raw[:8<<10]; !bytes.Equal(run(small, "git show HEAD:a.go", keep).out, small) {
		t.Error("a file under the threshold was cut")
	}
	if !bytes.Equal(run(raw, "git show HEAD:a.go", nil).out, raw) {
		t.Error("cut with no store to retrieve it from")
	}
	patch := append([]byte("diff --git a/a b/a\n--- a/a\n+++ b/a\n@@ -1,1 +1,1 @@\n-a\n+b\n"), raw...)
	if out := run(patch, "git show HEAD:a.go", keep).out; !bytes.Contains(out, []byte("\n@@ -1,1 +1,1 @@\n-a\n+b\n")) {
		t.Error("a patch printed before the file lost its hunk")
	}
}

func syntheticGoFile(funcs int) []byte {
	var b strings.Builder
	b.WriteString("package app\n\nimport \"strings\"\n\n")
	for i := range funcs {
		fmt.Fprintf(&b, "func Step%d(s string) string {\n", i)
		for j := range 8 {
			fmt.Fprintf(&b, "\ts = strings.TrimSpace(s) + \"%d\"\n", j)
		}
		b.WriteString("\treturn s\n}\n")
	}
	return []byte(b.String())
}

func TestObjectPath(t *testing.T) {
	for _, c := range []struct {
		cmd      string
		wantPath string
		wantOK   bool
	}{
		{"git show HEAD:pkg/app.go", "pkg/app.go", true},
		{"git show :0:pkg/app.go", "pkg/app.go", true},
		{"git -C repo show --no-color HEAD:.env", ".env", true},
		{"git show --no-color HEAD:a.go HEAD:b.go", "", false},
		{"git show HEAD", "", false},
		{"git show :0:", "", false},
	} {
		got, ok := objectPath(FamilyGitShow, strings.Fields(c.cmd))
		if ok != c.wantOK || (ok && got != c.wantPath) {
			t.Errorf("objectPath(%q) = (%q, %v), want (%q, %v)", c.cmd, got, ok, c.wantPath, c.wantOK)
		}
	}
}

func TestGitShowObjectCompactsSourceOutlineEvenUnderBalanceThreshold(t *testing.T) {
	raw := syntheticGoFile(30) // 334 lines, ~9.7 KiB (< BalanceThreshold 16 KiB)
	if len(raw) >= BalanceThreshold {
		t.Fatalf("fixture is %d bytes, expected under BalanceThreshold (%d)", len(raw), BalanceThreshold)
	}
	argv := strings.Fields("git show HEAD:pkg/app.go")

	h := compactHeld(argv, raw, FamilyGitShow, 0, false, nil, nil, true, balanceConfig{})
	if !h.compacted {
		t.Fatalf("expected FormatFileRead compaction, passthrough=%q detail=%q", h.passthrough, h.detail)
	}
	out := string(h.out)
	for _, want := range []string{
		"5: func Step0(s string) string {",
		"324: func Step29(s string) string {",
		"[... 10 lines folded]",
		"[downshift read:",
		"full text: git show HEAD:pkg/app.go | sed -n '1,334p']",
		"; original not kept]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}

	var stored []byte
	keep := func(p []byte) (string, bool) { stored = bytes.Clone(p); return "0123456789ab", true }
	hk := compactHeld(argv, raw, FamilyGitShow, 0, false, keep, nil, true, balanceConfig{})
	if !hk.compacted || !bytes.Equal(stored, raw) || !strings.Contains(string(hk.out), "[downshift retrieve 0123456789ab]") {
		t.Fatalf("with keep: compacted=%v stored=%v out=%q", hk.compacted, bytes.Equal(stored, raw), hk.out)
	}

	// Non-zero exit must not compact via FormatFileRead.
	hf := compactHeld(argv, raw, FamilyGitShow, 1, false, nil, nil, true, balanceConfig{})
	if hf.compacted || !bytes.Equal(hf.out, raw) {
		t.Errorf("non-zero exit compacted=%v, want raw", hf.compacted)
	}
}

func TestGitShowObjectSkipsSecretPaths(t *testing.T) {
	var envBuf strings.Builder
	for i := range 350 {
		fmt.Fprintf(&envBuf, "KEY_%d=value_%d\n", i, i)
	}
	envRaw := []byte(envBuf.String())
	goRaw := syntheticGoFile(30)

	for _, c := range []struct {
		cmd string
		raw []byte
	}{
		{"git show HEAD:.env", envRaw},
		{"git show HEAD:secrets.go", goRaw},
		{"git show HEAD:.aws/app.go", goRaw},
	} {
		h := compactHeld(strings.Fields(c.cmd), c.raw, FamilyGitShow, 0, false, nil, nil, true, balanceConfig{})
		if h.compacted || !bytes.Equal(h.out, c.raw) {
			t.Errorf("%s: compacted=%v, want raw (no FormatFileRead)", c.cmd, h.compacted)
		}
		if strings.Contains(string(h.out), "[downshift read:") {
			t.Errorf("%s: unexpectedly used FormatFileRead:\n%s", c.cmd, h.out)
		}
	}
}

// The working tree may hold another version of the file, so the note must name
// the revision, for a source outline and for a JSON schema.
func TestGitShowObjectNoteNamesTheRevision(t *testing.T) {
	var js strings.Builder
	js.WriteString("{\"version\": \"1.2.3\"")
	for i := range 300 {
		fmt.Fprintf(&js, ",\n\"dep-%d\": \"^%d.0.0\"", i, i)
	}
	js.WriteString("}\n")
	for _, c := range []struct {
		argv []string
		raw  []byte
		want string
	}{
		{[]string{"git", "show", "HEAD~1:package.json"}, []byte(js.String()), "full text: git show 'HEAD~1:package.json' | cat]"},
		{[]string{"git", "-C", "my repo", "show", "HEAD:a.go"}, syntheticGoFile(30), "full text: git -C 'my repo' show HEAD:a.go | sed -n '1,334p']"},
	} {
		h := compactHeld(c.argv, c.raw, FamilyGitShow, 0, false, nil, nil, true, balanceConfig{})
		if !h.compacted || !strings.Contains(string(h.out), c.want) {
			t.Errorf("%q: compacted=%v, want %q in:\n%s", c.argv, h.compacted, c.want, h.out)
		}
	}
}

func TestGitShowIsNotWrappedIntoAPipeThatReadsItsText(t *testing.T) {
	for cmd, want := range map[string]bool{
		"git show HEAD:a.go | wc -l":             false,
		"git show HEAD:a.go | grep -c x":         false,
		"git show HEAD:a.go | head -50":          false,
		"cd sub && git show HEAD:a.go | tail -5": false,
		"git show 'HEAD:my file.go' | wc -l":     false,
		"git show HEAD | grep foo":               false,
		"git show HEAD:a.go":                     true,
		"git show HEAD~1 --stat | head":          true,
	} {
		if d := Decide(cmd, exe); d.Rewrite != want {
			t.Errorf("Decide(%q).Rewrite = %v (%s), want %v", cmd, d.Rewrite, d.Command, want)
		}
	}
}
