// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cargoFailedFixtures are the real failed cargo runs in the corpus, with the
// format the wrapper passes for them (expected_format_failed.go).
var cargoFailedFixtures = map[string]Format{
	"cargo_build_failed_errors.txt":   FormatCargoBuild,
	"cargo_check_failed_errors.txt":   FormatCargoBuild,
	"cargo_clippy_failed_deny.txt":    FormatCargoClippy,
	"cargo_build_violations.txt":      FormatCargoBuild,
	"cargo_build_warnings_deps.txt":   FormatCargoBuild, // no error: stays raw
	"cargo_clippy_warnings_lib.txt":   FormatCargoClippy,
	"cargo_build_panic_preserved.txt": FormatCargoBuild,
}

// cargoErrorFramesOf returns each error frame of a cargo transcript as
// written, without its closing blank line.
func cargoErrorFramesOf(text string) [][]string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	var frames [][]string
	for i := 0; i < len(lines); i++ {
		if !reCargoDiagHeader.MatchString(lines[i]) || !isCargoErrorFrame(lines[i]) {
			continue
		}
		j := i + 1
		for j < len(lines) && lines[j] != "" && reCargoDiagFrame.MatchString(lines[j]) {
			j++
		}
		frames = append(frames, lines[i:j])
		i = j - 1
	}
	return frames
}

// TestCargoFailedBuildKeepsEveryErrorFrame is the lossless invariant: each
// error frame of a failed run comes out line for line, in order, carets and
// source lines included. The one line it may lose is a boilerplate note that an
// earlier frame already printed, and that note is still in the output.
func TestCargoFailedBuildKeepsEveryErrorFrame(t *testing.T) {
	for file, f := range cargoFailedFixtures {
		t.Run(file, func(t *testing.T) {
			in, err := os.ReadFile(filepath.Join("testdata", "corpus", file))
			if err != nil {
				t.Fatal(err)
			}
			r := CompressFailed(in, f)
			frames := cargoErrorFramesOf(string(in))
			if len(frames) == 0 || !reCargoErrorHeaderM.Match(in) {
				if r.Applied {
					t.Fatalf("a run without an error frame was compacted: %s", r.Reason)
				}
				return
			}
			if !r.Applied {
				t.Fatalf("not compacted: %s", r.Reason)
			}
			out := strings.Split(string(r.Output), "\n")
			at := 0
			for _, frame := range frames {
				for _, l := range frame {
					k := at
					for k < len(out) && out[k] != l {
						k++
					}
					if k < len(out) {
						at = k + 1
						continue
					}
					if !reCargoBoilerplate.MatchString(l) || !strings.Contains(string(r.Output), l+"\n") {
						t.Fatalf("error line lost or out of order: %q\noutput:\n%s", l, r.Output)
					}
				}
			}
			for _, l := range strings.Split(string(in), "\n") {
				if strings.HasPrefix(l, "error: could not compile") && !strings.Contains(string(r.Output), l) {
					t.Errorf("verdict line lost: %q", l)
				}
			}
		})
	}
}

