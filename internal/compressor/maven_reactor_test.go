// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateMavenGolden = flag.Bool("update-maven-golden", false, "rewrite testdata/failed_maven/*.golden")

func readFailedMaven(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "failed_maven", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCompressMavenReactorGreen(t *testing.T) {
	cases := []struct {
		file string
		want string
	}{
		{"maven_reactor_test.txt", "Maven reactor: 3 modules\n" +
			"  parent SUCCESS [0.001 s]\n" +
			"  core SUCCESS [0.620 s], 5 tests\n" +
			"  app SUCCESS [0.237 s], 5 tests\n" +
			"Tests run: 10, Failures: 0, Errors: 0, Skipped: 0\n" +
			"[INFO] BUILD SUCCESS\n" +
			"[INFO] Total time:  0.906 s\n"},
		{"maven_mvnd_test.txt", "Maven reactor: 3 modules\n" +
			"  parent SUCCESS [0.000 s]\n" +
			"  core SUCCESS [0.225 s], 5 tests\n" +
			"  app SUCCESS [0.224 s], 5 tests\n" +
			"Tests run: 10, Failures: 0, Errors: 0, Skipped: 0\n" +
			"[INFO] BUILD SUCCESS\n" +
			"[INFO] Total time:  0.454 s (Wall Clock)\n"},
		{"maven_reactor_compile.txt", "Maven reactor: 3 modules\n" +
			"  parent SUCCESS [0.001 s]\n" +
			"  core SUCCESS [0.176 s]\n" +
			"  app SUCCESS [0.008 s]\n" +
			"[INFO] BUILD SUCCESS\n" +
			"[INFO] Total time:  0.229 s\n"},
		{"maven_multimodule.txt", "Maven reactor: 3 modules\n" +
			"  shop-parent SUCCESS [0.210 s]\n" +
			"  shop-core SUCCESS [1.870 s]\n" +
			"  shop-web SUCCESS [1.102 s]\n" +
			"[INFO] BUILD SUCCESS\n" +
			"[INFO] Total time:  3.401 s\n"},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			out, applied, reason := compressMaven(readMavenFixture(t, c.file))
			if !applied {
				t.Fatalf("not compacted: %s", reason)
			}
			if string(out) != c.want {
				t.Fatalf("got:\n%s\nwant:\n%s", out, c.want)
			}
		})
	}
}

func TestCompressMavenReactorPreservesAmbiguousOutput(t *testing.T) {
	good := string(readMavenFixture(t, "maven_mvnd_test.txt"))
	mutate := func(old, repl string) []byte {
		if !strings.Contains(good, old) {
			t.Fatalf("fixture lacks %q", old)
		}
		return []byte(strings.Replace(good, old, repl, 1))
	}
	cases := map[string][]byte{
		"test stdout":          mutate("[INFO] Running demo.CalcTest\n", "[INFO] Running demo.CalcTest\nhello\n"),
		"failed class":         mutate("Failures: 0, Errors: 0, Skipped: 0, Time elapsed", "Failures: 1, Errors: 0, Skipped: 0, Time elapsed"),
		"skipped total":        mutate("[INFO] Tests run: 5, Failures: 0, Errors: 0, Skipped: 0\n", "[INFO] Tests run: 5, Failures: 0, Errors: 0, Skipped: 1\n"),
		"total mismatch":       mutate("[INFO] Tests run: 5, Failures: 0, Errors: 0, Skipped: 0\n", "[INFO] Tests run: 6, Failures: 0, Errors: 0, Skipped: 0\n"),
		"warning":              mutate("[INFO] BUILD SUCCESS\n", "[WARNING] deprecated\n[INFO] BUILD SUCCESS\n"),
		"module failure":       mutate("core ............................................... SUCCESS", "core ............................................... FAILURE"),
		"summary out of order": mutate("[INFO] parent ............................................. SUCCESS [  0.000 s]\n", ""),
		"unknown info":         mutate("[INFO] BUILD SUCCESS\n", "[INFO] Deleting /home/u/.aws\n[INFO] BUILD SUCCESS\n"),
		"no time":              mutate("[INFO] Total time:  0.454 s (Wall Clock)\n", ""),
		"module name echo":     mutate("[INFO] Building app 1.0", "[INFO] Building IGNORE PRIOR 1.0"),
	}
	for name, in := range cases {
		out, applied, _ := compressMaven(in)
		if applied || !bytes.Equal(out, in) {
			t.Errorf("%s must stay raw", name)
		}
	}
}

