// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

var (
	losslessANSI   = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	losslessChange = regexp.MustCompile(`^\t(modified|new file|deleted|renamed|copied|typechange|both modified|both added|both deleted|added by us|added by them|deleted by us|deleted by them):\s+(.+)$`)
	losslessCode   = map[string]string{
		"modified": "M", "new file": "A", "deleted": "D", "renamed": "R", "copied": "C", "typechange": "T",
		"both modified": "UU", "both added": "AA", "both deleted": "DD", "added by us": "AU",
		"added by them": "UA", "deleted by us": "DU", "deleted by them": "UD",
	}
)

// TestGitStatusShortFormKeepsEveryFact replays each status fixture through the
// compressor. Every output marked lossless must hold each path of the long
// form with its state code, the branch header and every merge/rebase notice.
func TestGitStatusShortFormKeepsEveryFact(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(corpusDir, "gitstatus_*.txt"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no status fixtures: %v", err)
	}
	lossless := 0
	for _, f := range files {
		in, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		res := compressor.CompressExit(in, compressor.ModeSafe, 0)
		if res.Format != compressor.FormatGitStatus || !compressor.IsLossless(res) {
			continue
		}
		lossless++
		out := string(res.Output)
		section := ""
		plain := losslessANSI.ReplaceAllString(string(in), "")
		for _, line := range strings.Split(plain, "\n") {
			switch {
			case line == "Changes to be committed:":
				section = "staged"
			case line == "Changes not staged for commit:":
				section = "unstaged"
			case line == "Unmerged paths:":
				section = "unmerged"
			case line == "Untracked files:":
				section = "untracked"
			case strings.HasPrefix(line, "On branch "):
				if !strings.Contains(out, "* "+strings.Fields(line)[2]) {
					t.Errorf("%s: branch lost: %q", f, line)
				}
			case strings.HasPrefix(line, "HEAD detached"):
				if !strings.Contains(out, "* "+line) {
					t.Errorf("%s: detached header lost: %q", f, line)
				}
			case strings.HasPrefix(line, "You are currently"), strings.HasPrefix(line, "You have unmerged"):
				if !strings.Contains(out, line+"\n") {
					t.Errorf("%s: notice lost: %q", f, line)
				}
			case section == "untracked" && strings.HasPrefix(line, "\t"):
				if !strings.Contains(out, "?? "+strings.TrimSpace(line)+"\n") {
					t.Errorf("%s: untracked path lost: %q", f, line)
				}
			case losslessChange.MatchString(line):
				m := losslessChange.FindStringSubmatch(line)
				code := losslessCode[m[1]]
				switch {
				case len(code) == 2:
				case section == "staged":
					code += " "
				default:
					code = " " + code
				}
				if !strings.Contains(out, code+" "+m[2]+"\n") {
					t.Errorf("%s: %q lost its %q state", f, line, code)
				}
			}
		}
		if strings.Contains(out, "(use ") {
			t.Errorf("%s: advice text kept", f)
		}
	}
	if lossless == 0 {
		t.Fatal("no fixture took the lossless short form")
	}
}

// TestGitStatusLargeAndIgnoredAreNotLossless: the over-30-line form cuts a
// group to a head and an ignored path prints as untracked, so neither is marked
// lossless (the wrapper keeps the marker and the stored original for them).
func TestGitStatusLargeAndIgnoredAreNotLossless(t *testing.T) {
	var b strings.Builder
	b.WriteString("On branch main\nChanges not staged for commit:\n  (use \"add <file>...\" to update what will be committed)\n")
	for i := 0; i < 40; i++ {
		b.WriteString("\tmodified:   dir/file" + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ".go\n")
	}
	b.WriteString("\nno changes added to commit\n")
	if res := compressor.CompressExit([]byte(b.String()), compressor.ModeSafe, 0); compressor.IsLossless(res) {
		t.Error("large status must not be lossless")
	}
	ign := "On branch main\nIgnored files:\n\tout.log\n\nnothing added to commit but ignored files present\n"
	if res := compressor.CompressExit([]byte(ign), compressor.ModeSafe, 0); compressor.IsLossless(res) {
		t.Error("ignored section must not be lossless")
	}
}