func TestCompressFailedCargoBuild(t *testing.T) {
	const compiling = "   Compiling h2h v0.1.0 (/p)\n"
	const verdict = "error: could not compile `h2h` (lib) due to 1 previous error; 2 warnings emitted\n"
	clippyFrame := func(file string) string {
		return "error: length comparison to zero\n  --> " + file + ":15:8\n   |\n15 |     if v.len() == 0 {}\n   |        ^^^^^^^^^^^^ help: use `v.is_empty()`\n   |\n" +
			"   = help: for further information visit https://rust-lang.github.io/rust-clippy/rust-1.99.0/index.html#len_zero\n\n"
	}
	tests := []struct {
		name    string
		format  Format
		in      string
		exact   string   // when set, the whole output
		want    []string // every substring must appear
		dropped []string // none may appear
		raw     bool     // the run must stay raw
	}{
		{
			name:   "errors verbatim, warnings digested, roll-ups cut",
			format: FormatCargoBuild,
			in: "  Downloaded serde v1.0.0\n" + compiling + cargoWarn("a", 2) + cargoErrFrame + cargoWarn("b", 7) +
				"Some errors have detailed explanations: E0308.\nFor more information about this error, try `rustc --explain E0308`.\n" +
				"warning: `h2h` (lib) generated 2 warnings\n" + verdict,
			exact: "cargo build: 1 error, 2 warnings\n" +
				"warning: unused variable: `…` (2x)\n  --> src/lib.rs:2:9 `a`\n  --> src/lib.rs:7:9 `b`\n" +
				strings.TrimSuffix(cargoErrFrame, "\n") + verdict,
		},
		{
			name:   "a build script's output stays in place",
			format: FormatCargoBuild,
			in: compiling + "error: failed to run custom build command for `sys v0.1.0 (/p)`\n\nCaused by:\n" +
				"  process didn't exit successfully: `/p/build-script-build` (exit status: 1)\n  --- stderr\n  missing libfoo\n" +
				cargoWarn("a", 2) + cargoWarn("b", 3),
			want: []string{"error: failed to run custom build command for `sys v0.1.0 (/p)`\nCaused by:\n" +
				"  process didn't exit successfully: `/p/build-script-build` (exit status: 1)\n  --- stderr\n  missing libfoo\n"},
			dropped: []string{"Compiling"},
		},
		{
			name:    "repeated clippy link is printed once",
			format:  FormatCargoClippy,
			in:      "    Checking h2h v0.1.0 (/p)\n" + clippyFrame("src/a.rs") + clippyFrame("src/b.rs") + "error: could not compile `h2h` (lib) due to 2 previous errors\n",
			want:    []string{"cargo clippy: 2 errors, 0 warnings\n", "  --> src/a.rs:15:8\n", "  --> src/b.rs:15:8\n", "   |        ^^^^^^^^^^^^ help: use `v.is_empty()`\n"},
			dropped: []string{"Checking"},
		},
		{
			name:   "cargo waiting on its other jobs is cut",
			format: FormatCargoBuild,
			in:     compiling + cargoErrFrame + "warning: build failed, waiting for other jobs to finish...\n" + compiling + "error: could not compile `h2h` (lib) due to 1 previous error\n",
			exact:  "cargo build: 1 error, 0 warnings\n" + strings.TrimSuffix(cargoErrFrame, "\n") + "error: could not compile `h2h` (lib) due to 1 previous error\n",
		},
		{name: "colour stays raw", format: FormatCargoBuild, in: "\x1b[1m" + cargoErrFrame + verdict, raw: true},
		{name: "a cargo-level error line is kept", format: FormatCargoBuild, in: compiling + cargoWarn("a", 2) + cargoWarn("b", 3) + "error: linker `cc` not found\n", want: []string{"error: linker `cc` not found\n"}},
		{name: "no error line stays raw", format: FormatCargoBuild, in: compiling + cargoWarn("a", 2) + cargoWarn("b", 3), raw: true},
		{name: "missing final newline stays raw", format: FormatCargoBuild, in: strings.TrimSuffix(cargoErrFrame+verdict, "\n"), raw: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := CompressFailed([]byte(tc.in), tc.format)
			if tc.raw {
				if r.Applied || string(r.Output) != tc.in {
					t.Fatalf("changed a run that must stay raw: %s\n%s", r.Reason, r.Output)
				}
				return
			}
			if !r.Applied {
				t.Fatalf("not applied: %s", r.Reason)
			}
			got := string(r.Output)
			if tc.exact != "" && got != tc.exact {
				t.Errorf("got\n%s\nwant\n%s", got, tc.exact)
			}
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in\n%s", w, got)
				}
			}
			for _, d := range tc.dropped {
				if strings.Contains(got, d) {
					t.Errorf("should not contain %q in\n%s", d, got)
				}
			}
			if strings.Count(got, "#len_zero") > 1 {
				t.Errorf("clippy link printed twice:\n%s", got)
			}
		})
	}
}