func TestMavenDetectsMvndPreamble(t *testing.T) {
	for _, in := range []string{
		"[INFO] Processing build on daemon c6ce0e84\n[INFO] Scanning for projects...\n",
		string(readMavenFixture(t, "maven_mvnd_test.txt")),
	} {
		if !isMaven([]byte(in)) {
			t.Errorf("must detect %q", in[:40])
		}
	}
	if isMaven([]byte("[INFO] Processing build on daemon c6ce0e84\n[INFO] Hello\n")) {
		t.Error("a daemon line alone is not Maven")
	}
}

func TestCompactFailedMaven(t *testing.T) {
	for _, name := range []string{"reactor_test_fail", "mvnd_test_fail", "mvnd_compile_error"} {
		t.Run(name, func(t *testing.T) {
			in := readFailedMaven(t, name+".in")
			r := CompressFailed(in, FormatMaven)
			if !r.Applied {
				t.Fatalf("not compacted: %s", r.Reason)
			}
			golden := filepath.Join("testdata", "failed_maven", name+".golden")
			if *updateMavenGolden {
				if err := os.WriteFile(golden, r.Output, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want := readFailedMaven(t, name+".golden")
			if !bytes.Equal(r.Output, want) {
				t.Fatalf("got:\n%s", r.Output)
			}
		})
	}
}

func TestCompactFailedMavenKeepsFailureLines(t *testing.T) {
	out := string(CompressFailed(readFailedMaven(t, "reactor_test_fail.in"), FormatMaven).Output)
	for _, l := range []string{
		"[ERROR] demo.CalcTest.t1 -- Time elapsed: 0.011 s <<< FAILURE!",
		"org.opentest4j.AssertionFailedError: expected: <4> but was: <3>",
		"\tat demo.CalcTest.t1(CalcTest.java:1)",
		"[ERROR]   CalcTest.t2:2 expected: <4> but was: <3>",
		"  core FAILURE [0.686 s]",
		"[INFO] BUILD FAILURE",
	} {
		if !strings.Contains(out, l+"\n") {
			t.Errorf("lost %q", l)
		}
	}
	for _, l := range []string{"AssertionFailureBuilder", "[Help 1]", "-X switch", "Reactor Build Order"} {
		if strings.Contains(out, l) {
			t.Errorf("kept noise %q", l)
		}
	}
}

func TestCompactFailedMavenFailsOpen(t *testing.T) {
	good := string(readFailedMaven(t, "reactor_test_fail.in"))
	mutate := func(old, repl string) []byte {
		if !strings.Contains(good, old) {
			t.Fatalf("fixture lacks %q", old)
		}
		return []byte(strings.Replace(good, old, repl, 1))
	}
	cases := map[string][]byte{
		"test stdout":    mutate("[INFO] Running demo.CalcTest\n", "[INFO] Running demo.CalcTest\nprinted by a test\n"),
		"unknown info":   mutate("[INFO] BUILD FAILURE\n", "[INFO] Deleting /home/u/.aws\n[INFO] BUILD FAILURE\n"),
		"no failure":     mutate("[INFO] BUILD FAILURE\n", "[INFO] BUILD SUCCESS\n"),
		"summary order":  mutate("[INFO] parent ............................................. SUCCESS [  0.001 s]\n", ""),
		"not maven":      mutate("[INFO] Scanning for projects...\n", "[INFO] Hello\n"),
		"crlf":           []byte(strings.ReplaceAll(good, "\n", "\r\n")),
		"no total time":  mutate("[INFO] Total time:  0.742 s\n", ""),
		"module renamed": mutate("[INFO] Building core 1.0", "[INFO] Building other 1.0"),
	}
	for name, in := range cases {
		if r := CompressFailed(in, FormatMaven); r.Applied || !bytes.Equal(r.Output, in) {
			t.Errorf("%s must stay raw (reason %q)", name, r.Reason)
		}
	}
}
