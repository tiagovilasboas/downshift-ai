// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"
	"testing"
)

// A green ParaTest run reads as PHPUnit's with a ParaTest banner and a
// Processes line; it folds to one PASS line that names ParaTest.
func TestCompressParaTestPassingRun(t *testing.T) {
	in := readPHPUnitFixture(t, "paratest_pass_clean.txt")
	r := CompressExit(in, ModeSafe, 0)
	if !r.Applied || r.Format != FormatPHPUnit {
		t.Fatalf("not compacted: applied=%v format=%s reason=%q", r.Applied, r.Format, r.Reason)
	}
	want := "ParaTest: PASS (40 tests, 40 assertions in 00:00.230, 10.00 MB)\n"
	if string(r.Output) != want {
		t.Fatalf("output = %q, want %q", r.Output, want)
	}
}

// A Processes line without the ParaTest banner, or twice, is not PHPUnit's
// grammar, so the run stays raw.
func TestCompressPHPUnitRefusesStrayProcessesLine(t *testing.T) {
	plain := "PHPUnit 12.5.45 by Sebastian Bergmann and contributors.\n\nProcesses:     4\n\n........ 8 / 8 (100%)\n\nOK (8 tests, 8 assertions)\n"
	twice := "ParaTest v7.20.0 upon PHPUnit 12.5.45 by Sebastian Bergmann and contributors.\n\nProcesses:     4\nProcesses:     4\n\n........ 8 / 8 (100%)\n\nOK (8 tests, 8 assertions)\n"
	for _, in := range []string{plain, twice} {
		if out, applied, _ := compressPHPUnit([]byte(in)); applied || string(out) != in {
			t.Errorf("stray Processes line compacted:\n%s", in)
		}
	}
}

// A failed ParaTest run exits non-zero and stays raw.
func TestCompressParaTestFailedRunStaysRaw(t *testing.T) {
	in := readPHPUnitFixture(t, "paratest_fail.txt")
	if r := CompressExit(in, ModeSafe, 1); r.Applied || !bytes.Equal(r.Output, in) {
		t.Fatalf("failed run changed: reason=%q", r.Reason)
	}
}

// A clean ecs check folds to its verdict and file count; it is not read as
// PHPStan, whose verdict line starts the same way.
func TestCompressECSCleanRun(t *testing.T) {
	in := readPHPUnitFixture(t, "ecs_check_clean.txt")
	r := CompressExit(in, ModeSafe, 0)
	if !r.Applied || r.Format != FormatECS {
		t.Fatalf("not compacted: applied=%v format=%s reason=%q", r.Applied, r.Format, r.Reason)
	}
	if got := string(r.Output); got != "✓ ecs: no errors in 1 file\n" {
		t.Fatalf("output = %q", got)
	}
	many := strings.ReplaceAll(string(in), "/1 ", "/12 ")
	if out, _, _ := compressECS([]byte(many)); string(out) != "✓ ecs: no errors in 12 files\n" {
		t.Fatalf("plural output = %q", out)
	}
}

// Findings are the answer: the diff, the applied checkers and the verdict stay
// byte for byte, even when the exit code is zero.
func TestCompressECSFindingsStayRaw(t *testing.T) {
	in := readPHPUnitFixture(t, "ecs_check_fixable.txt")
	if !isECS(in) {
		t.Fatal("fixable run not detected as ecs")
	}
	if out, applied, reason := compressECS(in); applied || !bytes.Equal(out, in) {
		t.Fatalf("findings changed: reason=%q", reason)
	}
	extra := "[OK] No errors found. Great job - your code is shiny in style!\nsome warning from a plugin\n"
	if _, applied, _ := compressECS([]byte(" " + extra)); applied {
		t.Fatal("unknown line compacted")
	}
}
