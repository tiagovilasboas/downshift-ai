// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func cargoDigestFixture(t *testing.T, name string) []byte {
	t.Helper()
	in, err := os.ReadFile(filepath.Join("testdata", "corpus", name))
	if err != nil {
		t.Fatal(err)
	}
	return in
}

var (
	reDigestRow   = regexp.MustCompile(`(?m)^[^\s:]+:\d+:\d+ `)
	reDigestMore  = regexp.MustCompile(`… (\d+) more errors\n`)
	reDigestFrame = regexp.MustCompile(`(?m)^error(?:\[[A-Za-z0-9]+\])?: `)
)

// digestAccounted is the errors a digest shows (frames whole plus rows) and
// the ones it counts as left out. The roll-up "could not compile" line is not
// a frame.
func digestAccounted(out string) (shown, left int) {
	shown = len(reDigestFrame.FindAllString(out, -1)) - strings.Count(out, "error: could not compile") + len(reDigestRow.FindAllString(out, -1))
	if m := reDigestMore.FindStringSubmatch(out); m != nil {
		left, _ = strconv.Atoi(m[1])
	}
	return shown, left
}

// The 37-error clippy run: the digest counts every error, prints the first
// frames whole and the rest as rows in order, stays under its bound and keeps
// the cargo roll-up line.
func TestCargoFailedDigest_Clippy37(t *testing.T) {
	in := cargoDigestFixture(t, "cargo_clippy_failed_deny.txt")
	for _, f := range []Format{FormatCargoClippy, FormatCargoBuild} {
		d, ok := StoredDigest(in, f, "")
		if !ok {
			t.Fatalf("%s: no digest", f)
		}
		out := string(d)
		if len(out) > cargoDigestBudget {
			t.Errorf("digest is %d bytes, bound %d", len(out), cargoDigestBudget)
		}
		for _, want := range []string{
			"cargo clippy: 37 errors, 0 warnings\ntop: ",
			"error: unused import: `std::collections::HashMap`\n --> src/net.rs:1:5\n",
			"src/parse.rs:2:5 unused import: `std::io::Read`\n",
			"error: could not compile `warnlib` (lib) due to 37 previous errors\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("digest lacks %q:\n%s", want, out)
			}
		}
		if a, b := strings.Index(out, "src/net.rs:7:9"), strings.Index(out, "src/store.rs:7:9"); a < 0 || b < a {
			t.Errorf("rows out of order:\n%s", out)
		}
		if shown, left := digestAccounted(out); shown+left != 37 {
			t.Errorf("shown %d + left %d != 37:\n%s", shown, left, out)
		}
	}
}

// A run with more errors than the rows can show counts the rest.
func TestCargoFailedDigest_CountsTheRest(t *testing.T) {
	var b strings.Builder
	b.WriteString("    Checking big v0.1.0 (/work/big)\n")
	for i := 0; i < 120; i++ {
		b.WriteString("error[E0308]: mismatched types\n --> src/m.rs:" + strconv.Itoa(i+1) + ":5\n  |\n1 | let x: u32 = \"a\";\n  |     ^^^\n\n")
	}
	b.WriteString("error: could not compile `big` (lib) due to 120 previous errors\n")
	d, ok := StoredDigest([]byte(b.String()), FormatCargoBuild, "")
	if !ok {
		t.Fatal("no digest")
	}
	out := string(d)
	if len(out) > cargoDigestBudget {
		t.Errorf("digest is %d bytes", len(out))
	}
	shown, left := digestAccounted(out)
	if left == 0 || shown+left != 120 || !strings.Contains(out, "cargo check: 120 errors, 0 warnings\ntop: E0308 ×120\n") {
		t.Errorf("shown %d + left %d != 120:\n%s", shown, left, out)
	}
}

// No digest: a small run, a run without an error frame, a line the grammar
// does not know, and other formats.
func TestCargoFailedDigest_None(t *testing.T) {
	for _, name := range []string{"cargo_build_failed_errors.txt", "cargo_check_failed_errors.txt", "cargo_build_violations.txt", "cargo_build_panic_preserved.txt", "cargo_build_warnings_deps.txt", "cargo_clippy_warnings_lib.txt"} {
		if d, ok := StoredDigest(cargoDigestFixture(t, name), FormatCargoBuild, ""); ok {
			t.Errorf("%s: digest of a run that needs none:\n%s", name, d)
		}
	}
	in := cargoDigestFixture(t, "cargo_clippy_failed_deny.txt")
	unknown := append([]byte("thread 'x' panicked at build.rs:1\n"), in...)
	if _, ok := StoredDigest(unknown, FormatCargoClippy, ""); ok {
		t.Error("a run with an unknown line got a digest")
	}
	if _, ok := StoredDigest(in, FormatCargoTest, ""); ok {
		t.Error("cargo test got a cargo build digest")
	}
}
